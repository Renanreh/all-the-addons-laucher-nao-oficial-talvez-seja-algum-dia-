package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/atdpack"
	"github.com/liteldev/LeviLauncher/internal/mcservice"
)

// AtdService exposes All the Addons packs and the main menu option.
type AtdService struct{}

func NewAtdService() *AtdService { return &AtdService{} }

// AtdResult carries an error message ("" on success) and notes for the player.
type AtdResult struct {
	Error string   `json:"error"`
	Notes []string `json:"notes"`
}

var atdMu sync.Mutex

func atdStore() string { return filepath.Join(apppath.LocalDir(), "AddonPacks") }

func atdMenuFlag() string { return filepath.Join(apppath.LocalDir(), "atd-menu.on") }

func atdInstances() []atdpack.Instance {
	root, err := apppath.InstancesDir()
	if err != nil {
		return nil
	}
	var out []atdpack.Instance
	for _, m := range mcservice.ListVersionMetas() {
		roots := mcservice.GetContentRoots(m.Name)
		out = append(out, atdpack.Instance{
			Name:          m.Name,
			GameVersion:   m.GameVersion,
			Isolated:      roots.IsIsolation,
			Dir:           filepath.Join(root, m.Name),
			ResourceDir:   roots.ResourcePacks,
			BehaviorDir:   roots.BehaviorPacks,
			UsersRoot:     roots.UsersRoot,
			ComMojangRoot: roots.ComMojangRoot,
		})
	}
	return out
}

func atdInstance(name string) (atdpack.Instance, bool) {
	for _, in := range atdInstances() {
		if strings.EqualFold(in.Name, strings.TrimSpace(name)) {
			return in, true
		}
	}
	return atdpack.Instance{}, false
}

func atdMenuEnabled() bool {
	_, err := os.Stat(atdMenuFlag())
	return err == nil
}

// atdBeforeLaunch never blocks a launch: problems are only logged.
func atdBeforeLaunch(name string) {
	atdMu.Lock()
	defer atdMu.Unlock()
	in, ok := atdInstance(name)
	if !ok {
		return
	}
	if err := atdpack.SyncMenu(in, atdMenuEnabled()); err != nil {
		log.Printf("atd: menu pack: %v", err)
	}
	if err := atdpack.Sync(atdStore(), in); err != nil {
		log.Printf("atd: pack activation: %v", err)
	}
}

func (s *AtdService) ListItems() []atdpack.Item { return atdpack.Scan(atdInstances()) }

func (s *AtdService) CheckPack(ids []string, gameVersion string) []atdpack.Problem {
	all := atdpack.Scan(atdInstances())
	return atdpack.Check(atdpack.Select(all, ids), all, gameVersion)
}

func (s *AtdService) SavePack(name string, gameVersion string, ids []string) AtdResult {
	atdMu.Lock()
	defer atdMu.Unlock()
	all := atdpack.Scan(atdInstances())
	selected := atdpack.Select(all, ids)
	if atdpack.HasErrors(atdpack.Check(selected, all, gameVersion)) {
		return AtdResult{Error: "Corrija os erros antes de salvar."}
	}
	if _, err := atdpack.Save(atdStore(), name, gameVersion, selected); err != nil {
		return AtdResult{Error: err.Error()}
	}
	return AtdResult{}
}

func (s *AtdService) ListPacks() []atdpack.Pack { return atdpack.List(atdStore()) }

func (s *AtdService) DeletePack(id string) AtdResult {
	atdMu.Lock()
	defer atdMu.Unlock()
	if err := atdpack.Delete(atdStore(), id); err != nil {
		return AtdResult{Error: err.Error()}
	}
	return AtdResult{}
}

func (s *AtdService) ApplyPack(instance string, id string) AtdResult {
	atdMu.Lock()
	defer atdMu.Unlock()
	in, ok := atdInstance(instance)
	if !ok {
		return AtdResult{Error: "Instância não encontrada."}
	}
	notes, err := atdpack.Apply(atdStore(), id, in)
	if err != nil {
		return AtdResult{Error: err.Error()}
	}
	return AtdResult{Notes: notes}
}

func (s *AtdService) GetMenuEnabled() bool { return atdMenuEnabled() }

func (s *AtdService) SetMenuEnabled(enabled bool) AtdResult {
	atdMu.Lock()
	defer atdMu.Unlock()
	var err error
	if enabled {
		if err = os.MkdirAll(filepath.Dir(atdMenuFlag()), 0o755); err == nil {
			err = os.WriteFile(atdMenuFlag(), []byte("1"), 0o644)
		}
	} else if err = os.Remove(atdMenuFlag()); os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		return AtdResult{Error: err.Error()}
	}
	for _, in := range atdInstances() {
		if err := atdpack.SyncMenu(in, enabled); err != nil {
			return AtdResult{Error: in.Name + ": " + err.Error()}
		}
	}
	return AtdResult{}
}
