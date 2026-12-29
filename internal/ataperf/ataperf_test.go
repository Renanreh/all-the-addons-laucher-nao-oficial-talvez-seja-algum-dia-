package ataperf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyRestore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "options.txt")
	original := "gfx_viewdistance:320\r\ngfx_fancyskies:1\r\nmp_username:ana\r\n"
	if err := os.WriteFile(p, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := Apply(p); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(p)
	if string(got) != "gfx_viewdistance:128\r\ngfx_fancyskies:0\r\nmp_username:ana\r\n" {
		t.Fatalf("applied: %q", got)
	}
	if err := Restore(p); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(p)
	if string(got) != original {
		t.Fatalf("restored: %q", got)
	}
	if err := Restore(p); err != nil {
		t.Fatal(err)
	}
	if err := Apply(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Fatal(err)
	}
}
