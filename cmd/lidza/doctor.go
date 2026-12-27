package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/agim/lidza/packs/db"
	"github.com/agim/lidza/pkg/diag"
	"github.com/agim/lidza/pkg/env"
	"github.com/agim/lidza/pkg/pack"
	"github.com/agim/lidza/pkg/version"
)

// runDoctor reports the toolchain, the services and, inside a project,
// the app's own prerequisites: node_modules, built packs, the browser for
// end-to-end tests. Every missing item comes with the command that fixes
// it. Exit 1 when a required item is missing.
func runDoctor(ctx context.Context, args []string) error {
	fs := flags("doctor")
	dir := fs.String("dir", ".", "project directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	missing := 0
	ok := func(s string) { fmt.Printf("  [ok]   %s\n", s) }
	todo := func(s, fix string) {
		missing++
		fmt.Printf("  [todo] %s\n         %s\n", s, fix)
	}
	note := func(s string) { fmt.Printf("  [--]   %s\n", s) }

	fmt.Println("Toolchain:")
	tool := func(name, versionArg, fix string, required bool) {
		p, err := exec.LookPath(name)
		if err != nil {
			if required {
				todo(name+": not installed", fix)
			} else {
				note(name + ": not installed (" + fix + ")")
			}
			return
		}
		out, _ := exec.CommandContext(ctx, name, versionArg).CombinedOutput()
		v := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
		for _, line := range strings.Split(string(out), "\n") {
			// govulncheck prints the Go version first, its own after.
			if _, after, found := strings.Cut(line, name+"@"); found {
				v = strings.TrimSpace(after)
			}
		}
		if len(v) > 60 {
			v = v[:60]
		}
		ok(fmt.Sprintf("%s %s (%s)", name, v, p))
	}
	tool("go", "version", "sh install.sh", true)
	tool("cargo", "--version", "sh install.sh", true)
	if out, err := exec.CommandContext(ctx, "rustup", "target", "list", "--installed").Output(); err == nil {
		for _, t := range []string{"wasm32-wasip1", "wasm32-unknown-unknown"} {
			if strings.Contains(string(out), t) {
				ok("rust target " + t)
			} else {
				todo("rust target "+t, "rustup target add "+t)
			}
		}
	}
	tool("node", "--version", "sh install.sh (installs Node 22 into ~/.local/opt)", true)
	if out, err := exec.CommandContext(ctx, "node", "--version").Output(); err == nil {
		if major := nodeMajor(string(out)); major != 0 && major != nodeTested {
			note(fmt.Sprintf("node %d: the templates are tested on Node %d; if npm install or the build misbehaves, use %d (brew install node@%d, or nvm install %d)", major, nodeTested, nodeTested, nodeTested, nodeTested))
		}
	}
	tool("staticcheck", "-version", "go install honnef.co/go/tools/cmd/staticcheck@latest", false)
	if _, err := exec.LookPath("staticcheck"); err == nil && staticcheckTooOld(ctx) {
		todo("staticcheck cannot read this Go version's packages (lidza check fails it)", diag.StaticcheckTooOldFix)
	}
	tool("govulncheck", "-version", "go install golang.org/x/vuln/cmd/govulncheck@latest; lidza check skips the Go vulnerability scan without it", false)
	tool("sqlc", "version", "go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest", false)
	tool("wasm-tools", "--version", "cargo install wasm-tools --locked", false)
	tool("cargo-deny", "--version", "cargo install cargo-deny --locked; lidza check skips the Rust advisory scan without it", false)
	tool("k6", "version", "see docs/environment.md (needed by lidza benchmark)", false)

	fmt.Println("Services (Postgres for db, auth, jobs, mail, analytics; Valkey for cache, realtime):")
	for _, s := range []struct{ name, addr, fix string }{
		{"postgres", "127.0.0.1:5432", "sh install.sh --services, or " + serviceHint("postgres")},
		{"valkey", "127.0.0.1:6379", "sh install.sh --services, or " + serviceHint("valkey")},
	} {
		conn, err := net.DialTimeout("tcp", s.addr, time.Second)
		if err != nil {
			note(s.name + " not reachable on " + s.addr + " (" + s.fix + ")")
			continue
		}
		conn.Close()
		ok(s.name + " on " + s.addr)
	}

	abs, cfg, err := loadProject(*dir)
	if err == nil && cfg != nil {
		fmt.Printf("Project %s:\n", cfg.Name)
		if mod, err := moduleVersion(ctx, abs); err == nil {
			switch {
			case strings.Contains(mod, "=>"):
				note("framework module: " + mod)
			case mod == version.String():
				ok("framework module " + mod + " matches the CLI")
			case pinnedCLI(abs) == mod:
				how := "installed on first use"
				if exe, err := cachedCLI(mod); err == nil && isExecutable(exe) {
					how = exe
				}
				ok("framework module " + mod + "; this CLI is " + version.String() + " and runs the app's commands with " + mod + " (" + how + ")")
			default:
				fix := "lidza update (both to the newest release) or lidza update --cli-only --to " + mod
				if d := frameworkDrift(abs); d != nil {
					fix = d.String()
				}
				todo("framework module "+mod+", CLI "+version.String(), fix)
			}
		}
		if slices.Contains(cfg.Packs, pack.OfficialPrefix+"db") {
			doctorDatabase(ctx, abs, ok, todo)
		}
		if cfg.Frontend.Dist != "" {
			if _, err := os.Stat(filepath.Join(abs, "node_modules")); err == nil {
				ok("node_modules")
			} else {
				todo("node_modules missing", "npm install")
			}
		}
		for _, name := range cfg.Packs {
			if pack.IsOfficialGo(name) {
				continue
			}
			m, err := pack.Load(abs, name)
			switch {
			case err != nil:
				todo("pack "+name+": "+err.Error(), "lidza pack list")
			case pack.NeedsBuild(abs, m):
				todo("pack "+name+" not built", "lidza pack build "+name)
			default:
				ok("pack " + name + " built")
			}
		}
		doctorTLS(ctx, abs, cfg.Name, ok, todo, note)
		if _, err := os.Stat(filepath.Join(abs, "playwright.config.ts")); err == nil {
			exe, err := browserPath(ctx, abs)
			switch {
			case err != nil:
				todo("playwright: "+err.Error(), "npm install")
			case !fileExists(exe):
				todo("browser for e2e tests missing ("+exe+")", "npx playwright install --with-deps chromium")
			default:
				ok("browser for e2e tests: " + exe)
			}
		}
	}
	if missing > 0 {
		return fmt.Errorf("%d item(s) to fix", missing)
	}
	fmt.Println("everything in place")
	return nil
}

// nodeTested is the Node major version the templates are built and
// tested with: install.sh's NODE_VERSION (a test keeps them equal).
const nodeTested = 22

// nodeMajor reads "v22.23.2" as 22; 0 when it cannot.
func nodeMajor(v string) int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	major, _, _ := strings.Cut(v, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return n
}

// doctorDatabase connects with the app's own DATABASE_URL (.env): the
// port answering is not enough when the address names a socket directory
// this machine's Postgres does not use.
func doctorDatabase(ctx context.Context, dir string, ok func(string), todo func(string, string)) {
	values, err := env.Values(dir)
	if err != nil || values["DATABASE_URL"] == "" {
		todo("DATABASE_URL not set in .env", "lidza install")
		return
	}
	raw := values["DATABASE_URL"]
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	pool, err := db.Open(cctx, db.Config{URL: raw, MaxConns: 1, ConnectTimeout: 2 * time.Second})
	if err == nil {
		err = pool.Ping(cctx)
		pool.Close()
	}
	switch {
	case err == nil:
		ok("database reachable (DATABASE_URL in .env)")
	case func() bool { _, fixable := db.RepairSocket(raw); return fixable }():
		fixed, _ := db.RepairSocket(raw)
		todo("DATABASE_URL names a socket directory without Postgres; this machine's is at "+fixed, "lidza install (repairs .env and .env.test)")
	case strings.Contains(err.Error(), "does not exist"):
		todo("database in DATABASE_URL does not exist yet", "lidza install (creates and migrates it)")
	default:
		todo("database not reachable with DATABASE_URL: "+firstLine(err.Error()), "is Postgres running? "+serviceHint("postgres"))
	}
}

func firstLine(s string) string { return strings.SplitN(s, "\n", 2)[0] }

// doctorTLS checks what serving LIDZA_TLS_DOMAINS from .env needs: a DNS
// record per domain, ports 80 and 443 free, and the right to bind them.
func doctorTLS(ctx context.Context, dir, app string, ok func(string), todo func(string, string), note func(string)) {
	var cfg struct {
		Domains  string `env:"LIDZA_TLS_DOMAINS"`
		Addr     string `env:"LIDZA_TLS_ADDR" default:":443"`
		HTTPAddr string `env:"LIDZA_TLS_HTTP_ADDR" default:":80"`
	}
	if err := env.Load(dir, &cfg); err != nil || strings.TrimSpace(cfg.Domains) == "" {
		return
	}
	fmt.Println("TLS (LIDZA_TLS_DOMAINS):")
	var local []string
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && !ipn.IP.IsLinkLocalUnicast() {
				local = append(local, ipn.IP.String())
			}
		}
	}
	for _, d := range strings.Split(cfg.Domains, ",") {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		ips, err := net.DefaultResolver.LookupHost(rctx, d)
		cancel()
		if err != nil || len(ips) == 0 {
			todo("no DNS record for "+d, "create an A (and AAAA) record for "+d+" pointing at this server's public address; this machine has "+strings.Join(local, ", "))
			continue
		}
		ok(d + " resolves to " + strings.Join(ips, ", ") + " (this machine: " + strings.Join(local, ", ") + ")")
	}
	for _, p := range []struct{ name, addr string }{{"HTTPS", cfg.Addr}, {"HTTP", cfg.HTTPAddr}} {
		ln, err := net.Listen("tcp", p.addr)
		switch {
		case err == nil:
			ln.Close()
			ok(p.name + " port " + p.addr + " free")
		case strings.Contains(err.Error(), "permission denied"):
			note(p.name + " port " + p.addr + ": this user may not bind it; the binary needs root or CAP_NET_BIND_SERVICE (deploy/" + app + ".service grants it; by hand: sudo setcap 'cap_net_bind_service=+ep' bin/" + app + ")")
		default:
			note(p.name + " port " + p.addr + " in use (the app itself, or another server that must go)")
		}
	}
	note("open ports 80 and 443 in the firewall; certificates are stored in Postgres (db pack) or LIDZA_TLS_CACHE_DIR")
}

