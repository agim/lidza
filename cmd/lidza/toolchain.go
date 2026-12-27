package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/agim/lidza/internal/pin"
	"github.com/agim/lidza/pkg/version"
)

// envToolchain set to "local" keeps the installed CLI for every app; a
// command that generates then refuses an app on another release. Anything
// else runs the release the app's go.mod pins.
const envToolchain = "LIDZA_TOOLCHAIN"

// envSwitched marks the process that was just switched, as
// "<pid> <version>": exec keeps the process id, so a CLI started by it
// (in another app, say) does not take the mark for its own.
const envSwitched = "LIDZA_SWITCHED"

// ownVersion are the commands the installed CLI runs itself: they create
// an app, or are about the CLI.
var ownVersion = []string{"new", "update", "doctor", "version", "--version", "-v", "help", "--help", "-h"}

// switchCLI replaces this process with the CLI of the release the
// project's go.mod pins, when that is another one: the schemas and
// templates a CLI writes are its own release's. It returns nil when this
// CLI is the one to run, an error when the pinned one cannot be had.
func switchCLI(ctx context.Context, args []string) error {
	mark := os.Getenv(envSwitched)
	os.Unsetenv(envSwitched)
	if slices.Contains(ownVersion, args[0]) {
		return nil
	}
	want := pinnedCLI(projectDir(args[1:]))
	if want == "" || mark == switchMark(want) {
		// Switched already and still another version: the check before
		// generating reports it.
		return nil
	}
	fail := func(err error) error {
		return fmt.Errorf("framework module %s does not match CLI %s, and the matching CLI could not be run: %w. Install it: go install %s/cmd/lidza@%s (%s=local keeps the installed CLI)", want, version.Module(), err, version.ModulePath, want, envToolchain)
	}
	exe, err := cachedCLI(want)
	if err != nil {
		return fail(err)
	}
	if !isExecutable(exe) {
		if err := installCLI(ctx, want, exe); err != nil {
			return fail(err)
		}
	}
	env := append(os.Environ(), envSwitched+"="+switchMark(want))
	//nolint:gosec // G204: the framework's own CLI, installed by installCLI
	return fail(fmt.Errorf("%s: %w", exe, syscall.Exec(exe, append([]string{exe}, args...), env)))
}

func switchMark(v string) string { return strconv.Itoa(os.Getpid()) + " " + v }

// pinnedCLI is the release to run for the app in dir, or "" when this CLI
// is the one: the versions match, it is built from source, go.mod names a
// checkout or a fork (whose CLI is not at the framework's path), or
// switching is off.
func pinnedCLI(dir string) string {
	cli := version.Module()
	if os.Getenv(envToolchain) == "local" || runtime.GOOS == "windows" || !pin.IsRelease(cli) {
		return ""
	}
	// A go.mod that does not parse (a merge in progress) is the command's
	// to report.
	p, err := pin.Read(dir)
	if err != nil || p.Local || p.Fork || p.Version == cli {
		return ""
	}
	return p.Version
}

// projectDir is the --dir among a command's arguments, else the current
// directory.
func projectDir(args []string) string {
	for i, a := range args {
		if a == "--" {
			break
		}
		name, value, hasValue := strings.Cut(a, "=")
		if name != "--dir" && name != "-dir" {
			continue
		}
		if hasValue {
			return value
		}
		if i+1 < len(args) {
			return args[i+1]
		}
	}
	return "."
}

// cachedCLI is where the CLI of release v is kept.
func cachedCLI(v string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "lidza", "versions", v, "lidza"), nil
}

func isExecutable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

// installCLI builds the CLI of release v into exe: in a directory of its
// own, then renamed, so no one runs half a binary. One process installs a
// version, others wait for it. Progress goes to stderr; stdout belongs to
// the command (JSON, or the MCP protocol).
func installCLI(ctx context.Context, v, exe string) error {
	dir := filepath.Dir(exe)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	unlock, err := lockFile(ctx, filepath.Join(dir, "lock"))
	if err != nil {
		return err
	}
	defer unlock()
	if isExecutable(exe) {
		return nil
	}
	tmp, err := os.MkdirTemp(dir, "install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	fmt.Fprintf(os.Stderr, "[lidza] this app pins %s: installing that CLI (once)\n", v)
	//nolint:gosec // G204: v is a module version go.mod's parser accepted
	cmd := exec.CommandContext(ctx, "go", "install", version.ModulePath+"/cmd/lidza@"+v)
	cmd.Dir = tmp
	for _, e := range os.Environ() {
		// A cross-build's target is the app's, not this machine's CLI's.
		if name, _, _ := strings.Cut(e, "="); name != "GOOS" && name != "GOARCH" {
			cmd.Env = append(cmd.Env, e)
		}
	}
	// As install.sh: the release may ask for a newer Go than this one.
	cmd.Env = append(cmd.Env, "GOBIN="+tmp, "GOTOOLCHAIN=auto")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("go install failed (offline?): %w", err)
	}
	built := filepath.Join(tmp, "lidza")
	if !isExecutable(built) {
		return errors.New("go install left no binary")
	}
	return os.Rename(built, exe)
}
