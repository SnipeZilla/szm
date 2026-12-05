package manager

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/SnipeZilla/szm/internal/config"
	"github.com/SnipeZilla/szm/internal/events"
	"github.com/SnipeZilla/szm/internal/games"
	"github.com/SnipeZilla/szm/internal/kv"
)

// A Source game loads the server plugins its addons/*.vdf name. Metamod:Source's metamod.vdf says
// "addons/metamod/bin/server", which most games find; a few find it only through their game folder:
// "../left4dead/addons/metamod/bin/server" (Left 4 Dead: metamod_game_path in the catalog). A push writes the
// package's .vdf over the server's: the path of each is checked then, and written as the game needs it. A .vdf the
// server already has as it must be is kept as it is. A server whose own .vdf went through its game folder (written
// by hand, for a game the catalog does not say it of) keeps that path.
//
// A 32-bit server (Left 4 Dead, most mods) gets no 64-bit file of an addon: Metamod's metamod_x64.vdf would only
// fail to load at each start.

// x64Only tells whether a file or folder of an addons package (its path in the game folder) is only for a 64-bit
// server: metamod_x64.vdf (a plugin's <name>_x64.vdf), the 64-bit folders of Metamod and SourceMod (bin/win64,
// bin/linux64, bin/linuxsteamrt64, bin/osx64, bin/x64, extensions/x64), SourceMod's 64-bit loader
// (sourcemod_mm.x64.dll).
func x64Only(rel string) bool {
	parts := strings.Split(strings.ToLower(strings.Trim(filepath.ToSlash(rel), "/")), "/")
	if len(parts) < 2 || parts[0] != "addons" {
		return false
	}
	for _, p := range parts[1:] {
		switch p {
		case "x64", "win64", "linux64", "linuxsteamrt64", "osx64":
			return true
		}
	}
	base := parts[len(parts)-1]
	return strings.HasSuffix(base, "_x64.vdf") || strings.Contains(base, ".x64.")
}

// only32 tells whether a Source server runs only as a 32-bit program: its folder has no 64-bit one
// (srcds_win64.exe, srcds_x64.exe, srcds_linux64, srcds_run_64…) and no 64-bit engine folder (bin/x64, bin/win64,
// bin/linux64). A folder that cannot be read is not taken as 32-bit.
func only32(s config.Server, g *games.Game) bool {
	if g == nil || g.Engine != games.Source {
		return false
	}
	is64 := func(name string) bool {
		n := strings.ToLower(name)
		return strings.HasPrefix(n, "srcds") && strings.Contains(n, "64")
	}
	if s.Exe != "" && is64(filepath.Base(s.Exe)) {
		return false
	}
	entries, err := os.ReadDir(s.InstallDir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && is64(e.Name()) {
			return false
		}
	}
	for _, d := range []string{"x64", "win64", "linux64"} {
		if st, err := os.Stat(filepath.Join(s.InstallDir, "bin", d)); err == nil && st.IsDir() {
			return false
		}
	}
	return true
}

// pushSkip: the files a push leaves out of a server (nil: none).
func pushSkip(s config.Server, g *games.Game) func(rel string) bool {
	if only32(s, g) {
		return x64Only
	}
	return nil
}