// browserPath asks the app's Playwright where its Chromium build lives.
// The answer is a path that may not exist yet; the caller checks.
func browserPath(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "node", "-e", "const {chromium} = require('playwright'); process.stdout.write(chromium.executablePath())")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("playwright is not installed in node_modules")
	}
	return strings.TrimSpace(string(out)), nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// serviceHint is the one-line install of a service for this machine's
// package manager; the installer's --services does the same with the
// service started and the database role created.
func serviceHint(service string) string {
	pm := ""
	switch {
	case runtime.GOOS == "darwin":
		pm = "brew"
	case lookPath("apt-get"):
		pm = "apt"
	case lookPath("dnf"):
		pm = "dnf"
	case lookPath("pacman"):
		pm = "pacman"
	}
	hints := map[string]string{
		"apt:postgres":    "sudo apt-get install -y postgresql && sudo -u postgres createuser -s $USER",
		"dnf:postgres":    "sudo dnf install -y postgresql-server && sudo postgresql-setup --initdb && sudo systemctl enable --now postgresql && sudo -u postgres createuser -s $USER",
		"pacman:postgres": "sudo pacman -S postgresql && sudo -u postgres initdb -D /var/lib/postgres/data && sudo systemctl enable --now postgresql && sudo -u postgres createuser -s $USER",
		"brew:postgres":   "brew install postgresql@17 && brew services start postgresql@17",
		"apt:valkey":      "sudo apt-get install -y valkey-server (or redis-server)",
		"dnf:valkey":      "sudo dnf install -y valkey && sudo systemctl enable --now valkey",
		"pacman:valkey":   "sudo pacman -S valkey && sudo systemctl enable --now valkey",
		"brew:valkey":     "brew install valkey && brew services start valkey",
	}
	if h, ok := hints[pm+":"+service]; ok {
		return h
	}
	if service == "postgres" {
		return "install Postgres 15+ and create a superuser role named after your user"
	}
	return "install Valkey or Redis on 6379 (docker run -d -p 6379:6379 valkey/valkey:8)"
}

func lookPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// staticcheckTooOld runs staticcheck on a one-file module that imports
// the standard library: a staticcheck built with an older
// golang.org/x/tools than the installed Go cannot read its export data.
func staticcheckTooOld(ctx context.Context) bool {
	dir, err := os.MkdirTemp("", "lidza-doctor-staticcheck")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module probe\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "p.go"), []byte("package probe\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n"), 0o644)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "staticcheck", "./...")
	cmd.Dir = dir
	out, _ := cmd.CombinedOutput()
	return diag.StaticcheckTooOld(string(out))
}
