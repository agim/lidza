// Package pin reads the framework version an app's go.mod pins, the one
// the CLI that works on the app must have.
package pin

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"github.com/agim/lidza/pkg/version"
)

// Pin is the framework an app builds with. The zero Pin is a directory
// that does not require the framework.
type Pin struct {
	// Version is the required version, after a replace with another one.
	Version string
	// Local: go.mod points at a checkout on disk, whose version is unknown.
	Local bool
	// Fork: a replace names another module path, so Version is not one of
	// the framework's own releases.
	Fork bool
}

// Read returns the pin in dir/go.mod; a missing go.mod is the zero Pin.
func Read(dir string) (Pin, error) {
	path := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Pin{}, nil
	}
	if err != nil {
		return Pin{}, err
	}
	mod, err := modfile.Parse(path, data, nil)
	if err != nil {
		return Pin{}, err
	}
	var p Pin
	for _, req := range mod.Require {
		if req.Mod.Path == version.ModulePath {
			p.Version = req.Mod.Version
			break
		}
	}
	if p.Version == "" {
		return Pin{}, nil
	}
	for _, rep := range mod.Replace {
		if rep.Old.Path == version.ModulePath && (rep.Old.Version == "" || rep.Old.Version == p.Version) {
			if rep.New.Version == "" {
				return Pin{Version: p.Version, Local: true}, nil
			}
			p.Version = rep.New.Version
			p.Fork = rep.New.Path != version.ModulePath
			break
		}
	}
	return p, nil
}

// IsRelease reports whether v is a tagged release. A CLI built from
// source carries "dev" or a pseudo-version and works on any app.
func IsRelease(v string) bool {
	return semver.IsValid(v) && !module.IsPseudoVersion(v)
}

// Moved returns a function for a long-running command (lidza dev, lidza
// mcp) that reports the version dir's go.mod has moved to since the call,
// or "" while this process still fits the app.
func Moved(dir string) func() string {
	cli := version.Module()
	start, err := Read(dir)
	if err != nil || start.Local || !IsRelease(cli) {
		return func() string { return "" }
	}
	return func() string {
		now, err := Read(dir)
		if err != nil || now.Local || now.Version == "" || now.Version == start.Version || now.Version == cli {
			return ""
		}
		return now.Version
	}
}
