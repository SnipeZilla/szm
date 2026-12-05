package web

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SnipeZilla/szm/internal/config"
	"github.com/SnipeZilla/szm/internal/games"
	"github.com/SnipeZilla/szm/internal/manager"
)

func TestAcceptsGzip(t *testing.T) {
	for ae, want := range map[string]bool{"": false, "gzip": true, "gzip, deflate, br, zstd": true, "br;q=1.0, gzip;q=0.8": true,
		"gzip;q=0": false, "GZIP": true, "deflate": false, "x-gzip": false} {
		r := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		r.Header.Set("Accept-Encoding", ae)
		if acceptsGzip(r) != want {
			t.Errorf("%q: %v", ae, !want)
		}
	}
}

// JSON answers go compressed to a client that takes it: big ones only, with their status; nothing else changes.
func TestCompress(t *testing.T) {
	big := `{"entries":[` + strings.Repeat(`{"name":"sourcemod.smx","size":12345,"dir":false},`, 200) + `{}]}`
	mux := http.NewServeMux()
	mux.HandleFunc("/big", func(w http.ResponseWriter, r *http.Request) { _ = writeJSON(w, json.RawMessage(big)) })
	mux.HandleFunc("/small", func(w http.ResponseWriter, r *http.Request) { _ = writeJSON(w, map[string]bool{"ok": true}) })
	mux.HandleFunc("/bad", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, fail(http.StatusConflict, "%s", strings.Repeat("x", 3000)))
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, big)
	})
	mux.HandleFunc("/already", func(w http.ResponseWriter, r *http.Request) { // as a node's answer passes the hub
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		zw := gzip.NewWriter(w)
		_, _ = io.WriteString(zw, big)
		_ = zw.Close()
	})
	mux.HandleFunc("/api/link/feed", func(w http.ResponseWriter, r *http.Request) { _ = writeJSON(w, json.RawMessage(big)) })
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		_, _ = io.WriteString(w, "event: ping\ndata: 1\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	mux.HandleFunc("/empty", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	ts := httptest.NewServer(compress(mux))
	defer ts.Close()
	raw := &http.Client{Transport: &http.Transport{DisableCompression: true}} // sees the answers as they come

	get := func(path, ae string) (*http.Response, []byte) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
		if ae != "" {
			req.Header.Set("Accept-Encoding", ae)
		}
		resp, err := raw.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, b
	}
	gunzip := func(b []byte) string {
		t.Helper()
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		out, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}

	resp, b := get("/big", "gzip, deflate, br")
	if resp.Header.Get("Content-Encoding") != "gzip" || strings.TrimSpace(gunzip(b)) != big || len(b) > len(big)/5 {
		t.Fatalf("big: %v, %d bytes for %d", resp.Header, len(b), len(big))
	}
	if resp.Header.Get("Vary") != "Accept-Encoding" {
		t.Fatal("no Vary")
	}
	if resp, b = get("/big", ""); resp.Header.Get("Content-Encoding") != "" || strings.TrimSpace(string(b)) != big {
		t.Fatal("compressed for a client that does not take it")
	}
	if resp, b = get("/small", "gzip"); resp.Header.Get("Content-Encoding") != "" || strings.TrimSpace(string(b)) != `{"ok":true}` {
		t.Fatalf("small: %v %q", resp.Header, b)
	}
	if resp, b = get("/bad", "gzip"); resp.StatusCode != http.StatusConflict || resp.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(gunzip(b), `"error":"xxx`) {
		t.Fatalf("bad: %d %v", resp.StatusCode, resp.Header)
	}
	if resp, b = get("/file", "gzip"); resp.Header.Get("Content-Encoding") != "" || string(b) != big {
		t.Fatal("a download was compressed")
	}
	if resp, b = get("/already", "gzip"); resp.Header.Get("Content-Encoding") != "gzip" || gunzip(b) != big {
		t.Fatal("compressed twice")
	}
	if resp, b = get("/api/link/feed", "gzip"); resp.Header.Get("Content-Encoding") != "" || strings.TrimSpace(string(b)) != big {
		t.Fatal("the link was compressed")
	}
	if resp, b = get("/empty", "gzip"); resp.StatusCode != http.StatusNoContent || len(b) != 0 {
		t.Fatalf("empty: %d %q", resp.StatusCode, b)
	}
	// a stream goes as it is written, not compressed
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/stream", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := raw.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Encoding") != "" {
		t.Fatal("the stream was compressed")
	}
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || line != "event: ping\n" {
		t.Fatalf("%q %v", line, err)
	}
}

