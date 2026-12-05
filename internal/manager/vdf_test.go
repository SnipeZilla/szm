package manager

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/SnipeZilla/szm/internal/config"
	"github.com/SnipeZilla/szm/internal/games"
)

// The 64-bit files of Metamod and SourceMod, told apart from the others.
func TestX64Only(t *testing.T) {
	for rel, want := range map[string]bool{
		"addons/metamod_x64.vdf":                             true,
		"addons/metamod/bin/win64/server.dll":                true,
		"addons/metamod/bin/win64":                           true, // the folder itself: not even made
		"addons/metamod/bin/linux64/server.so":               true,
		"addons/metamod/bin/linuxsteamrt64/libserver.so":     true,
		"addons/sourcemod/bin/x64/sourcemod.2.tf2.dll":       true,
		"addons/sourcemod/extensions/x64/sdktools.ext.so":    true,
		"addons/sourcemod/bin/sourcemod_mm.x64.dll":          true,
		"addons/metamod/myplugin_x64.vdf":                    true,
		"addons/metamod.vdf":                                 false,
		"addons/metamod/bin/server.dll":                      false,
		"addons/metamod/bin/metamod.2.l4d.dll":               false,
		"addons/sourcemod/bin/sourcemod_mm.dll":              false,
		"addons/sourcemod/extensions/sdktools.ext.2.l4d.dll": false,
		"addons/sourcemod/plugins/x64_stats.smx":             false,
		"cfg/sourcemod/x64/a.cfg":                            false, // not in addons/
		"bin/x64/engine.dll":                                 false,
	} {
		if got := x64Only(filepath.FromSlash(rel)); got != want { // as the copy gives it: with \ on Windows
			t.Errorf("%s: %v, want %v", rel, got, want)
		}
	}
}

// A 32-bit server: no 64-bit program nor engine folder in its folder (whatever its game lists).
func TestOnly32(t *testing.T) {
	src := &games.Game{Engine: games.Source, Game: "left4dead", GameDir: "left4dead"}
	server := func(files ...string) config.Server {
		dir := t.TempDir()
		for _, f := range files {
			p := filepath.Join(dir, filepath.FromSlash(f))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte("x"), 0o755)
		}
		return config.Server{ID: "a", InstallDir: dir}
	}
	for _, c := range []struct {
		files []string
		want  bool
	}{
		{[]string{"srcds.exe", "bin/engine.dll"}, true},        // L4D on Windows
		{[]string{"srcds_run", "srcds_linux"}, true},           // on Linux
		{[]string{"srcds.exe", "srcds_win64.exe"}, false},      // TF2, CS:S…
		{[]string{"srcds_x64.exe"}, false},                     // Insurgency
		{[]string{"srcds_run", "srcds_linux64"}, false},        // TF2 on Linux
		{[]string{"srcds.exe", "bin/x64/engine.dll"}, false},   // its 64-bit engine
		{[]string{"srcds.exe", "bin/win64/engine.dll"}, false}, // GMod's
	} {
		if got := only32(server(c.files...), src); got != c.want {
			t.Errorf("%v: %v, want %v", c.files, got, c.want)
		}
	}
	s := server("srcds.exe")
	s.Exe = filepath.Join(t.TempDir(), "srcds_win64.exe") // elsewhere
	if only32(s, src) {
		t.Error("its program is a 64-bit one")
	}
	if only32(config.Server{InstallDir: filepath.Join(t.TempDir(), "none")}, src) {
		t.Error("a folder not there is not taken as 32-bit")
	}
	for _, e := range []string{games.GoldSrc, games.Source2, games.Other} {
		if only32(server("srcds.exe"), &games.Game{Engine: e}) {
			t.Errorf("%s: only the Source games", e)
		}
	}
}

