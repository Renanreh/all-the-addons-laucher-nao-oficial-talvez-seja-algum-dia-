// Package ataperf applies the "performance mode" graphics settings to a
// Minecraft options.txt and puts the previous ones back.
package ataperf

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// backupSuffix marks the copy of the player's own settings.
const backupSuffix = ".ata-perf"

// maxViewDistance is in blocks (128 = 8 chunks).
const maxViewDistance = 128

var low = map[string]string{
	"gfx_fancygraphics": "0", "gfx_smoothlighting": "0", "gfx_fancyskies": "0",
	"gfx_transparentleaves": "0", "gfx_bubbleparticles": "0", "render_clouds": "0",
	"gfx_msaa": "1", "graphics_mode": "0",
}

func split(line string) (string, string, string) {
	end := ""
	if strings.HasSuffix(line, "\r") {
		line, end = strings.TrimSuffix(line, "\r"), "\r"
	}
	k, v, ok := strings.Cut(line, ":")
	if !ok {
		return "", "", end
	}
	return k, v, end
}

// rewrite replaces the values the function returns; no line is added.
func rewrite(data []byte, value func(key, old string) (string, bool)) []byte {
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		k, v, end := split(line)
		if k == "" {
			continue
		}
		if n, ok := value(k, v); ok {
			lines[i] = k + ":" + n + end
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

// Apply lowers the heavy settings of the file, keeping a copy of the originals.
func Apply(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(path + backupSuffix); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(path+backupSuffix, data, 0o600); err != nil {
			return err
		}
	}
	out := rewrite(data, func(key, old string) (string, bool) {
		if key == "gfx_viewdistance" {
			n, err := strconv.Atoi(old)
			return strconv.Itoa(maxViewDistance), err == nil && n > maxViewDistance
		}
		v, ok := low[key]
		return v, ok
	})
	if string(out) == string(data) {
		return nil
	}
	return os.WriteFile(path, out, 0o600)
}

// Restore puts back only the settings Apply touches.
func Restore(path string) error {
	saved, err := os.ReadFile(path + backupSuffix)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	before := map[string]string{}
	rewrite(saved, func(key, old string) (string, bool) {
		if _, ok := low[key]; ok || key == "gfx_viewdistance" {
			before[key] = old
		}
		return "", false
	})
	out := rewrite(data, func(key, _ string) (string, bool) { v, ok := before[key]; return v, ok })
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return err
	}
	return os.Remove(path + backupSuffix)
}