// pluginPathKey is a .vdf's path to a plugin as it is compared: / for \, lower case, without .dll or .so.
func pluginPathKey(p string) string {
	p = strings.ToLower(strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(p), `\`, "/"), "./"))
	return strings.TrimSuffix(strings.TrimSuffix(p, ".dll"), ".so")
}

func samePluginPath(a, b string) bool { return pluginPathKey(a) == pluginPathKey(b) }

// inAddons gives a plugin's path in the game folder (addons/metamod/bin/server) from a .vdf's: that path, or the
// same through a game folder (../left4dead/addons/metamod/bin/server). False for any other path (left as it is).
func inAddons(p string) (string, bool) {
	p = strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(p), `\`, "/"), "./")
	if rest, ok := strings.CutPrefix(p, "../"); ok {
		_, after, found := strings.Cut(rest, "/")
		if !found {
			return "", false
		}
		p = after
	}
	if len(p) > len("addons/") && strings.EqualFold(p[:len("addons/")], "addons/") {
		return p, true
	}
	return "", false
}

// Why a .vdf gets another path
const (
	vdfAsIs     = iota
	vdfGamePath // the game finds plugins only through its folder (metamod_game_path)
	vdfOwn      // the server's own path through its game folder, kept
	vdfOther    // the package's went through another game's folder
)

// pluginFileFor: the path a .vdf has to give on a server of the game, for the one in the package's (pkg); own is
// the one the server's .vdf had before the push ("" none).
func pluginFileFor(g *games.Game, pkg, own string) (string, int) {
	rel, ok := inAddons(pkg)
	if !ok {
		return pkg, vdfAsIs // not a path into addons/: as the package has it
	}
	via := "../" + strings.Trim(filepath.ToSlash(g.GameDir), "/") + "/" + rel
	switch {
	case own != "" && samePluginPath(own, via):
		return own, vdfOwn
	case g.MetamodGamePath:
		return via, vdfGamePath
	case samePluginPath(pkg, via):
		return pkg, vdfAsIs
	case samePluginPath(pkg, rel):
		return pkg, vdfAsIs
	}
	return rel, vdfOther
}

type vdfFile struct{ name, text string }

// readVDFs gives the .vdf files of a folder (not of its sub-folders).
func readVDFs(dir string) []vdfFile {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []vdfFile
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".vdf") {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
			out = append(out, vdfFile{e.Name(), string(b)})
		}
	}
	return out
}

// vdfPlan: a package's .vdf, as a push is about to copy it: its text, and the path the server needs in it ("" the
// package's is right)
type vdfPlan struct {
	text string
	file string
	why  int
}

// planVDFs looks, before a push, at the addons/*.vdf of the packages: the path each one has to give on the server.
// Those the server already has as they must end up (the package's, with that path) are kept as the server has them
// (keep): a push does not write them again each time.
func planVDFs(s config.Server, g *games.Game, dirs []string, skip func(string) bool) (plan map[string]vdfPlan, keep map[string]bool) {
	plan, keep = map[string]vdfPlan{}, map[string]bool{}
	if g == nil || g.Engine != games.Source {
		return plan, keep
	}
	srv := filepath.Join(g.Path(s.InstallDir, g.GameDir), "addons")
	for _, dir := range dirs {
		for _, v := range readVDFs(filepath.Join(dir, "addons")) {
			rel := "addons/" + v.name
			k := strings.ToLower(rel)
			if skip != nil && skip(rel) {
				continue
			}
			delete(keep, k) // a later package's .vdf of the same name is the one copied
			pf, ok := kv.PluginFile(v.text)
			if !ok {
				delete(plan, k)
				continue
			}
			own, has := "", ""
			if b, err := os.ReadFile(filepath.Join(srv, v.name)); err == nil {
				has = string(b)
				own, _ = kv.PluginFile(has)
			}
			file, why := pluginFileFor(g, pf, own)
			p := vdfPlan{text: v.text}
			if !samePluginPath(pf, file) {
				p.file, p.why = file, why
				if want, ok := kv.SetPluginFile(v.text, file); ok && has == want {
					keep[k] = true
				}
			}
			plan[k] = p
		}
	}
	return plan, keep
}

// fixPluginVDFs writes the path a Source game needs into the server's addons/*.vdf: into each one a push just
// copied from a package (plan; one kept as the server had it, or that it changed since, is left as it is), and, for
// a game that finds plugins only through its folder (metamod_game_path), into all of them (at each start too). It
// says what it changed in Activity, and in the console during a push (i).
func (m *Manager) fixPluginVDFs(i *Instance, s config.Server, g *games.Game, plan map[string]vdfPlan) {
	if g == nil || g.Engine != games.Source || (len(plan) == 0 && !g.MetamodGamePath) {
		return
	}
	skip := pushSkip(s, g)
	dir := filepath.Join(g.Path(s.InstallDir, g.GameDir), "addons")
	for _, v := range readVDFs(dir) {
		rel := "addons/" + v.name
		if skip != nil && skip(rel) {
			continue // a 64-bit one, on a 32-bit server: not its own, left as it is
		}
		cur, ok := kv.PluginFile(v.text)
		if !ok {
			continue
		}
		var file string
		var why int
		if p, ok := plan[strings.ToLower(rel)]; ok && v.text == p.text {
			file, why = p.file, p.why // the package's, just copied
		} else if g.MetamodGamePath {
			file, why = pluginFileFor(g, cur, cur)
		}
		if file == "" || samePluginPath(file, cur) {
			continue
		}
		out, ok := kv.SetPluginFile(v.text, file)
		if !ok {
			continue
		}
		if err := config.WriteFileAtomic(filepath.Join(dir, v.name), []byte(out), 0o644); err != nil {
			m.Log.Add(events.Error, s.ID, s.Name, "%s: %v", rel, err)
			continue
		}
		var msg string
		switch why {
		case vdfGamePath:
			msg = fmt.Sprintf("%s: path set to %s, as %s needs it (it was %s)", rel, file, g.Short, cur)
		case vdfOwn:
			msg = fmt.Sprintf("%s: its own path kept, %s (the package's is %s)", rel, file, cur)
		default:
			msg = fmt.Sprintf("%s: path set to %s (the package's, %s, is through another game's folder)", rel, file, cur)
		}
		if i != nil {
			i.say("[addons] " + msg)
		}
		m.Log.Add(events.Info, s.ID, s.Name, "%s", msg)
	}
}

// Metamod loads its plugins by their .vdf in addons/metamod (sourcemod.vdf, counterstrikesharp.vdf…): a plugin
// without it is not loaded, and nothing says so. That happens when addons/metamod is deleted (to put Metamod in
// again) and only Metamod's package is pushed back: the .vdf the other packages had in it are gone.

// restoreMetamodPlugins, before a start: the .vdf in addons/metamod of each Metamod plugin of the server's
// packages whose files are on the server is put back when missing, from its package; Activity says so. Not a .vdf
// turned off by hand (renamed sourcemod.vdf.disabled, or moved into addons/metamod/disabled), nor one of a plugin
// metaplugins.ini loads, nor while the server starts without its addons.
func (m *Manager) restoreMetamodPlugins(s config.Server, g *games.Game) {
	if g == nil || !(g.Engine == games.Source || g.Metamod) || m.vanillaFor(s) != "" || len(s.Packages) == 0 {
		return
	}
	if g.Metamod && s.Metamod != nil && !*s.Metamod {
		return // CS2 set to start without Metamod
	}
	gameDir := g.Path(s.InstallDir, g.GameDir)
	mmDir := filepath.Join(gameDir, "addons", "metamod")
	have, err := os.ReadDir(mmDir)
	if err != nil {
		return // no Metamod on the server
	}
	ini, _ := os.ReadFile(filepath.Join(mmDir, "metaplugins.ini"))
	skip := pushSkip(s, g)
	seen := map[string]bool{}
	for _, pkg := range s.Packages {
		dir, err := m.PackagePath(pkg)
		if err != nil {
			continue
		}
		for _, v := range readVDFs(filepath.Join(dir, "addons", "metamod")) {
			if seen[strings.ToLower(v.name)] {
				continue
			}
			seen[strings.ToLower(v.name)] = true
			file, ok := kv.PluginFile(v.text)
			if !ok || (skip != nil && skip("addons/metamod/"+v.name)) || mmVDFThere(mmDir, have, v.name) ||
				inMetaplugins(string(ini), file) || !pluginThere(gameDir, file) {
				continue
			}
			src := filepath.Join(dir, "addons", "metamod", v.name)
			info, err := os.Stat(src)
			if err == nil {
				err = copyFile(src, filepath.Join(mmDir, v.name), info, nil)
			}
			if err != nil {
				m.Log.Add(events.Error, s.ID, s.Name, "addons/metamod/%s: %v", v.name, err)
				continue
			}
			m.Log.Add(events.Info, s.ID, s.Name, "addons/metamod/%s was missing: put back from the %s package (Metamod loads %s by it)", v.name, pkg, file)
		}
	}
}

// mmVDFThere tells whether addons/metamod has a plugin's .vdf, or had it turned off by hand: renamed
// (sourcemod.vdf.disabled), or moved into addons/metamod/disabled.
func mmVDFThere(mmDir string, have []os.DirEntry, name string) bool {
	for _, e := range have {
		n := e.Name()
		if strings.EqualFold(n, name) || (len(n) > len(name) && strings.EqualFold(n[:len(name)+1], name+".")) {
			return true
		}
	}
	_, err := os.Stat(filepath.Join(mmDir, "disabled", name))
	return err == nil
}

// inMetaplugins tells whether metaplugins.ini (Metamod's other way to load a plugin) has a plugin's file, on a line
// not commented out.
func inMetaplugins(ini, file string) bool {
	key := pluginPathKey(file)
	if rel, ok := inAddons(file); ok {
		key = pluginPathKey(rel)
	}
	for _, line := range strings.Split(ini, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.Contains(strings.ToLower(strings.ReplaceAll(line, `\`, "/")), key) {
			return true
		}
	}
	return false
}

// pluginThere tells whether the binary a Metamod plugin's .vdf loads is on the server: its folder has a file named
// as it, whatever its ending (sourcemod_mm.dll, sourcemod_mm_i486.so, sourcemod_mm.x64.dll…). False for a path out
// of addons/.
func pluginThere(gameDir, file string) bool {
	rel, ok := inAddons(file)
	if !ok {
		return false
	}
	dir, base := path.Split(rel)
	entries, err := os.ReadDir(filepath.Join(gameDir, filepath.FromSlash(dir)))
	if err != nil || base == "" {
		return false
	}
	base = strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(base, ".dll"), ".so"))
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(strings.ToLower(e.Name()), base) {
			return true
		}
	}
	return false
}
