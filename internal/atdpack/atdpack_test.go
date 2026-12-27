package atdpack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, body string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func inst(root, name, ver string) Instance {
	d := filepath.Join(root, name)
	s := filepath.Join(d, "data", "Users", "Shared", "games", "com.mojang")
	return Instance{Name: name, GameVersion: ver, Isolated: true, Dir: d, UsersRoot: filepath.Join(d, "data", "Users"),
		ResourceDir: filepath.Join(s, "resource_packs"), BehaviorDir: filepath.Join(s, "behavior_packs")}
}

func TestFlow(t *testing.T) {
	root := t.TempDir()
	a := inst(root, "A", "1.26.51.1")
	put(t, filepath.Join(a.BehaviorDir, "bp", "manifest.json"), `{ // c
	 "header":{"name":"BP","uuid":"AAA","version":[1,2,0],"min_engine_version":[1,26,70]},
	 "dependencies":[{"uuid":"bbb","version":[1,0,0]},{"module_name":"@minecraft/server","version":"2.0.0-beta"}]}`)
	put(t, filepath.Join(a.ResourceDir, "rp", "manifest.json"), `{"header":{"name":"RP","uuid":"bbb","version":[1,0,0]}}`)
	put(t, filepath.Join(a.Dir, "mods", "m", "manifest.json.close"), `{"name":"Mod","version":"1"}`)
	put(t, filepath.Join(a.Dir, "mods", "LL", "manifest.json"), `{"name":"LeviLamina"}`)
	all := Scan([]Instance{a})
	if len(all) != 3 {
		t.Fatalf("scan: %+v", all)
	}
	var onlyBP []Item
	for _, it := range all {
		if it.Name == "BP" {
			onlyBP = append(onlyBP, it)
		}
	}
	p := Check(onlyBP, all, "1.26.51")
	text := ""
	for _, x := range p {
		text += x.Message + x.Fix + "\n"
	}
	if !HasErrors(p) || !strings.Contains(text, "1.26.70") || !strings.Contains(text, `"RP"`) || !strings.Contains(text, "beta") {
		t.Fatal(text)
	}
	if !HasErrors(Check(all, all, "1.26.70")) { // mod from another version
		t.Fatal("mod version not reported")
	}
	store := filepath.Join(root, "store")
	pack, err := Save(store, "Meu", "1.26.70", all)
	if err != nil || len(List(store)) != 1 {
		t.Fatal(err)
	}
	if _, err := Save(store, "meu", "1.26.70", all); err == nil {
		t.Fatal("duplicate name")
	}
	if _, err := Apply(store, pack.ID, a); err == nil {
		t.Fatal("version mismatch accepted")
	}
	b := inst(root, "B", "1.26.70.3")
	if _, err := Apply(store, pack.ID, b); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(b.BehaviorDir, "bp"), filepath.Join(b.ResourceDir, "rp"), filepath.Join(b.Dir, "mods", "m", "manifest.json")} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(err)
		}
	}
	cm := filepath.Join(b.UsersRoot, "123", "games", "com.mojang")
	world := filepath.Join(cm, "minecraftWorlds", "w1")
	os.MkdirAll(world, 0o755)
	if err := Sync(store, b); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(world, "world_behavior_packs.json"))
	if !strings.Contains(string(got), "aaa") {
		t.Fatal(string(got))
	}
	// A pack removed by the player stays removed.
	put(t, filepath.Join(world, "world_behavior_packs.json"), "[]")
	Sync(store, b)
	got, _ = os.ReadFile(filepath.Join(world, "world_behavior_packs.json"))
	if string(got) != "[]" {
		t.Fatal("re-added")
	}
	global := filepath.Join(cm, "minecraftpe", "global_resource_packs.json")
	if err := SyncMenu(b, true); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(global)
	if !strings.Contains(string(got), MenuUUID) || !strings.Contains(string(got), "bbb") {
		t.Fatal(string(got))
	}
	if _, err := os.Stat(filepath.Join(b.ResourceDir, menuFolder, "textures", "ui", "title.png")); err != nil {
		t.Fatal(err)
	}
	if err := SyncMenu(b, false); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(global)
	if strings.Contains(string(got), MenuUUID) || !strings.Contains(string(got), "bbb") {
		t.Fatal(string(got))
	}
	if Delete(store, "..") == nil {
		t.Fatal("bad id accepted")
	}
}
