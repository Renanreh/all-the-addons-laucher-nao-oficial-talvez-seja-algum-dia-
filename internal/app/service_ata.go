package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/ataperf"
	"github.com/liteldev/LeviLauncher/internal/ataupdate"
	"github.com/liteldev/LeviLauncher/internal/curseforge"
	"github.com/liteldev/LeviLauncher/internal/mcservice"
)

// AtaService is the Glauss Studios features: performance mode and automatic
// updates of CurseForge addons.
type AtaService struct {
	mc      *Minecraft
	content *ContentService
}

func NewAtaService(mc *Minecraft, content *ContentService) *AtaService {
	s := &AtaService{mc: mc, content: content}
	go s.autoUpdate()
	return s
}

// AtaStatus is what the home page shows.
type AtaStatus struct {
	Performance bool     `json:"performance"`
	AutoUpdate  bool     `json:"autoUpdate"`
	HasKey      bool     `json:"hasKey"`
	Tracked     int      `json:"tracked"`
	LastCheck   string   `json:"lastCheck"`
	Log         []string `json:"log"`
}

var ataStateMu, ataCheckMu sync.Mutex

func ataStatePath() string { return filepath.Join(apppath.LocalDir(), "ata-updates.json") }
func ataPerfFlag() string  { return filepath.Join(apppath.LocalDir(), "ata-performance.on") }

func ataPerfEnabled() bool {
	_, err := os.Stat(ataPerfFlag())
	return err == nil
}

// ataOptionsFiles are the options.txt of every player of an instance.
func ataOptionsFiles(name string) []string {
	players := []string{""}
	roots := mcservice.GetContentRoots(name)
	if entries, err := os.ReadDir(roots.UsersRoot); roots.UsersRoot != "" && err == nil {
		for _, e := range entries {
			if e.IsDir() {
				players = append(players, e.Name())
			}
		}
	}
	var out []string
	for _, player := range players {
		if path, code := mcservice.PlayerOptionsPath(name, player); code == "" && path != "" {
			out = append(out, path)
		}
	}
	return out
}

// ataBeforeLaunch never blocks a launch: problems are only logged.
func ataBeforeLaunch(name string) {
	if !ataPerfEnabled() {
		return
	}
	for _, path := range ataOptionsFiles(name) {
		if err := ataperf.Apply(path); err != nil {
			log.Printf("ata: performance settings: %v", err)
		}
	}
	go func() {
		for i := 0; i < 60; i++ {
			time.Sleep(3 * time.Second)
			if ataRaisePriority() {
				return
			}
		}
	}()
}

func (s *AtaService) SetPerformance(enabled bool) string {
	if enabled {
		if err := os.MkdirAll(filepath.Dir(ataPerfFlag()), 0o755); err != nil {
			return err.Error()
		}
		if err := os.WriteFile(ataPerfFlag(), []byte("1"), 0o600); err != nil {
			return err.Error()
		}
		return ""
	}
	if err := os.Remove(ataPerfFlag()); err != nil && !os.IsNotExist(err) {
		return err.Error()
	}
	for _, m := range mcservice.ListVersionMetas() {
		for _, path := range ataOptionsFiles(m.Name) {
			if err := ataperf.Restore(path); err != nil {
				return err.Error()
			}
		}
	}
	return ""
}

func (s *AtaService) HasCurseForgeKey() bool { return strings.TrimSpace(curseforge.APIKey()) != "" }

func (s *AtaService) Status() AtaStatus {
	ataStateMu.Lock()
	state, err := ataupdate.Load(ataStatePath())
	ataStateMu.Unlock()
	if err != nil {
		log.Printf("ata: update state: %v", err)
	}
	out := AtaStatus{
		Performance: ataPerfEnabled(), AutoUpdate: !state.Disabled, HasKey: s.HasCurseForgeKey(),
		Tracked: len(state.Items), Log: state.Log,
	}
	if !state.LastCheck.IsZero() {
		out.LastCheck = state.LastCheck.Local().Format("02/01/2006 15:04")
	}
	return out
}

func ataChange(change func(*ataupdate.State)) string {
	ataStateMu.Lock()
	defer ataStateMu.Unlock()
	state, err := ataupdate.Load(ataStatePath())
	if err != nil {
		return err.Error()
	}
	change(&state)
	if err := ataupdate.Save(ataStatePath(), state); err != nil {
		return err.Error()
	}
	return ""
}

func (s *AtaService) SetAutoUpdate(enabled bool) string {
	return ataChange(func(st *ataupdate.State) { st.Disabled = !enabled })
}