// The page's live stream: its state at once, compressed (each piece readable as it comes), a ping when nothing
// changes; plain for ?plain=1.
func TestStreamCompressed(t *testing.T) {
	streamTick, streamPing = 50*time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { streamTick, streamPing = 2*time.Second, 15*time.Second }) // once the streams ended (last)
	dir := t.TempDir()
	cfg, _ := config.Load(filepath.Join(dir, "szm.json"))
	cfg.Servers = []*config.Server{{ID: "css-1", Name: "Test", Game: "css", InstallDir: filepath.Join(dir, "css")}}
	cat, _ := games.LoadOrBuiltin(t.TempDir())
	s, err := New(manager.New(cfg, cat, dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.users.put(User{Name: "admin", Rights: "a"}, "password123"); err != nil {
		t.Fatal(err)
	}
	tok, _ := s.sess.create("admin", false)
	ts := httptest.NewServer(s.routes())
	t.Cleanup(ts.Close) // after the streams' bodies are closed (cleanups run last first)
	raw := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	open := func(query string) (*http.Response, *bufio.Reader) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/stream"+query, nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		resp, err := raw.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		if resp.StatusCode != http.StatusOK {
			t.Fatal(resp.Status)
		}
		var body io.Reader = resp.Body
		if resp.Header.Get("Content-Encoding") == "gzip" {
			zr, err := gzip.NewReader(resp.Body) // reads the first piece: it came at once
			if err != nil {
				t.Fatal(err)
			}
			body = zr
		}
		return resp, bufio.NewReader(body)
	}
	// event reads the next event's name (its data checked as JSON)
	event := func(rd *bufio.Reader, within time.Duration) string {
		t.Helper()
		got := make(chan string, 1)
		go func() {
			name := ""
			for {
				l, err := rd.ReadString('\n')
				if err != nil {
					got <- "error: " + err.Error()
					return
				}
				l = strings.TrimRight(l, "\n")
				switch {
				case strings.HasPrefix(l, "event: "):
					name = l[7:]
				case strings.HasPrefix(l, "data: "):
					if !json.Valid([]byte(l[6:])) {
						got <- "bad data " + l
						return
					}
				case l == "" && name != "":
					got <- name
					return
				}
			}
		}()
		select {
		case n := <-got:
			return n
		case <-time.After(within):
			t.Fatal("nothing came")
			return ""
		}
	}
	start := time.Now()
	resp, rd := open("")
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatal("not compressed:", resp.Header)
	}
	if n := event(rd, time.Second); n != "state" || time.Since(start) > time.Second {
		t.Fatal("first:", n)
	}
	// the state does not change (a stopped server): pings
	for k := 0; k < 3; k++ {
		if n := event(rd, time.Second); n != "ping" && n != "state" {
			t.Fatal(n)
		}
	}
	resp, rd = open("?plain=1")
	if resp.Header.Get("Content-Encoding") != "" {
		t.Fatal("compressed with plain=1")
	}
	if n := event(rd, time.Second); n != "state" {
		t.Fatal("plain:", n)
	}
	// the light state of a page that asks instead
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/state?poll=1", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	r2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	var st map[string]json.RawMessage
	if err := json.NewDecoder(r2.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if st["servers"] == nil || st["events"] == nil || st["games"] != nil {
		t.Fatalf("poll state: %v", keys(st))
	}
}

func keys(m map[string]json.RawMessage) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// The page's code goes compressed, and a browser that has it is told it did not change.
func TestPageFiles(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := config.Load(filepath.Join(dir, "szm.json"))
	cat, _ := games.LoadOrBuiltin(t.TempDir())
	s, err := New(manager.New(cfg, cat, dir))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.routes())
	defer ts.Close()
	raw := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	want, _ := static.ReadFile("static/app.js")
	get := func(ae, inm string) (*http.Response, []byte) {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/app.js?v="+uiVersion, nil)
		if ae != "" {
			req.Header.Set("Accept-Encoding", ae)
		}
		if inm != "" {
			req.Header.Set("If-None-Match", inm)
		}
		resp, err := raw.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, b
	}
	resp, b := get("gzip, deflate, br", "")
	if resp.Header.Get("Content-Encoding") != "gzip" || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/javascript") || len(b) > len(want)/3 {
		t.Fatalf("%v, %d bytes", resp.Header, len(b))
	}
	zr, _ := gzip.NewReader(bytes.NewReader(b))
	if plain, _ := io.ReadAll(zr); !bytes.Equal(plain, want) {
		t.Fatal("not the same code")
	}
	etag := resp.Header.Get("ETag")
	if resp, b = get("gzip", etag); resp.StatusCode != http.StatusNotModified || len(b) != 0 {
		t.Fatal("not 304:", resp.Status)
	}
	if resp, b = get("", ""); resp.Header.Get("Content-Encoding") != "" || !bytes.Equal(b, want) || resp.Header.Get("ETag") != etag {
		t.Fatal("plain:", resp.Header)
	}
	if resp, _ = get("", etag); resp.StatusCode != http.StatusNotModified {
		t.Fatal("plain, not 304:", resp.Status)
	}
}
