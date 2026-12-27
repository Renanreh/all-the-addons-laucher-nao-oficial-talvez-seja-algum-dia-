package atdpack

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const marker = "atd-pack.json"

type state struct {
	PackID string   `json:"packId"`
	Done   []string `json:"done"` // players and worlds already set up
}

type ref struct {
	PackID  string `json:"pack_id"`
	Version []int  `json:"version"`
}

func versionNumbers(v string) []int {
	out := []int{0, 0, 0}
	var a, b, c int
	if n, _ := fmt.Sscanf(v, "%d.%d.%d", &a, &b, &c); n > 0 {
		out = []int{a, b, c}
	}
	return out
}

// mergeRefs adds the packs to a world_*_packs.json or
// global_resource_packs.json list, keeping what is already there.
func mergeRefs(path string, add []ref, remove string) error {
	var list []map[string]any
	if err := readJSON(path, &list); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", path, err) // never overwrite a file we cannot read
	}
	changed := false
	kept := []map[string]any{}
	have := map[string]bool{}
	for _, e := range list {
		id, _ := e["pack_id"].(string)
		if remove != "" && strings.EqualFold(id, remove) {
			changed = true
			continue
		}
		have[strings.ToLower(id)] = true
		kept = append(kept, e)
	}
	for _, r := range add {
		if !have[strings.ToLower(r.PackID)] {
			kept = append(kept, map[string]any{"pack_id": r.PackID, "version": r.Version})
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return writeJSON(path, kept)
}

// comMojangDirs returns the com.mojang folder of every player.
func comMojangDirs(in Instance) []string {
	if in.ComMojangRoot != "" {
		return []string{in.ComMojangRoot}
	}
	var out []string
	for _, user := range subdirs(in.UsersRoot) {
		if !strings.EqualFold(filepath.Base(user), "Shared") {
			out = append(out, filepath.Join(user, "games", "com.mojang"))
		}
	}
	return out
}

func installedUUIDs(dir string) map[string]bool {
	out := map[string]bool{}
	for _, d := range subdirs(dir) {
		if it, ok := readPack(d, ""); ok && it.UUID != "" {
			out[it.UUID] = true
		}
	}
	return out
}

// Apply installs a saved pack into an isolated instance of the same version.
func Apply(store, id string, in Instance) ([]string, error) {
	if !idPattern.MatchString(id) {
		return nil, errors.New("Pack inválido.")
	}
	var p Pack
	if err := readJSON(filepath.Join(store, id, "pack.json"), &p); err != nil {
		return nil, errors.New("Não foi possível ler o pack.")
	}
	if compare(p.GameVersion, in.GameVersion) != 0 {
		return nil, fmt.Errorf("O pack é da versão %s e a instância é %s. Use uma instância da versão %s.", p.GameVersion, in.GameVersion, p.GameVersion)
	}
	if !in.Isolated {
		return nil, errors.New("Ative o \"isolamento de versão\" nesta instância antes de aplicar um pack.")
	}
	mods := 0
	for _, it := range p.Items {
		src := filepath.Join(store, id, filepath.FromSlash(it.Path))
		dstRoot := in.BehaviorDir
		switch it.Kind {
		case KindResource:
			dstRoot = in.ResourceDir
		case KindMod:
			dstRoot = filepath.Join(in.Dir, "mods")
		}
		if it.Kind != KindMod && installedUUIDs(dstRoot)[it.UUID] {
			continue
		}
		dst := filepath.Join(dstRoot, filepath.Base(it.Folder))
		if _, err := os.Stat(dst); err == nil {
			if it.Kind == KindMod {
				continue // already installed
			}
			dst += "_atd_" + filepath.Base(src)
		}
		if err := copyDir(src, dst); err != nil {
			return nil, fmt.Errorf("Falha ao copiar %s: %w", it.Name, err)
		}
		if it.Kind == KindMod {
			mods++
			closed := filepath.Join(dst, "manifest.json.close")
			if _, err := os.Stat(closed); err == nil {
				if err := os.Rename(closed, filepath.Join(dst, "manifest.json")); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := writeJSON(filepath.Join(in.Dir, marker), state{PackID: id}); err != nil {
		return nil, err
	}
	notes := []string{"Pack instalado. Abra o jogo uma vez, feche e abra de novo para os Resource Packs ficarem ativos."}
	if len(p.Items) > 0 && mods > 0 {
		notes = append(notes, "O pack tem mods: a instância precisa ter o LeviLamina instalado.")
	}
	notes = append(notes, "Behavior Packs: o Minecraft só permite ativar por mundo. Crie o mundo, feche o jogo e abra de novo: o launcher ativa os packs nele.")
	return notes, Sync(store, in)
}

// Sync runs before a launch: it activates the pack of the instance for new
// players and new worlds. Each one is set up once, so packs the player
// removes later stay removed.
func Sync(store string, in Instance) error {
	path := filepath.Join(in.Dir, marker)
	var s state
	if readJSON(path, &s) != nil || !idPattern.MatchString(s.PackID) || !in.Isolated {
		return nil
	}
	var p Pack
	if readJSON(filepath.Join(store, s.PackID, "pack.json"), &p) != nil {
		return nil
	}
	var res, beh []ref
	for _, it := range p.Items {
		r := ref{PackID: it.UUID, Version: versionNumbers(it.Version)}
		switch it.Kind {
		case KindResource:
			res = append(res, r)
		case KindBehavior:
			beh = append(beh, r)
		}
	}
	var errs []error
	setUp := func(key string, fn func() error) {
		if slices.Contains(s.Done, key) {
			return
		}
		if err := fn(); err != nil {
			errs = append(errs, err)
			return
		}
		s.Done = append(s.Done, key)
	}
	for _, cm := range comMojangDirs(in) {
		if len(res) > 0 {
			setUp(cm, func() error {
				return mergeRefs(filepath.Join(cm, "minecraftpe", "global_resource_packs.json"), res, "")
			})
		}
		for _, world := range subdirs(filepath.Join(cm, "minecraftWorlds")) {
			setUp(world, func() error {
				var e1, e2 error
				if len(beh) > 0 {
					e1 = mergeRefs(filepath.Join(world, "world_behavior_packs.json"), beh, "")
				}
				if len(res) > 0 {
					e2 = mergeRefs(filepath.Join(world, "world_resource_packs.json"), res, "")
				}
				return errors.Join(e1, e2)
			})
		}
	}
	errs = append(errs, writeJSON(path, s))
	return errors.Join(errs...)
}

// MenuUUID identifies the built-in "All the Addons" main menu resource pack.
const MenuUUID = "6f0c2b1e-8a4d-4c57-9b21-0a7d3e5f91c4"

const menuFolder = "atd_menu"

//go:embed assets/*.png
var menuAssets embed.FS

// SyncMenu installs and activates the menu pack, or removes it.
func SyncMenu(in Instance, enabled bool) error {
	if in.ResourceDir == "" {
		return nil
	}
	dir := filepath.Join(in.ResourceDir, menuFolder)
	var errs []error
	if enabled {
		ui := filepath.Join(dir, "textures", "ui")
		if err := os.MkdirAll(ui, 0o755); err != nil {
			return err
		}
		entries, err := menuAssets.ReadDir("assets")
		if err != nil {
			return err
		}
		for _, e := range entries {
			b, err := menuAssets.ReadFile("assets/" + e.Name())
			if err != nil {
				return err
			}
			target := filepath.Join(ui, e.Name())
			if e.Name() == "pack_icon.png" {
				target = filepath.Join(dir, e.Name())
			}
			if err := os.WriteFile(target, b, 0o644); err != nil {
				return err
			}
		}
		version := []int{1, 0, 0}
		if err := writeJSON(filepath.Join(dir, "manifest.json"), map[string]any{
			"format_version": 2,
			"header": map[string]any{
				"name": "All the Addons - Menu", "description": "Menu inicial com nuvens",
				"uuid": MenuUUID, "version": version, "min_engine_version": []int{1, 20, 0},
			},
			"modules": []any{map[string]any{"type": "resources", "uuid": "b3a91d07-52e6-4f18-a0c9-7d4418e2a6b5", "version": version}},
		}); err != nil {
			return err
		}
	}
	for _, cm := range comMojangDirs(in) {
		path := filepath.Join(cm, "minecraftpe", "global_resource_packs.json")
		if enabled {
			errs = append(errs, mergeRefs(path, []ref{{MenuUUID, []int{1, 0, 0}}}, ""))
		} else if _, err := os.Stat(path); err == nil {
			errs = append(errs, mergeRefs(path, nil, MenuUUID))
		}
	}
	if !enabled {
		errs = append(errs, os.RemoveAll(dir))
	}
	return errors.Join(errs...)
}