// Track is called after an addon from CurseForge was installed.
func (s *AtaService) Track(instance string, modID int64, fileID int64, releaseType int64, route string, player string, fileName string, gameVersions []string) string {
	if instance == "" || modID <= 0 || fileID <= 0 {
		return "ERR_INVALID_PARAM"
	}
	return ataChange(func(st *ataupdate.State) {
		st.Track(ataupdate.Item{
			Instance: instance, ModID: modID, FileID: fileID, ReleaseType: releaseType,
			Route: route, Player: player, FileName: fileName, GameVersions: gameVersions,
		})
	})
}

// CheckNow updates the tracked addons and returns what happened.
func (s *AtaService) CheckNow() []string {
	ataCheckMu.Lock()
	defer ataCheckMu.Unlock()
	if !s.HasCurseForgeKey() {
		return []string{"Falta a chave do CurseForge da Glauss Studios."}
	}
	if len(mcservice.ListMinecraftProcesses()) > 0 {
		return []string{"Feche o Minecraft antes de atualizar os addons."}
	}
	ataStateMu.Lock()
	state, err := ataupdate.Load(ataStatePath())
	ataStateMu.Unlock()
	if err != nil {
		return []string{err.Error()}
	}
	updated, lines, reached := ataupdate.Run(state.Items, ataupdate.Deps{
		Files: s.files,
		GameVersion: func(instance string) (string, bool) {
			for _, m := range mcservice.ListVersionMetas() {
				if strings.EqualFold(m.Name, instance) {
					return m.GameVersion, true
				}
			}
			return "", false
		},
		Install: s.install,
	})
	if reached && len(lines) == 0 {
		lines = []string{"Tudo atualizado."}
	}
	if code := ataChange(func(st *ataupdate.State) {
		for _, item := range updated {
			st.Track(item)
		}
		st.Log = lines
		if reached {
			st.LastCheck = time.Now()
		}
	}); code != "" {
		lines = append(lines, code)
	}
	return lines
}

func (s *AtaService) files(modID int64) ([]ataupdate.File, error) {
	res, err := s.mc.GetCurseForgeModFiles(modID)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, errors.New("empty answer")
	}
	out := make([]ataupdate.File, 0, len(res.Data))
	for _, f := range res.Data {
		out = append(out, ataupdate.File{
			ID: int64(f.ID), ReleaseType: int64(f.ReleaseType), FileName: f.FileName, URL: f.DownloadURL,
			Date: f.FileDate, Available: f.IsAvailable, GameVersions: f.GameVersions,
		})
	}
	return out, nil
}

func (s *AtaService) install(item ataupdate.Item, file ataupdate.File) error {
	if item.Route == "package" {
		if code := s.mc.InstallCurseForgeFile(item.Instance, item.ModID, file.ID, file.ReleaseType); code != "" {
			return errors.New(code)
		}
		return nil
	}
	path, err := ataDownload(file)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	var code string
	switch ext := strings.ToLower(filepath.Ext(file.FileName)); {
	case ext == ".mcaddon" && item.Player != "":
		code = s.content.ImportMcaddonPathWithPlayer(item.Instance, item.Player, path, true)
	case ext == ".mcaddon":
		code = s.content.ImportMcaddonPath(item.Instance, path, true)
	case ext == ".mcpack":
		code = s.content.ImportMcpackPath(item.Instance, path, true)
	default:
		code = "ERR_INVALID_PACKAGE"
	}
	if code != "" {
		return errors.New(code)
	}
	return nil
}

func ataDownload(file ataupdate.File) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, file.URL, nil)
	if err != nil {
		return "", err
	}
	if req.URL.Scheme != "https" || !strings.HasSuffix(req.URL.Hostname(), ".forgecdn.net") {
		return "", errors.New("unexpected download address")
	}
	req.Header.Set("x-api-key", curseforge.APIKey())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s", res.Status)
	}
	out, err := os.CreateTemp("", "ata-*"+strings.ToLower(filepath.Ext(file.FileName)))
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, res.Body)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

// autoUpdate looks every few hours whether five days have passed.
func (s *AtaService) autoUpdate() {
	for {
		time.Sleep(time.Minute)
		ataStateMu.Lock()
		state, err := ataupdate.Load(ataStatePath())
		ataStateMu.Unlock()
		if err == nil && state.Due(time.Now()) && s.HasCurseForgeKey() {
			s.CheckNow()
		}
		time.Sleep(3 * time.Hour)
	}
}