// The path a .vdf has to give: through the game folder for Left 4 Dead, the package's for the others, the server's
// own through its folder kept.
func TestPluginFileFor(t *testing.T) {
	l4d := &games.Game{Engine: games.Source, Game: "left4dead", GameDir: "left4dead", MetamodGamePath: true}
	tf2 := &games.Game{Engine: games.Source, Game: "tf", GameDir: "tf"}
	const mm = "addons/metamod/bin/server"
	for _, c := range []struct {
		g        *games.Game
		pkg, own string
		want     string
		why      int
	}{
		{l4d, mm, "", "../left4dead/addons/metamod/bin/server", vdfGamePath},
		{l4d, mm, mm, "../left4dead/addons/metamod/bin/server", vdfGamePath},
		{l4d, "../left4dead2/addons/metamod/bin/server", "", "../left4dead/addons/metamod/bin/server", vdfGamePath},
		{l4d, mm, `..\left4dead\addons\metamod\bin\server.dll`, `..\left4dead\addons\metamod\bin\server.dll`, vdfOwn}, // its own, as it wrote it
		{l4d, "addons/metamod/bin/win64/server", "", "../left4dead/addons/metamod/bin/win64/server", vdfGamePath},
		{tf2, mm, "", mm, vdfAsIs},
		{tf2, mm, mm, mm, vdfAsIs},
		{tf2, mm, "../tf/addons/metamod/bin/server", "../tf/addons/metamod/bin/server", vdfOwn}, // made with the VDF generator
		{tf2, mm, "../tf/addons/metamod/bin/old/server", mm, vdfAsIs},                           // another file: not kept
		{tf2, "../tf/addons/metamod/bin/server", "", "../tf/addons/metamod/bin/server", vdfAsIs},
		{tf2, "../left4dead2/addons/metamod/bin/server", "", mm, vdfOther},
		{tf2, "addons/metamod/bin/linux64/server", "", "addons/metamod/bin/linux64/server", vdfAsIs},
		{l4d, "C:/mm/server", "", "C:/mm/server", vdfAsIs}, // not into addons/: as it is
		{l4d, "../../x/addons/a", "", "../../x/addons/a", vdfAsIs},
	} {
		got, why := pluginFileFor(c.g, c.pkg, c.own)
		if got != c.want || why != c.why {
			t.Errorf("%s %q (own %q): %q %d, want %q %d", c.g.Game, c.pkg, c.own, got, why, c.want, c.why)
		}
	}
}

