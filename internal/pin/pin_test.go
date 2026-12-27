package pin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/agim/lidza/pkg/version"
)

func TestMoved(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\n"+s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := version.Version
	version.Version = "v0.1.2"
	t.Cleanup(func() { version.Version = old })

	// Started on another release on purpose: nothing has moved.
	write("require github.com/agim/lidza v0.1.1\n")
	moved := Moved(dir)
	if v := moved(); v != "" {
		t.Errorf("at the start: %q", v)
	}
	for _, tc := range []struct{ goMod, want string }{
		{"require github.com/agim/lidza v0.1.3\n", "v0.1.3"},
		{"require github.com/agim/lidza v0.1.2\n", ""}, // now this CLI's
		{"require github.com/agim/lidza v0.1.3\nreplace github.com/agim/lidza => ../lidza\n", ""},
		{"<<<<<<< HEAD\n", ""},
	} {
		write(tc.goMod)
		if v := moved(); v != tc.want {
			t.Errorf("%q: %q", tc.goMod, v)
		}
	}
}
