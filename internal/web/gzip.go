package web

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

// Compressed answers: on a slow connection (a phone, a hotel's Wi-Fi, a machine far away) a folder's list, a file
// opened in the editor, the state or the page's own code (app.js) come in a fraction of the time (four to ten times
// smaller). JSON and the page's files only: downloads and backups are mostly compressed already, and a stream (a
// console) must go out as it is written. The live state stream compresses itself (stream).
//
// Nothing between the hub and its nodes (/api/link/) changes: an answer a node compressed for the browser passes
// the hub as it is (it has its Content-Encoding), and one an older node did not compress is compressed by the hub.

// gzipMin: smaller answers are not worth it (their head is most of them)
const gzipMin = 1024

var gzipPool = sync.Pool{New: func() any {
	w, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed) // most of the gain for little work: the machines may be small
	return w
}}

// acceptsGzip tells whether the client takes a gzip answer.
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") {
			q := strings.ReplaceAll(strings.TrimSpace(params), " ", "")
			return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
		}
	}
	return false
}

// compress has the JSON answers compressed for the clients that take it.
func compress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead || strings.HasPrefix(r.URL.Path, "/api/link/") || !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}
		g := &gzipRW{w: w}
		next.ServeHTTP(g, r)
		g.close() // (not after a panic: a broken answer, http.ErrAbortHandler, gets no proper end)
	})
}

// compressible: the types worth compressing (text; not a stream)
func compressible(ct string) bool {
	ct, _, _ = strings.Cut(ct, ";")
	switch strings.TrimSpace(strings.ToLower(ct)) {
	case "application/json", "text/javascript", "application/javascript", "text/css", "text/html", "image/svg+xml":
		return true
	}
	return false
}

// gzipRW holds the head back until the first piece of the body: then it knows whether the answer is compressed.
type gzipRW struct {
	w      http.ResponseWriter
	status int  // asked for, not written yet
	wrote  bool // the head went
	zw     *gzip.Writer
}

func (g *gzipRW) Header() http.Header { return g.w.Header() }

// Unwrap gives the writer underneath (http.ResponseController: write deadlines).
func (g *gzipRW) Unwrap() http.ResponseWriter { return g.w }

func (g *gzipRW) WriteHeader(code int) {
	if g.wrote || g.status != 0 {
		return
	}
	if code < 200 { // an informational head goes at once; the real one comes after
		g.w.WriteHeader(code)
		return
	}
	g.status = code
}

// start writes the head, compressed when the answer is JSON, as big as gzipMin at least (first: its first piece;
// nil when it is flushed before anything is written, as a stream is).
func (g *gzipRW) start(first []byte) {
	g.wrote = true
	if g.status == 0 {
		g.status = http.StatusOK
	}
	h := g.w.Header()
	if len(first) >= gzipMin && g.status != http.StatusNoContent && g.status != http.StatusNotModified &&
		h.Get("Content-Encoding") == "" && h.Get("Content-Range") == "" && compressible(h.Get("Content-Type")) {
		h.Del("Content-Length")
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		g.zw = gzipPool.Get().(*gzip.Writer)
		g.zw.Reset(g.w)
	}
	g.w.WriteHeader(g.status)
}

func (g *gzipRW) Write(b []byte) (int, error) {
	if !g.wrote {
		g.start(b)
	}
	if g.zw != nil {
		return g.zw.Write(b)
	}
	return g.w.Write(b)
}

func (g *gzipRW) Flush() {
	if !g.wrote {
		g.start(nil)
	}
	if g.zw != nil {
		_ = g.zw.Flush()
	}
	if f, ok := g.w.(http.Flusher); ok {
		f.Flush()
	}
}

// close ends the answer: the end of the compressed body, or the head of one that has none.
func (g *gzipRW) close() {
	if !g.wrote {
		if g.status != 0 {
			g.w.WriteHeader(g.status)
		}
		g.wrote = true
		return
	}
	if g.zw != nil {
		_ = g.zw.Close()
		g.zw.Reset(nil)
		gzipPool.Put(g.zw)
		g.zw = nil
	}
}