// A push into Left 4 Dead: metamod.vdf with the path through left4dead/, no 64-bit file; kept as it is by the next
// push. Into TF2 (64-bit): the package as it is. Into a mod whose metamod.vdf was fixed by hand: that path kept.
func TestPushPluginVDF(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		t.Skip("the games' programs are those of Windows and Linux")
	}
	m := testAddonManager(t)
	m.Cfg.Backups.Before = false
	exe := map[bool]string{false: "srcds.exe", true: "srcds_win64.exe"}
	if runtime.GOOS == "linux" {
		exe = map[bool]string{false: "srcds_run", true: "srcds_linux64"}
	}
	cat := games.Catalog{
		"l4d": {Key: "l4d", Short: "L4D", Engine: games.Source, Game: "left4dead", GameDir: "left4dead", MetamodGamePath: true,
			Exe: map[string][]string{runtime.GOOS: {exe[false]}}},
		"tf2": {Key: "tf2", Short: "TF2", Engine: games.Source, Game: "tf", GameDir: "tf", Exe: map[string][]string{runtime.GOOS: {exe[true], exe[false]}}},
		"fof": {Key: "fof", Short: "FoF", Engine: games.Source, Game: "fistful_of_frags", GameDir: "fistful_of_frags", Exe: map[string][]string{runtime.GOOS: {exe[false]}}},
	}
	m.SetCatalog(cat)
	const stock = "\"Plugin\"\n{\n\t\"file\"\t\"addons/metamod/bin/server\"\n}\n"
	pkg, _ := m.PackagePath("metamod2")
	for rel, text := range map[string]string{
		"addons/metamod.vdf":                         stock,
		"addons/metamod_x64.vdf":                     "\"Plugin\"\n{\n\t\"file\"\t\"addons/metamod/bin/win64/server\"\n}\n",
		"addons/metamod/bin/server.dll":              "loader",
		"addons/metamod/bin/metamod.2.l4d.dll":       "l4d",
		"addons/metamod/bin/win64/server.dll":        "loader64",
		"addons/metamod/bin/win64/metamod.2.tf2.dll": "tf2",
		"addons/metamod/metaplugins.ini":             "",
	} {
		p := filepath.Join(pkg, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(text), 0o644)
	}
	newServer := func(id, game string, b64 bool) (config.Server, string) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, exe[false]), []byte("x"), 0o755)
		if b64 {
			os.WriteFile(filepath.Join(dir, exe[true]), []byte("x"), 0o755)
		}
		s := &config.Server{ID: id, Name: id, Game: game, InstallDir: dir, Packages: []string{"metamod2"}}
		m.Cfg.Servers = append(m.Cfg.Servers, s)
		return *s, filepath.Join(dir, cat[game].GameDir, "addons")
	}
	push := func(id string) {
		t.Helper()
		done := make(chan error, 1)
		if err := m.pushAddons(id, "", "t", false, func(e error) { done <- e }); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the push did not end")
		}
	}
	read := func(dir, rel string) string {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return "-"
		}
		return string(b)
	}
	saidOf := func(id, part string) int {
		n := 0
		for _, e := range m.Log.Recent(id, 100) {
			if strings.Contains(e.Text, part) {
				n++
			}
		}
		return n
	}

	// Left 4 Dead (32-bit): the path through its folder, and none of the 64-bit files
	_, l4d := newServer("l4d", "l4d", false)
	push("l4d")
	want := "\"Plugin\"\n{\n\t\"file\"\t\"../left4dead/addons/metamod/bin/server\"\n}\n"
	if got := read(l4d, "metamod.vdf"); got != want {
		t.Fatalf("L4D metamod.vdf: %q", got)
	}
	if read(l4d, "metamod_x64.vdf") != "-" || read(l4d, "metamod/bin/server.dll") != "loader" || read(l4d, "metamod/bin/metamod.2.l4d.dll") != "l4d" {
		t.Fatal("L4D files")
	}
	if _, err := os.Stat(filepath.Join(l4d, "metamod", "bin", "win64")); err == nil {
		t.Fatal("L4D got the 64-bit folder")
	}
	if saidOf("l4d", "addons/metamod.vdf: path set to ../left4dead/addons/metamod/bin/server, as L4D needs it") != 1 || saidOf("l4d", "3 64-bit files left out") != 1 {
		t.Fatalf("L4D activity: %+v", m.Log.Recent("l4d", 5))
	}
	// pushed again: metamod.vdf is right, kept as it is (not written again, nothing said of it)
	st, _ := os.Stat(filepath.Join(l4d, "metamod.vdf"))
	push("l4d")
	st2, _ := os.Stat(filepath.Join(l4d, "metamod.vdf"))
	if read(l4d, "metamod.vdf") != want || !st2.ModTime().Equal(st.ModTime()) || saidOf("l4d", "path set to") != 1 {
		t.Fatal("L4D: written again")
	}
	// a new Metamod puts its own metamod.vdf in the package: the path again
	os.WriteFile(filepath.Join(pkg, "addons", "metamod.vdf"), []byte(strings.ReplaceAll(stock, "\n", "\r\n")), 0o644)
	push("l4d")
	if got := read(l4d, "metamod.vdf"); got != strings.ReplaceAll(want, "\n", "\r\n") {
		t.Fatalf("L4D after a new metamod.vdf: %q", got)
	}
	os.WriteFile(filepath.Join(pkg, "addons", "metamod.vdf"), []byte(stock), 0o644)
	// put back as the package has it by hand (an upload): right again at its start
	os.WriteFile(filepath.Join(l4d, "metamod.vdf"), []byte(stock), 0o644)
	s, g, _, _ := m.lookup("l4d")
	m.fixPluginVDFs(nil, s, g, nil)
	if got := read(l4d, "metamod.vdf"); got != want {
		t.Fatalf("L4D at its start: %q", got)
	}

	// TF2 (64-bit): as the package has it, with its 64-bit files
	_, tf := newServer("tf2", "tf2", true)
	push("tf2")
	if read(tf, "metamod.vdf") != stock || read(tf, "metamod_x64.vdf") == "-" || read(tf, "metamod/bin/win64/metamod.2.tf2.dll") != "tf2" {
		t.Fatal("TF2 files")
	}
	if saidOf("tf2", "path") != 0 || saidOf("tf2", "64-bit files left out") != 0 {
		t.Fatalf("TF2 activity: %+v", m.Log.Recent("tf2", 5))
	}
	s, g, _, _ = m.lookup("tf2")
	m.fixPluginVDFs(nil, s, g, nil) // a start: nothing to do for TF2
	if read(tf, "metamod.vdf") != stock {
		t.Fatal("TF2 changed at its start")
	}

	// A mod the catalog says nothing of, its metamod.vdf fixed by hand: the push keeps that path
	_, fof := newServer("fof", "fof", false)
	os.MkdirAll(fof, 0o755)
	own := "\"Plugin\"\n{\n\t\"file\"\t\"../fistful_of_frags/addons/metamod/bin/server\"\n}\n"
	os.WriteFile(filepath.Join(fof, "metamod.vdf"), []byte(own), 0o644)
	push("fof")
	if got := read(fof, "metamod.vdf"); got != own || read(fof, "metamod_x64.vdf") != "-" {
		t.Fatalf("FoF metamod.vdf: %q", got)
	}
	if saidOf("fof", "metamod.vdf") != 0 {
		t.Fatal("FoF: its own was right, nothing to say")
	}
	// its own written another way (Windows slashes): the package's copied, then that path put back
	os.WriteFile(filepath.Join(fof, "metamod.vdf"), []byte("Plugin { file \"..\\fistful_of_frags\\addons\\metamod\\bin\\server\" }"), 0o644)
	push("fof")
	if got := read(fof, "metamod.vdf"); got != "\"Plugin\"\n{\n\t\"file\"\t\"..\\fistful_of_frags\\addons\\metamod\\bin\\server\"\n}\n" {
		t.Fatalf("FoF metamod.vdf: %q", got)
	}
	if saidOf("fof", "addons/metamod.vdf: its own path kept") != 1 {
		t.Fatalf("FoF activity: %+v", m.Log.Recent("fof", 5))
	}
}

