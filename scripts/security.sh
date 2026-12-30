#!/bin/sh
# Known vulnerabilities in what Līdza ships: scripts/security.sh
#
# Go: govulncheck, the standard library included (fixed by a newer `go`
# line in go.mod), for the code Līdza calls, and the modules GitHub has an
# open alert for. Rust: cargo deny (RustSec
# advisories, yanked crates, licenses, bans, sources). npm: the reference
# app's lock file, printed as a warning only, since no release ships it.
#
# Exit 0: clean. 1: something to upgrade. 2: a scan could not run
# (offline, no gh login), so not all is known. scripts/release.sh stops on 1.
set -u
cd "$(dirname "$0")/.."
GOVULNCHECK_VERSION=${GOVULNCHECK_VERSION:-v1.9.0}
CARGO_DENY_VERSION=$(sed -n 's/^CARGO_DENY_VERSION=//p' install.sh)
# The Rust crates cargo-deny checks (the ones Dependabot watches).
RUST_CRATES="core pkg/pack/official/media/rust pkg/pack/official/geo/rust examples/notes/packs/stats/rust"
found=0
unknown=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Go $(go env GOVERSION): govulncheck"
if ! out=$(go run golang.org/x/vuln/cmd/govulncheck@"$GOVULNCHECK_VERSION" ./... 2>&1); then
	case "$out" in
	*"affected by"*) echo "$out" | grep -E '^Vulnerability|^ {4}(Found|Fixed) in|^Your code'; found=1 ;;
	*) echo "could not run: $(echo "$out" | tail -3)"; unknown=1 ;;
	esac
fi

# GitHub's advisories reach Dependabot days before Go's database at times.
# An alert stays open until its fix is pushed, so the version go.mod has
# now decides. Needs gh and access to the repository's alerts.
echo "Go: GitHub's open alerts"
if alerts=$(gh api --paginate "repos/{owner}/{repo}/dependabot/alerts?state=open&ecosystem=go&per_page=100" \
	--jq '.[] | [.dependency.package.name, .dependency.manifest_path, (.security_vulnerability.first_patched_version.identifier // "none"), .security_advisory.ghsa_id] | @tsv' 2>/dev/null); then
	while read -r mod manifest fixed id; do
		[ -n "$mod" ] || continue
		have=$(cd "$(dirname "$manifest")" && go list -m -f '{{.Version}}' "$mod" 2>/dev/null) || continue
		have=${have#v}
		if [ "$fixed" = none ]; then
			echo "$id: $mod $have ($manifest) has no fix yet"
		elif [ "$(printf '%s\n%s\n' "$fixed" "$have" | sort -V | head -1)" != "$fixed" ]; then
			echo "$id: $mod $have ($manifest), fixed in $fixed"
			found=1
		fi
	done <<ALERTS
$alerts
ALERTS
else
	echo "could not run: gh cannot read the repository's alerts"
	unknown=1
fi

echo "Rust: cargo deny"
deny=$(command -v cargo-deny || true)
if [ -z "$deny" ] && [ "$(uname -sm)" = "Linux x86_64" ]; then
	# Not installed: the pinned release, for this run only.
	name=cargo-deny-$CARGO_DENY_VERSION-x86_64-unknown-linux-musl
	curl -fsSL "https://github.com/EmbarkStudios/cargo-deny/releases/download/$CARGO_DENY_VERSION/$name.tar.gz" -o "$tmp/deny.tar.gz" &&
		tar -xzf "$tmp/deny.tar.gz" -C "$tmp" && deny=$tmp/$name/cargo-deny
fi
if [ -z "$deny" ]; then
	echo "could not run: cargo-deny is not installed (sh install.sh)"
	unknown=1
else
	for c in $RUST_CRATES; do
		if ! out=$("$deny" --manifest-path "$c/Cargo.toml" --config deny.toml check 2>&1); then
			case "$out" in
			*FAILED*) echo "$c:"; echo "$out" | grep -E '^error|ID: |Solution: '; found=1 ;;
			*) echo "$c: could not run: $(echo "$out" | tail -3)"; unknown=1 ;;
			esac
		fi
	done
fi

echo "npm: the reference app (a warning)"
if command -v npm >/dev/null; then
	(cd examples/notes && npm audit --package-lock-only 2>&1) | tail -15
else
	echo "npm is not installed"
fi

[ $found = 0 ] || { echo "vulnerable: upgrade what is named above" >&2; exit 1; }
[ $unknown = 0 ] || { echo "a scan could not run" >&2; exit 2; }
echo "clean"
