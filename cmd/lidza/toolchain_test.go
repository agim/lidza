package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const testRelease = "v0.1.200"

// switchFixture is a real CLI stamped testRelease, an app, an empty CLI
// cache and a stand-in for go that "installs" a CLI printing one JSON
// line with its arguments and stdin.
type switchFixture struct {
	cli, app, installs string
}

func newSwitchFixture(t *testing.T, goMod string) switchFixture {
	t.Helper()
	if testing.Short() {
		t.Skip("builds the CLI")
	}
	root := t.TempDir()
	f := switchFixture{cli: filepath.Join(root, "bin", "lidza"), app: filepath.Join(root, "app"), installs: filepath.Join(root, "installs")}
	build := exec.Command("go", "build", "-ldflags", "-X github.com/agim/lidza/pkg/version.Version="+testRelease, "-o", f.cli, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	script(t, filepath.Join(root, "fake", "go"), `echo "noise from go"
echo "$2 GOOS=$GOOS" >> "`+f.installs+`"
[ -z "$FAIL_INSTALL" ] || exit 1
sleep 0.3
cat > "$GOBIN/lidza" <<'END'
#!/bin/sh
read -r line
printf '{"args":"%s","in":"%s","dir":"%s"}\n' "$*" "$line" "$PWD"
exit 7
END
chmod +x "$GOBIN/lidza"
`)
	t.Setenv("PATH", filepath.Join(root, "fake")+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", root)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv(envToolchain, "")
	t.Setenv(envSwitched, "")
	os.MkdirAll(f.app, 0o755)
	os.WriteFile(filepath.Join(f.app, "go.mod"), []byte("module example.com/app\n\n"+goMod), 0o644)
	return f
}

func script(t *testing.T, path, body string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (f switchFixture) run(dir string, args ...string) (stdout, stderr string, exit int) {
	cmd := exec.Command(f.cli, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("hello\n")
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var e *exec.ExitError
	if errors.As(err, &e) {
		exit = e.ExitCode()
	} else if err != nil {
		return "", err.Error(), -1
	}
	return out.String(), errOut.String(), exit
}

func (f switchFixture) installed() int {
	data, _ := os.ReadFile(f.installs)
	return strings.Count(string(data), "\n")
}

func TestSwitchRunsPinnedCLI(t *testing.T) {
	f := newSwitchFixture(t, "require github.com/agim/lidza v0.1.100\n")
	t.Setenv("GOOS", "plan9")
	// Two at once (an agent's parallel calls) install once; stdout is the
	// command's alone, as MCP and --json need.
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			out, errOut, exit := f.run(f.app, "mcp", "--x", "y")
			var got struct{ Args, In, Dir string }
			if err := json.Unmarshal([]byte(out), &got); err != nil || got.Args != "mcp --x y" || got.In != "hello" || filepath.Base(got.Dir) != "app" || exit != 7 {
				t.Errorf("exit %d, stdout %q, stderr %q", exit, out, errOut)
			}
		})
	}
	wg.Wait()
	if data, _ := os.ReadFile(f.installs); string(data) != "github.com/agim/lidza/cmd/lidza@v0.1.100 GOOS=\n" {
		t.Errorf("installs: %q", data)
	}
	// Cached now, silent, and --dir names the app from elsewhere.
	for _, args := range [][]string{{"check", "--dir", f.app}, {"check", "--dir=" + f.app}, {"check", "-dir", f.app}} {
		out, errOut, exit := f.run(t.TempDir(), args...)
		if exit != 7 || !strings.Contains(out, "check") || errOut != "" {
			t.Errorf("%v: exit %d, %q, %q", args, exit, out, errOut)
		}
	}
	if n := f.installed(); n != 1 {
		t.Errorf("%d installs", n)
	}
	left, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), "cache", "lidza", "versions", "v0.1.100", "install-*"))
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	// The CLI's own commands stay; version's stdout stays one line.
	if out, errOut, exit := f.run(f.app, "version"); exit != 0 || out != "lidza "+testRelease+"\n" || !strings.Contains(errOut, "v0.1.100") {
		t.Errorf("version: %d %q %q", exit, out, errOut)
	}
}

func TestSwitchStays(t *testing.T) {
	const other = "require github.com/agim/lidza v0.1.100\n"
	for _, tc := range []struct{ name, goMod, toolchain string }{
		{"matching pin", "require github.com/agim/lidza " + testRelease + "\n", ""},
		{"no framework", "", ""},
		{"local checkout", other + "replace github.com/agim/lidza => ../lidza\n", ""},
		{"fork", other + "replace github.com/agim/lidza => example.com/fork v0.1.100\n", ""},
		{"replaced with the CLI's release", other + "replace github.com/agim/lidza => github.com/agim/lidza " + testRelease + "\n", ""},
		{"switching off", other, "local"},
		{"go.mod in conflict", "<<<<<<< HEAD\n" + other, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSwitchFixture(t, tc.goMod)
			t.Setenv(envToolchain, tc.toolchain)
			if out, errOut, exit := f.run(f.app, "context", "--help"); exit != 0 || !strings.Contains(errOut, "Usage of lidza context") {
				t.Errorf("exit %d, %q, %q", exit, out, errOut)
			}
			if f.installed() != 0 {
				t.Error("installed a CLI")
			}
		})
	}
}

func TestSwitchInstallFails(t *testing.T) {
	f := newSwitchFixture(t, "require github.com/agim/lidza v0.1.100\n")
	t.Setenv("FAIL_INSTALL", "1")
	out, errOut, exit := f.run(f.app, "gen")
	if exit != 1 || out != "" {
		t.Fatalf("exit %d, %q", exit, out)
	}
	for _, want := range []string{"v0.1.100 does not match CLI " + testRelease, "go install failed", "cmd/lidza@v0.1.100", envToolchain + "=local"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("missing %q in %q", want, errOut)
		}
	}
}

// A cached binary that is not the release it is kept as runs once and
// fails the generation check; it does not switch for ever.
func TestSwitchDoesNotLoop(t *testing.T) {
	f := newSwitchFixture(t, "require github.com/agim/lidza v0.1.100\n")
	exe, err := cachedCLI("v0.1.100")
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(exe), 0o755)
	if err := os.Link(f.cli, exe); err != nil {
		t.Fatal(err)
	}
	if _, errOut, exit := f.run(f.app, "gen"); exit != 1 || !strings.Contains(errOut, "generation stopped") {
		t.Fatalf("exit %d, %q", exit, errOut)
	}
}

// A release from before switching passes the mark on to what it starts:
// a CLI below it must still switch.
func TestSwitchMarkIsNotInherited(t *testing.T) {
	f := newSwitchFixture(t, "require github.com/agim/lidza v0.1.100\n")
	exe, err := cachedCLI("v0.1.100")
	if err != nil {
		t.Fatal(err)
	}
	script(t, exe, `if [ -n "$NESTED" ]; then echo nested "$@"; exit 0; fi
NESTED=1 "`+f.cli+`" check
exit $?
`)
	if out, errOut, exit := f.run(f.app, "verify"); exit != 0 || out != "nested check\n" {
		t.Fatalf("exit %d, %q, %q", exit, out, errOut)
	}
}