// The built-in games that load Metamod only through their folder: Left 4 Dead and Left 4 Dead 2.
func TestBuiltinMetamodGamePath(t *testing.T) {
	for key, g := range games.Builtin() {
		if want := key == "l4d" || key == "l4d2"; g.MetamodGamePath != want {
			t.Errorf("%s: metamod_game_path %v", key, g.MetamodGamePath)
		}
	}
}

// Metamod's folder deleted and only Metamod pushed back: sourcemod.vdf is put back before the start, from its
// package. Not one turned off by hand, of a plugin not there, or loaded by metaplugins.ini.
func TestRestoreMetamodPlugins(t *testing.T) {
	m := testAddonManager(t)
	write := func(dir string, files map[string]string) {
		for rel, text := range files {
			p := filepath.Join(dir, filepath.FromSlash(rel))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(text), 0o644)
		}
	}
	const smVDF = "\"Metamod Plugin\"\n{\n\t\"alias\"\t\"sourcemod\"\n\t\"file\"\t\"addons/sourcemod/bin/sourcemod_mm\"\n}\n"
	mm, _ := m.PackagePath("metamod2")
	sm, _ := m.PackagePath("sourcemod")
	write(mm, map[string]string{"addons/metamod.vdf": "\"Plugin\" { \"file\" \"addons/metamod/bin/server\" }", "addons/metamod/metaplugins.ini": "; none\n"})
	write(sm, map[string]string{
		"addons/metamod/sourcemod.vdf":          smVDF,
		"addons/metamod/x_x64.vdf":              "\"Metamod Plugin\" { \"file\" \"addons/x/bin/x64/x\" }",
		"addons/sourcemod/bin/sourcemod_mm.dll": "sm",
	})
	l4d := &games.Game{Key: "l4d", Short: "L4D", Engine: games.Source, Game: "left4dead", GameDir: "left4dead"}
	server := func() (config.Server, string) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "srcds.exe"), []byte("x"), 0o755) // 32-bit
		write(filepath.Join(dir, "left4dead"), map[string]string{
			"addons/metamod/metaplugins.ini":            "; none\n",
			"addons/sourcemod/bin/sourcemod_mm_i486.so": "sm",
			"addons/x/bin/x64/x.so":                     "x",
		})
		return config.Server{ID: "l4d", Name: "L4D - Server 1", Game: "l4d", InstallDir: dir, Packages: []string{"metamod2", "sourcemod"}},
			filepath.Join(dir, "left4dead", "addons", "metamod")
	}
	vdf := func(dir string) string {
		b, err := os.ReadFile(filepath.Join(dir, "sourcemod.vdf"))
		if err != nil {
			return "-"
		}
		return string(b)
	}

	s, dir := server()
	m.restoreMetamodPlugins(s, l4d)
	if vdf(dir) != smVDF {
		t.Fatalf("not put back: %q", vdf(dir))
	}
	if _, err := os.Stat(filepath.Join(dir, "x_x64.vdf")); err == nil {
		t.Fatal("a 64-bit one, on a 32-bit server")
	}
	said := 0
	for _, e := range m.Log.Recent("l4d", 10) {
		if e.Text == "addons/metamod/sourcemod.vdf was missing: put back from the sourcemod package (Metamod loads addons/sourcemod/bin/sourcemod_mm by it)" {
			said++
		}
	}
	if said != 1 {
		t.Fatalf("%+v", m.Log.Recent("l4d", 10))
	}
	m.restoreMetamodPlugins(s, l4d) // there now: nothing more
	if len(m.Log.Recent("l4d", 10)) != 1 {
		t.Fatalf("%+v", m.Log.Recent("l4d", 10))
	}

	// left out: turned off by hand, SourceMod not on the server, loaded by metaplugins.ini, the server without its
	// addons, no Metamod on it, or not one of its packages
	for name, set := range map[string]func(s *config.Server, dir string){
		"renamed": func(_ *config.Server, dir string) {
			os.WriteFile(filepath.Join(dir, "SourceMod.vdf.disabled"), nil, 0o644)
		},
		"moved": func(_ *config.Server, dir string) { write(dir, map[string]string{"disabled/sourcemod.vdf": smVDF}) },
		"no plugin": func(s *config.Server, _ string) {
			os.RemoveAll(filepath.Join(s.InstallDir, "left4dead", "addons", "sourcemod"))
		},
		"ini": func(_ *config.Server, dir string) {
			write(dir, map[string]string{"metaplugins.ini": "; mine\naddons/sourcemod/bin/sourcemod_mm\n"})
		},
		"no metamod":  func(_ *config.Server, dir string) { os.RemoveAll(dir) },
		"no packages": func(s *config.Server, _ string) { s.Packages = []string{"metamod2"} },
		"vanilla": func(s *config.Server, _ string) {
			s.Vanilla = true
			m.state.update(s.ID, func(v *savedServer) { v.Vanilla = "sourcemod" })
		},
	} {
		s, dir := server()
		set(&s, dir)
		m.restoreMetamodPlugins(s, l4d)
		m.state.update(s.ID, func(v *savedServer) { v.Vanilla = "" })
		if vdf(dir) != "-" {
			t.Errorf("%s: put back", name)
		}
	}

	// a commented line of metaplugins.ini does not count
	s, dir = server()
	write(dir, map[string]string{"metaplugins.ini": ";addons/sourcemod/bin/sourcemod_mm\n"})
	m.restoreMetamodPlugins(s, l4d)
	if vdf(dir) != smVDF {
		t.Fatal("commented out in metaplugins.ini: put back")
	}

	// CS2: CounterStrikeSharp's, unless the server is set to start without Metamod
	cs2 := &games.Game{Key: "cs2", Short: "CS2", Engine: games.Source2, Game: "csgo", GameDir: "game/csgo", Metamod: true}
	css, _ := m.PackagePath("counterstrikesharp")
	const cssVDF = "\"Metamod Plugin\"\n{\n\t\"alias\"\t\"counterstrikesharp\"\n\t\"file\"\t\"addons/counterstrikesharp/bin/win64/counterstrikesharp\"\n}\n"
	write(css, map[string]string{"addons/metamod/counterstrikesharp.vdf": cssVDF})
	for _, never := range []bool{false, true} {
		cdir := t.TempDir()
		write(filepath.Join(cdir, "game", "csgo"), map[string]string{
			"addons/metamod/metaplugins.ini":                             "",
			"addons/counterstrikesharp/bin/win64/counterstrikesharp.dll": "css",
		})
		s := config.Server{ID: "cs2", Name: "CS2", Game: "cs2", InstallDir: cdir, Packages: []string{"counterstrikesharp"}}
		if never {
			off := false
			s.Metamod = &off
		}
		m.restoreMetamodPlugins(s, cs2)
		b, _ := os.ReadFile(filepath.Join(cdir, "game", "csgo", "addons", "metamod", "counterstrikesharp.vdf"))
		if (string(b) == cssVDF) == never {
			t.Errorf("CS2 (Metamod never %v): %q", never, b)
		}
	}
}
