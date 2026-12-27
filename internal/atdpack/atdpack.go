// Package atdpack implements All the Addons "packs": named sets of mods,
// behavior packs and resource packs that can be applied to an instance.
// It only uses the standard library.
package atdpack

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	KindMod      = "mod"
	KindBehavior = "behavior"
	KindResource = "resource"
)

// Item is one installable mod or pack found on disk.
type Item struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Instance    string   `json:"instance"`
	GameVersion string   `json:"gameVersion"`
	UUID        string   `json:"uuid"`
	MinEngine   string   `json:"minEngine"`
	DependsOn   []string `json:"dependsOn"`
	BetaAPI     bool     `json:"betaApi"`
	Folder      string   `json:"folder"`
	Path        string   `json:"path"`
}

type Problem struct {
	Severity string `json:"severity"` // "error" or "warning"
	Item     string `json:"item"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

type Pack struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	GameVersion string `json:"gameVersion"`
	CreatedAt   string `json:"createdAt"`
	Items       []Item `json:"items"`
}

// Instance is what atdpack needs to know about a launcher instance.
type Instance struct {
	Name          string
	GameVersion   string
	Isolated      bool
	Dir           string // instance folder (holds mods/)
	ResourceDir   string // resource_packs
	BehaviorDir   string // behavior_packs
	UsersRoot     string // GDK: folder with one directory per player
	ComMojangRoot string // UWP
}

// stripComments removes // and /* */ comments and a BOM, which Bedrock
// accepts in manifests.
func stripComments(b []byte) []byte {
	b = []byte(strings.TrimPrefix(string(b), "\ufeff"))
	out := make([]byte, 0, len(b))
	inString := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(b) {
				i++
				out = append(out, b[i])
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '/' && i+1 < len(b) && b[i+1] == '/' {
			for i < len(b) && b[i] != '\n' {
				i++
			}
			out = append(out, '\n')
			continue
		}
		if c == '/' && i+1 < len(b) && b[i+1] == '*' {
			i += 2
			for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		if c == '"' {
			inString = true
		}
		out = append(out, c)
	}
	return out
}

func versionText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		parts := make([]string, 0, len(t))
		for _, p := range t {
			if n, ok := p.(float64); ok {
				parts = append(parts, strconv.Itoa(int(n)))
			}
		}
		return strings.Join(parts, ".")
	}
	return ""
}

// gameParts returns major, minor, patch. "26.70" is read as "1.26.70".
func gameParts(v string) [3]int {
	var nums []int
	for _, s := range strings.FieldsFunc(v, func(r rune) bool { return r < '0' || r > '9' }) {
		n, _ := strconv.Atoi(s)
		nums = append(nums, n)
	}
	if len(nums) > 0 && nums[0] >= 20 {
		nums = append([]int{1}, nums...)
	}
	var out [3]int
	copy(out[:], nums)
	return out
}

func compare(a, b string) int {
	x, y := gameParts(a), gameParts(b)
	for i := range x {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

type manifest struct {
	Header struct {
		Name    string `json:"name"`
		UUID    string `json:"uuid"`
		Version any    `json:"version"`
		Min     any    `json:"min_engine_version"`
	} `json:"header"`
	Dependencies []struct {
		UUID       string `json:"uuid"`
		ModuleName string `json:"module_name"`
		Version    any    `json:"version"`
	} `json:"dependencies"`
}

// readPack reads a behavior or resource pack folder.
func readPack(dir, kind string) (Item, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return Item{}, false
	}
	it := Item{Kind: kind, Path: dir, Folder: filepath.Base(dir), Name: filepath.Base(dir)}
	var m manifest
	if json.Unmarshal(stripComments(raw), &m) != nil {
		return it, true // listed, and reported by Check as broken
	}
	it.UUID = strings.ToLower(strings.TrimSpace(m.Header.UUID))
	it.Version = versionText(m.Header.Version)
	it.MinEngine = versionText(m.Header.Min)
	name := strings.TrimSpace(m.Header.Name)
	if name != "" && name != "pack.name" {
		it.Name = name
	}
	for _, d := range m.Dependencies {
		if d.UUID != "" {
			it.DependsOn = append(it.DependsOn, strings.ToLower(d.UUID))
		}
		if v, ok := d.Version.(string); ok && d.ModuleName != "" && strings.Contains(v, "beta") {
			it.BetaAPI = true
		}
	}
	return it, true
}

func readMod(dir string) (Item, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		if raw, err = os.ReadFile(filepath.Join(dir, "manifest.json.close")); err != nil {
			return Item{}, false
		}
	}
	var m struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	it := Item{Kind: KindMod, Path: dir, Folder: filepath.Base(dir), Name: filepath.Base(dir)}
	if json.Unmarshal(stripComments(raw), &m) == nil {
		if m.Name != "" {
			it.Name = m.Name
		}
		it.Version = m.Version
	}
	return it, true
}

func subdirs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil || dir == "" {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// Scan lists the mods and addons of all instances, each folder once.
func Scan(instances []Instance) []Item {
	seen := map[string]bool{}
	out := []Item{}
	add := func(it Item, ok bool, in Instance) {
		if !ok || seen[it.Path] || it.UUID == MenuUUID || strings.EqualFold(it.Name, "levilamina") {
			return
		}
		seen[it.Path] = true
		it.ID = it.Kind + ":" + filepath.ToSlash(it.Path)
		// Shared (not isolated) addon folders belong to no single instance.
		if it.Kind == KindMod || in.Isolated {
			it.Instance, it.GameVersion = in.Name, in.GameVersion
		}
		out = append(out, it)
	}
	for _, in := range instances {
		for _, d := range subdirs(filepath.Join(in.Dir, "mods")) {
			it, ok := readMod(d)
			add(it, ok, in)
		}
		for _, d := range subdirs(in.BehaviorDir) {
			it, ok := readPack(d, KindBehavior)
			add(it, ok, in)
		}
		for _, d := range subdirs(in.ResourceDir) {
			it, ok := readPack(d, KindResource)
			add(it, ok, in)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Select returns the items with the given IDs.
func Select(all []Item, ids []string) []Item {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := []Item{}
	for _, it := range all {
		if want[it.ID] {
			out = append(out, it)
		}
	}
	return out
}

// Check reports everything that would stop the selection from working.
func Check(selected, all []Item, gameVersion string) []Problem {
	out := []Problem{}
	add := func(sev, item, msg, fix string) { out = append(out, Problem{sev, item, msg, fix}) }
	if len(selected) == 0 {
		add("error", "", "Nenhum item selecionado.", "Marque pelo menos um mod ou addon.")
	}
	if gameParts(gameVersion) == [3]int{} {
		add("error", "", "Escolha a versão do jogo.", "Selecione uma versão, por exemplo 1.26.70.")
		return out
	}
	have := map[string]string{}
	for _, it := range selected {
		if it.UUID == "" {
			continue
		}
		if other, dup := have[it.UUID]; dup {
			add("error", it.Name, "É o mesmo addon que \""+other+"\" (identificador repetido).", "Desmarque uma das duas cópias.")
		}
		have[it.UUID] = it.Name
	}
	for _, it := range selected {
		if it.Kind == KindMod {
			if it.GameVersion != "" && compare(it.GameVersion, gameVersion) != 0 {
				add("error", it.Name, fmt.Sprintf("Este mod está instalado para a versão %s, mas o pack é da versão %s. Mods costumam funcionar só na versão em que foram feitos.", it.GameVersion, gameVersion),
					fmt.Sprintf("Mude a versão do pack para %s, ou instale a edição do mod feita para %s e selecione essa.", it.GameVersion, gameVersion))
			}
			continue
		}
		if it.UUID == "" {
			add("error", it.Name, "O arquivo manifest.json está com defeito.", "Baixe o addon de novo e reinstale.")
			continue
		}
		if it.MinEngine != "" && compare(it.MinEngine, gameVersion) > 0 {
			add("error", it.Name, fmt.Sprintf("Exige a versão %s ou mais nova, mas o pack é da versão %s.", it.MinEngine, gameVersion),
				fmt.Sprintf("Escolha a versão %s (ou mais nova), ou use uma edição mais antiga do addon.", it.MinEngine))
		}
		for _, dep := range it.DependsOn {
			if _, ok := have[dep]; ok {
				continue
			}
			fix := "Instale o addon que falta (normalmente vem no mesmo .mcaddon) e marque-o."
			for _, other := range all {
				if other.UUID == dep {
					kind := "Behavior Pack"
					if other.Kind == KindResource {
						kind = "Resource Pack"
					}
					fix = fmt.Sprintf("Marque também \"%s\" (%s), que já está instalado.", other.Name, kind)
					break
				}
			}
			add("error", it.Name, "Depende de outro pack que não foi selecionado.", fix)
		}
		if it.BetaAPI {
			add("warning", it.Name, "Usa a API beta de scripts.", "Ao criar o mundo, ligue a opção experimental \"APIs beta\".")
		}
	}
	return out
}

func HasErrors(p []Problem) bool {
	for _, x := range p {
		if x.Severity == "error" {
			return true
		}
	}
	return false
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err = io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(stripComments(b), v)
}

var idPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// Save copies the items into the store, so the pack keeps working even if
// the source instance is deleted.
func Save(store, name, gameVersion string, items []Item) (Pack, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Pack{}, errors.New("Dê um nome ao pack.")
	}
	existing := List(store)
	for _, p := range existing {
		if strings.EqualFold(p.Name, name) {
			return Pack{}, errors.New("Já existe um pack com esse nome.")
		}
	}
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return Pack{}, err
	}
	p := Pack{ID: hex.EncodeToString(buf), Name: name, GameVersion: gameVersion, CreatedAt: time.Now().Format(time.RFC3339)}
	root := filepath.Join(store, p.ID)
	for i, it := range items {
		rel := filepath.Join(it.Kind, fmt.Sprintf("%03d", i))
		if err := copyDir(it.Path, filepath.Join(root, rel)); err != nil {
			os.RemoveAll(root)
			return Pack{}, fmt.Errorf("não foi possível copiar %s: %w", it.Name, err)
		}
		it.Path = filepath.ToSlash(rel)
		p.Items = append(p.Items, it)
	}
	if err := writeJSON(filepath.Join(root, "pack.json"), p); err != nil {
		os.RemoveAll(root)
		return Pack{}, err
	}
	return p, nil
}

func List(store string) []Pack {
	out := []Pack{}
	for _, d := range subdirs(store) {
		var p Pack
		if readJSON(filepath.Join(d, "pack.json"), &p) == nil && p.ID == filepath.Base(d) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func Delete(store, id string) error {
	if !idPattern.MatchString(id) {
		return errors.New("Pack inválido.")
	}
	return os.RemoveAll(filepath.Join(store, id))
}
