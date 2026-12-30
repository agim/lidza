# Changelog

Releases are git tags; `go install github.com/agim/lidza/cmd/lidza@<tag>`
installs that CLI, and `lidza version` prints it. Apps depend on the same
version in `go.mod`. `install.sh` pins the newest release here;
`scripts/release.sh vX.Y.Z` turns "Unreleased" into a release, bumps the
pin, tags and pushes. A change that breaks an app built on an earlier
release is listed first under its version as "Breaking:", with what to
change. A release without one is additive: an app updates with
`lidza update --migrate`. `docs/versioning.md` defines the public API
these rules cover.

## v0.1.143 (2026-12-30)

- OpenTelemetry 1.48.0 (security, for apps that export traces):
  a request with malformed text could drop a whole batch of traces
  (GHSA-49pp-h3pg-v763), a throttling collector could block exports
  (GHSA-fjhj-hvgg-j937), and a malformed `OTEL_EXPORTER_OTLP_HEADERS`
  could put its credentials in the log (GHSA-g3pw-h497-xqr9).
- `scripts/security.sh` also reads GitHub's open alerts for the Go
  modules, which can come before Go's own database has them.

## v0.1.142 (2026-12-27)

- `serde_json` 1.0.157 and `serde` 1.0.230 in the core crate, the media
  and geo packs and the reference app (security: RUSTSEC-2026-0649, 0650,
  0659; the earlier `serde` was yanked). New apps and packs start with
  them. An app that has the media or geo pack, or a crate of its own,
  owns its lock file: run `cargo update -p serde_json -p serde` in
  `packs/<name>/rust`, then `lidza pack build <name>`.
- `scripts/security.sh` runs every vulnerability scan of the framework
  (Go with its standard library, Rust, npm); `scripts/release.sh` uses it,
  and fetches the pinned `cargo-deny` for the run where it is missing, so
  a release no longer goes out with the Rust scan skipped.

## v0.1.141 (2026-12-27)

- `lidza` runs the CLI release an app's `go.mod` pins, so apps on
  different releases work side by side and each updates at its own pace.
  A missing release is installed once into the user's cache directory;
  if that fails the command stops. Before, one installed CLI served only
  the apps on its own release and the rest failed with "framework module
  does not match CLI". Every project command runs on the app's release,
  so one added later is there once the app is updated.
  `LIDZA_TOOLCHAIN=local` keeps the installed CLI. `new`, `update`,
  `doctor` and `version` do not switch; a source-built CLI, a local
  checkout and a fork do not either (`docs/versioning.md`).
- `lidza dev` stops generating and the MCP tools refuse, saying to
  restart, once `go.mod` pins another release than they started with.
- Go 1.27.5 in the framework's and the reference app's `go` line and
  `golang.org/x/net` v0.64.0 (security: GO-2026-7037, 7038, 7039, 7049,
  7051, 7052), so `lidza new` and `lidza update` write 1.27.5 for apps.

## v0.1.140 (2026-11-22)

- Go 1.27.4 in the framework's and the reference app's `go` line
  (GO-2026-6859), so `lidza new` and `lidza update` write 1.27.4 for
  apps; the reference app's npm dependencies updated by `npm audit fix`
  (#88).

## v0.1.139 (2026-11-08)

- The built-in MCP endpoint (`/mcp` on a running app) answers behind a
  proxy that forwards the public Host header to a loopback listener, as
  the deploy platform does: mcp-go's DNS-rebinding guard, which refused
  that pairing with 403, is off, since every request must carry the
  bearer token, which a rebinding page cannot supply (#82).

## v0.1.138 (2026-11-08)

- Pages are built from the app's components: the guide's new "Pages and
  components" section (one layout, one type scale, room between blocks,
  a component for every control, never the browser's own `<select>`,
  `<dialog>`, `confirm()` or `alert()`, state decided first, dry,
  accessible by construction), a line in the framework block of
  `AGENTS.md`, the recipe "Build a page from the components"
  (every template) and a step in "Add a page". The react template ships
  `src/ui.tsx`: `Page`, `Section`, `Stack`, `Row`, `Notice`, `Empty`,
  `Button` (tones, `to` for a link), `Field` with `TextInput`, `TextArea`
  and `SearchInput`, `Select` (a combobox over a listbox with the
  keyboard and a screen reader as the browser's has), `Dialog` and
  `Drawer` on the `<dialog>` element; its pages and `src/list.tsx` are
  built from them, and `lidza snippet ui` brings the file to an existing
  app.
- `lidza check` L026 warns on a `<select>`, a `<dialog>` written by hand,
  `confirm()`, `alert()` or `prompt()` in a page of an app that has
  `src/ui.tsx` (or `src/ui/`); the components themselves, tests and
  build output are exempt, and `lidza:ignore L026` exempts a line.

## v0.1.137 (2026-11-07)

- Breadcrumbs are links: rule 10 of the navigation conventions
  (`docs/navigation.md`, the guide's "Navigation", the recipe "Keep a
  view in the address", `AGENTS.md`). Every crumb but the last is a link
  to that ancestor's address, the last is the view itself marked the
  current page; the trail is the app's structure and does not replace
  the back link. The react template ships `Breadcrumbs` in
  `src/navigation.tsx` (`lidza snippet navigation`), shown on the items
  page and checked in `e2e/navigation.spec.ts`; the other templates get
  the markup.
- `lidza credentials show NAME` prints the value alone again. Since
  v0.1.134 it also wrote the note about an unreadable database to
  stderr, so a script or test reading the whole output (the platform
  evals in CI, where a fresh app has no database yet) saw two lines.
  `list`, `show` and `unset` keep the note.

## v0.1.136 (2026-11-06)

- `lidza new` writes the full Go version in the `go` line of `go.mod`
  (`go 1.27.3`, not `go 1.27`), and `lidza update` raises an older line
  to the version the CLI was built with, never lowering it: every app
  then states the toolchain it was last built with, patch included. The
  Dockerfile keeps the minor image tag (`golang:1.27-bookworm`), which
  floats to the newest patch.

## v0.1.135 (2026-11-06)

- Browser navigation conventions for every app (`docs/navigation.md`):
  every view has an address that Back, Forward, reload and a shared link
  land on. The guide's new "Navigation" section, a line in the
  framework block of `AGENTS.md` and the recipe "Keep a view in the
  address" give the rules: a record by its slug in the path, a tab or a
  wizard's step as a path segment, a filter, search, sort, page or
  selected row as a search parameter that replaces the history entry (a
  new view pushes one), no hash routing (the fragment is for in-page
  anchors and secrets), links as `<a href>`, back links that go back
  through history when the previous entry is the app's and to the parent
  otherwise, the title following the view, scroll restored on Back. The
  recipes "Add a page" and "Add a paginated, filterable list" follow
  them.
- `lidza check` L025 warns on hash routing (`location.hash = ...`, a
  `hashchange` router, a hash history, `#/` links), `history.back()` by
  hand and a link labelled "Back" to one fixed page, in the frontend,
  the htmx views and static scripts.
- react template: `src/navigation.tsx` with `BackLink` (TanStack Router
  `Link` props; back through history while the router's previous entry
  is the app's, else to its `to`, rendered as that `<a href>`), `useTitle`
  and the search-parameter parsers `searchText`, `searchChoice` and
  `searchNumber` for `validateSearch`; `scrollRestoration: true`; items
  pages showing a filter in the search parameters, `/items/$slug` with a
  back link and tabs as child routes; `e2e/navigation.spec.ts`. A route
  with `validateSearch` or `staticData: { prerender: false }` is not
  prerendered, so an address with search parameters no longer hydrates
  the markup of the address without them. `useListState` reads and writes
  the address through the router, so the router's location and
  `useSearch` stay current. For an app created before:
  `lidza snippet navigation > src/navigation.tsx`.
- svelte template: client-side routes (`src/router.svelte.ts` over
  `src/routes.ts`): plain `<a href>` links, numbered history entries,
  scroll kept per entry, `searchParam` and `setSearch`, `BackLink.svelte`,
  a title per route; the build prerenders each route without `:params`
  and keeps a shell for every other path. The same items pages and
  browser test as the react template.
- astro template: `BackLink.astro` with `src/back.ts`, items pages with a
  filter in the address and tabs as pages, `src/pages/404.astro`, and a
  title per page with the app's name.
- htmx template: items pages with a `GET` filter that htmx swaps with
  `hx-replace-url`, `/items/{slug}` and its tab as Go routes, a 404 page
  for an unknown slug, `data-back` links (`static/back.js`) and a title
  per page with the app's name.
- A build of static pages with a `404.html` and no shell (the astro
  template) answers an address it has no page for with that page and
  status 404, not the home page with 200.

## v0.1.134 (2026-11-06)

- Dependencies: brotli 1.2.8, pgx 5.12.0 (puddle 2.2.3), mcp-go 1.5.0.
- `lidza credentials list`, `show` and `unset` say on stderr when the
  settings saved from the admin pages could not be read (the database
  unreachable, a query failing) instead of silently treating them as
  absent; `unset` then no longer looks like it removed a saved value.

## v0.1.133 (2026-11-05)

- `usePreferences` in the react template (`src/preferences.ts`): an
  account's display choices (a list's order, a view, a collapsed panel)
  from the auth pack's preference routes, read once into the query cache
  under the account's id, shown at once when changed, sent in order,
  rolled back and reported when refused, and flushed before sign-out; a
  stored value of another type than the default reads as the default.
  With it the recipe "Remember a display preference" (every template),
  the guide's "State" section on where state lives (rows, the query
  cache, the address, preferences, the component; no global store), and
  `lidza snippet preferences` and `preference-handlers` from the
  reference app, which keeps the order of its notes this way.
- The generated client typed a `json.RawMessage` as a base64 string on
  Go 1.25 and later, where it is an alias of `jsontext.Value`: the auth
  pack's preference values came out as `Record<string, string>`. They
  are any JSON value (`unknown`) again.
- Rule L005 accepts an official pack's API types in an app's handler
  (`auth.PreferencePatch`, `auth.PreferenceState`): they are validated
  and reach the client as the schema's types do.
- The recipe "Add a recipe" named the guide as where an app recipe is
  appended; it is `docs/lidza-recipes.md`.

## v0.1.132 (2026-11-03)

- `storage.PutMultipart` streams large private objects to S3-compatible
  stores with one buffered part and aborts incomplete uploads on error.

## v0.1.131 (2026-11-03)

- `jobs.Cron(expression, zone)`: a schedule from a five-field cron
  expression in a time zone, with lists, ranges, steps, month and weekday
  names, Sunday as 0 or 7, and the @hourly, @daily, @weekly, @monthly and
  @yearly aliases; a day-of-month and a day-of-week together mean either,
  as cron reads them. A malformed expression, an unknown zone, @reboot
  and an expression that is never due are errors, so an app validates
  before it stores one. Clock changes are met as `Daily` meets them: a
  skipped time runs at the instant the clocks jump to, a repeated one
  runs once. Durable scheduling, one run per due time across nodes and
  one catch-up after downtime come with it, as with every schedule (#76).

## v0.1.130 (2026-11-03)

- Test support an app keeps beside its tests (packages under `tests/`,
  or a `testkit`, `testutil` or `testsupport` directory: helpers and
  provider stubs only tests import) is test code to the application
  rules, like `_test.go` files: L001, L016 and L017 leave it alone. An app
  that split its tests by area got 193 findings on its stubs (#75).
- `lidza verify`'s "tests not weakened" step reads a split of the tests
  into packages as the move it is: a deleted test file whose tests
  reappear under the same names in other files, and an assertion removed
  from one file and added word for word to another, are moves, noted in
  the report, not deletions (#75).
- `lidza verify` tests what the staged change reaches: the changed
  packages and every test package that imports one of them, through its
  dependencies (a change to `go.mod`, `schema.lidza`, `db/`, `packs/` or
  the test environment reaches all); the report carries the mode and the
  packages. `--full` tests every package, as `lidza ship`, `--strict` and
  the generated CI do, and only a full run stamps the tree as tested;
  `lidza verify --install-hook --full` writes a hook that always does.
  `lidza test --changed` (or `--changed=master` for a branch) runs the
  same selection on its own. On an app with ten test packages, a
  one-package change ran all ten, 235 s of a 287 s verify (#72, #75).

## v0.1.129 (2026-11-03)

- The auth pack now stores bounded account display preferences in PostgreSQL,
  independently of sessions and browsers. Caller-only GET/PATCH routes and Go
  methods merge partial updates without losing unrelated concurrent changes;
  validation, request/query limits and account-deletion cleanup are included.
  Generate and migrate the additive `auth_preference` table before using them.
  See `docs/account-preferences.md`. Closes #78.
## v0.1.128 (2026-10-27)

- The recipes leave the guide: `docs/lidza-recipes.md` holds the
  framework's recipes (refreshed by `lidza gen`) and the app's own
  (`lidza recipe add`), and `docs/lidza-guide.md` keeps the layout, the
  commands and the rules, 66 KB instead of 158 KB in the template. Every
  recipe was already a skill and an MCP prompt; the guide now says so and
  lists where they are. `lidza gen` (so `lidza update`) moves an app's
  recipe sections out of its guide once, keeping its own recipes.

## v0.1.127 (2026-10-27)

- `lidza mcp` lists the framework tools at once and builds and starts
  the app's own tools in the background, announcing them when they are
  up: the build ran inside the server's start before, and on a loaded
  machine it outran Claude Code's start-up timeout, which dropped every
  tool for the session.
- `lidza check` runs the whole-program checkers (go vet, staticcheck,
  govulncheck, the rules, cargo check) at most half-the-CPUs at a time
  (`--jobs N`): all at once on a 4-core machine made each of them take
  minutes instead of seconds. The dependency scanners run when a lock
  file changed or the last scan is a day old (`.lidza/security-scan.json`),
  not on every check; `--security` and `lidza verify --strict` run them
  always.
- A check, a test run and a verify that passed are recorded with the
  tree they passed on (`.lidza/checked.json`, `tested.json`,
  `verified.json`): `lidza verify` does not repeat a check or tests that
  passed on the unchanged tree, and the pre-commit hook does not repeat
  a verify that passed on the index being committed (`lidza verify
  --hook`; git's own environment marks the hook for hooks written
  earlier). Before, an agent's check, test and verify ran the same
  tools three times before every commit; on one app the hook alone
  took ten minutes.
- `lidza test` no longer runs the frontend type-check and lint after the
  Go tests; `lidza check` owns them.
- `lidza_routes` lists the routes from the source alone, in
  milliseconds; the type-check that gave handler signatures took
  seconds on every call and is `lidza_context`'s.
- `lidza api <package>` on the CLI gives the signatures with a hint,
  like the MCP tool, when the whole package would be over 24 KB; a
  `--filter` prints only the packages with a match.
- The generated `AGENTS.md` says to read the guide's section a task
  needs, not the file, and to run `lidza check` once per batch of edits.
- Team notes live in `docs/notes.md`, not in the agent files: `lidza
  note add` writes there, `lidza note list [--grep word] [--since date]`
  (MCP `lidza_notes`) finds the ones for an area, and `lidza gen` (so
  `lidza update`) moves the notes an app's `AGENTS.md` holds there once,
  leaving a pointer. `AGENTS.md` is read whole at the start of every
  session; one app had 147 notes in it, 57 KB of a 67 KB file. `lidza
  decision list --grep word` (MCP `lidza_decisions`) finds the decisions
  for an area the same way; the guidance says to query, not to read the
  log. Rule L024 warns when an agent instruction file is over 16 KB or
  still holds notes.

## v0.1.126 (2026-10-27)

- admin: the Model fields on the Language model page offer the
  provider's own models for the key on the page, saved or just typed,
  and Save refuses a name the provider does not have, naming the nearest
  ones (a typo, a retired ID, a name guessed from the placeholder's
  pattern). When the list cannot be had (no key yet, the key refused,
  the server unreachable) the field stays free text and says why.
  `llm.ListModels` and `llm.ListEmbedModels` list a provider's models
  (Anthropic, OpenAI and compatible servers, Google, Ollama; `fake` has
  none); `admin.Field.Choices` is the hook any section can use (#62).

## v0.1.125 (2026-10-21)

- Build with Go1.27.3 to fix GO-2026-6809 in certificate verification;
  release and application builds must use this patched toolchain or newer.

- Add explicit verified gateway transport (`pkg/gateway`): authenticated TLS1.3
  hops, authorized peer keys and authority, request-bound bounded metadata,
  shared atomic replay protection and native TLS-edge integration. Evidence
  stays separate from direct request TLS; forwarded headers alone are not proof.
  `App.PrivateTLS` supports a dedicated mTLS backend without plaintext fallback.
  See docs/gateway-transport.md for the opt-in contract and trust boundaries.

## v0.1.124 (2026-10-21)

- Each Go test package gets its own copy of the test database, so
  `go test` runs an app's test packages in parallel without their rows
  colliding: `lidzatest.Start` clones the migrated `.env.test` database
  as `<app>_pkg_<package>_test` once per package and run (Postgres
  `CREATE DATABASE ... TEMPLATE`, under a second), and `lidza test` drops
  the copies at the end. Only a `*_test` database on this machine is
  cloned; anything else, or `LIDZA_TEST_SHARED_DB=1`, keeps the shared
  database. `lidza test -p N` caps the packages run at once (#71).
- admin: tables stack on a phone, below 768 px: each row a block with
  the first cell as its heading and the others as label and value,
  labelled from the column headings by the pack's script, on the pack's
  pages and an app's own alike. `data-no-stack` keeps a table a grid
  (#67, #63).
- admin: `Options.Version` shows the app's own version beside Līdza's in
  the footer and on the Overview (#59).
- admin: a setting hidden for the selected provider is not saved (a
  password manager filled the hidden Server address with the operator's
  email and Anthropic calls went to it), and address fields take only an
  http(s) URL. The llm pack ignores, with a warning, a base URL for
  Anthropic, OpenAI or Google that is no address, and refuses one for a
  compatible server or Ollama (#62).

## v0.1.123 (2026-10-19)

- llm: Google embeddings from the default model (`gemini-embedding-001`
  at 768 dimensions) are scaled to unit length: the API normalises only
  full-size vectors, and an unnormalised one skews dot-product and L2
  search.
- llm: on Anthropic, `Generate` with a type that holds a map (an object
  open to any key, which structured outputs cannot express) puts the
  schema in the system prompt instead of `output_config`; the reply is
  checked as before. It came back with the map empty.

## v0.1.122 (2026-10-19)

- llm: the current models work end to end.
  - Anthropic structured output (`Generate`) uses `output_config.format`
    with a closed schema; the forced tool it used before is refused by
    Claude Sonnet 5.5, Opus 5.5 and Fable 5.1.
  - Thinking replies are kept whole in `Response.Raw` and sent back
    unchanged by `Run` (`Message.Raw`): the newest Claude models think by
    default and refuse a tool loop that drops their signed thinking.
    Gemini 3's thought signatures ride on `ToolCall.Signature` the same
    way.
  - `Temperature` is not sent to models that refuse it (Claude Opus 4.7,
    Sonnet 5 and later; OpenAI's reasoning models).
  - A provider's safety decline is `Response.Stop` "refusal" (Anthropic
    `stop_reason`, OpenAI `refusal` and `content_filter`, Gemini safety
    finish and prompt blocks); `Generate` returns `llm.ErrRefused`.
- llm defaults, when `LLM_MODEL` / `EMBED_MODEL` are empty: Anthropic
  `claude-sonnet-5-5` (was `claude-sonnet-5`), OpenAI `gpt-6-luna` (was
  `gpt-5-mini`), Google `gemini-3.8-flash` (was `gemini-2.5-flash`,
  retiring) and embeddings `gemini-embedding-001` at 768 dimensions (was
  `text-embedding-004`, shut down). `llm.DefaultModels` and
  `llm.DefaultEmbedModels` list them; the admin page's placeholders
  follow. `LLM_MAX_TOKENS` defaults to 4096 (was 1024): thinking counts
  against it.

## v0.1.121 (2026-10-18)

- `lidza check` runs three vulnerability scanners: `govulncheck` (code
  that calls a vulnerable Go function, at the call site), `cargo deny
  check advisories` (RustSec advisories in the app's Rust crates) and
  `npm audit --omit=dev` (high and critical advisories in the packages the
  frontend ships). Findings are warnings with the upgrade that fixes
  them; `--strict` and `lidza verify --strict` fail on them. A scanner
  that is not installed is skipped, and one that cannot reach its
  database (offline) fails to run without failing the check.
  `install.sh` installs `govulncheck` v1.9.0 and `cargo-deny` 0.20.2,
  and `lidza doctor` reports them.
- The framework's release gate and CI run gosec through `golangci-lint`
  (`.golangci.yml`) and `cargo deny` on the Rust core and the official
  packs (`deny.toml`: advisories, permissive licenses, crates.io only).
  No finding was a vulnerability; the false positives carry
  `//nolint:gosec` with the reason.
- `examples/notes` agent files regenerated for the v0.1.120 live-update
  guidance.

## v0.1.120 (2026-10-14)

- New and refreshed agent guidance makes live-update acceptance mandatory:
  repeated updates, slow/failed reads, reconnects, pause/resume, retained
  values/editors, stable ordering/geometry/colors and rendered desktop/phone
  checks throughout the refresh interval. The Publish live updates recipe
  carries the gate into generated skills. Explicit browser restrictions are
  respected and missing rendered evidence must be reported as unverified.

## v0.1.119 (2026-10-14)

- WebSocket upgrades use the configured stream deadline (ten minutes by
  default), instead of disconnecting at the ordinary thirty-second API
  deadline. Ordinary API requests keep their deadline; stream connections
  remain bounded and clients reconnect when the stream lifetime expires.
- Migration tests distinguish PostgreSQL 18's validated native NOT NULL
  constraints from temporary migration CHECK constraints, while still failing
  on any invalid index, unvalidated constraint or leftover temporary check.

## v0.1.118 (2026-10-13)

- Two-factor enrollment now returns a locally rendered `qrCodeDataUrl` for
  scanning from another device. The QR encodes the same `otpauthUrl`; the URI
  and manual secret remain enrollment-only fallbacks and no external QR service
  receives the factor secret.

## v0.1.117 (2026-10-13)

- The destructive-migration development test now derives its temporary
  database connection from `LIDZA_TEST_DATABASE_URL`, so CI works with both
  TCP and local Unix-socket PostgreSQL configurations.

## v0.1.116 (2026-10-13)

- CI and the installer use staticcheck 2026.2.2, whose Go analysis tools
  understand Go 1.27 export data; the reference app's generated framework
  files and snippets are refreshed with the current authentication schema,
  migrations and 15-minute step-up guidance.

## v0.1.115 (2026-10-13)

- Purpose-bound two-factor step-up grants now last 15 minutes, allowing sensitive consoles to show and extend a clear just-in-time access window.

## v0.1.114 (2026-10-13)

- Authenticator-app two-factor authentication and purpose-bound step-up:
  `auth.Mount` serves enrollment, status, recovery-code and step-up routes;
  password sign-in requires `X-Lidza-OTP` after enrollment; factors are
  sealed with the master key; codes are single-use and brute-force bounded.
  A step-up lasts at most ten minutes and is bound to the current account,
  session, purpose and target. `auth.AuthorizeStepUp` gates a sensitive
  route and emits allowed/rejected `OnEvent` records without the protected
  value.
- Admin setting forms opt out of browser/password-manager autofill. Secret
  controls use `autocomplete=new-password`, and controls in a provider group
  are disabled while the group is hidden, so they are not submitted.

## v0.1.113 (2026-10-13)

- Keeping app settings in the app is an option, not the rule: the
  guide, `docs/deploy.md` and the agent guidance describe the
  environment, the credentials file and the database as equal homes
  for an app setting (the environment wins). The production start note
  on app settings from the environment is an Info line, and `lidza
  ship` writes `deploy.env` as before, without the note to move app
  settings.

## v0.1.112 (2026-10-13)

- App settings live in the app (a convention, and the tools for it):
  - Every setting is an app setting (keys, providers and models,
    `APP_URL`, `MAIL_FROM`, buckets, admins, `AUTH_SECRET`) or the
    deployment's (`infra`: the database, the master key, addresses,
    logging, tracing, tuning): `env.Kind`, and a Kind column in
    `docs/configuration.md`. App settings are saved in the app's
    database, sealed with the master key, so an app moves with its
    database; the environment needs only the deployment's.
  - `lidza settings list | get | set | unset | import` (MCP:
    `lidza_settings_list`, `lidza_settings_set`) work on the app's
    database (`--production` for production's); `import` moves the app
    settings in `.env`, `.env.<mode>`, `deploy/production.env`, the
    credentials file and the environment into it. Infrastructure
    settings are refused.
  - The admin Settings page edits every app setting no pack page does
    (Application, Administrators, Sign-in policy, Billing, Language and
    time zone, Analytics, more Mail, Models and Storage), from a table
    generated with `docs/configuration.md`.
  - `AUTH_SECRET` is no longer required: unset, it is generated on the
    app's first start and kept in the database, the same on every node
    (needs the master key).
  - Production logs at start which app settings the process
    environment sets (names only): those lock their field on the admin
    pages until they are removed from the server or deploy platform.
  - A value saved on one node reaches every node within
    `DB_CREDENTIALS_POLL` (10s), and the packs reconfigure there too.
  - New apps: `lidza install` writes only `DATABASE_URL` and `CACHE_URL`
    to `.env`; the packs' `.env.example` lines for app settings are
    comments; development defaults `APP_URL` to `http://` plus
    `LIDZA_ADDR` and `MAIL_FROM` to `dev@localhost`; `.env.test` gets a
    test-only `AUTH_SECRET`. `lidza ship` still writes app settings
    from `deploy.env`, under a note to move them into the database.
  - Unchanged: an environment variable still wins over a saved value,
    and the credentials file stays as the development seed. Existing
    apps keep working; `lidza check` lists what to move, and
    `lidza settings import` moves it.

## v0.1.111 (2026-10-12)

- Storage: `Privacy(ctx, key)` and `PrivacyProbe(ctx, key)` check
  whether anonymous clients can reach an object (#56). After confirming
  the object exists (authenticated `Stat`), they send, with no
  credentials, cookies or signature, a HEAD of the object, a listing
  under the store's prefix, and a HEAD at `STORAGE_PUBLIC_URL` when set;
  each check is reported with its scope, time, status and an outcome
  `denied`, `public` or `inconclusive` (redirects, which are not
  followed, server errors, timeouts). `Private` is true only when every
  check is denied; a missing object is an error, never "private".
  `PrivacyProbe` puts a small object at a key that must not exist,
  checks it and removes it, and marks the report as a probe that speaks
  only for that key. Nothing is downloaded; each request is bounded;
  signed URLs and credentials never appear in the report. Bucket
  policies, ACLs and public-access blocks are not read.

## v0.1.110 (2026-10-12)

- Mail: click and open tracking are off by default (#57). Mailgun
  (`o:tracking`, `o:tracking-clicks`, `o:tracking-opens` = no, on the
  form and the MIME endpoint), SendGrid (`tracking_settings`) and
  Postmark (`TrackLinks: None`, `TrackOpens: false`) are told so on every
  message, whatever the account's defaults, so a verification or reset
  link is never rewritten to an http tracker a link scanner can spend.
  `MAIL_TRACKING=true` leaves it to the account. Resend has no
  per-message switch: turn tracking off for its domain.
- `lidza credentials show`: the section saved from the admin pages no
  longer repeats the sealed file's header; it says how those values are
  changed (the admin pages; `lidza credentials unset NAME`) (#55).
- Admin settings cards fit a phone (#58): a description with one long
  word (a sign-in callback URL on the app's domain) breaks and the
  header wraps, instead of pushing the status badge, and the page,
  sideways (114px at 390px wide in the new eval).

## v0.1.109 (2026-10-12)

- `devserver.Static` (and so `App.Head`) sets the head of a named HTML
  file too (`/console.html`): it skipped the hook there, while the home
  page, prerendered directory pages and the shell had it (#54). A test
  covers every kind of page with the hook's status, escaping, CSP hashes,
  ETag and conditional GET/HEAD, and that assets and missing HTML files
  never call it.

## v0.1.108 (2026-10-12)

- Framework version drift (#53): when the CLI's release differs from the
  one the app's `go.mod` pins, `gen`, `dev`, `install`, `check`, `note`,
  `decision`, `recipe` and `brief` print one line naming both and the
  command that fixes it (`lidza update --cli-only --to <go.mod's
  version>`, or `lidza update` when the CLI is newer); `gen`, `dev`,
  `install` and `recipe add` leave the agent files (`AGENTS.md`, the
  guide, the skills) as the repository has them; `lidza verify`, and so
  the pre-commit hook, fails a "framework version" step; `lidza doctor`
  names the fix. A local `replace` checkout and a CLI built from source
  are exempt.
- Insecure form targets (#52): `lidza check` L022 warns on a form whose
  `action` or `formaction` is `mailto:`, `http:` or another non-https
  scheme in templates and components (an https page reports it as mixed
  content on load); `mailto:` links are not flagged.
  `lidza audit performance` reports the rendered forms' resolved
  targets the same way (`form-target`), and the browser's own
  `MixedContentIssue`s on an https page (`mixed-content`); over plain
  http it notes that mixed content shows only on https.

## v0.1.107 (2026-10-11)

- `GET /tls-allow?domain=<host>` (#51): a TLS terminator in front of the
  binary (Caddy's on-demand TLS `ask`) gets the app's verdict, 200 for a
  host in `LIDZA_TLS_DOMAINS` or one `App.TLSHosts` approves and 404
  otherwise, through the same cache, refusal log and caps as the
  binary's own TLS server. The admin overview lists the approved and
  refused hosts whether or not the binary serves TLS. Served when the
  app has `TLSHosts` or `LIDZA_TLS_DOMAINS`; the operator's, like
  `/metrics`: a request carrying `X-Forwarded-For` or `Forwarded` gets
  a 404.

## v0.1.106 (2026-10-11)

- Storage (#50):
  - Named stores: `STORAGE_STORES=media` declares a store with its own
    bucket, prefix, public URL and directory (`STORAGE_MEDIA_BUCKET`,
    ...), taking the provider, address, region, keys and CDN token from
    the main store unless it sets its own; `storage.Named(ctx, "media")`
    returns it with the same methods. A named store that would share the
    main store's bucket and prefix is refused at start.
  - `Purge(ctx, prefixes...)` empties the CDN's cache (a trailing slash
    purges a folder): DigitalOcean's Spaces CDN with `STORAGE_CDN`,
    `STORAGE_CDN_ENDPOINT_ID` and `STORAGE_CDN_TOKEN`, in batches of 50;
    a no-op for the local provider; for a bucket without a CDN, an
    error naming the settings.
  - `PresignDelete` alongside `PresignGet` and `PresignPut`.

## v0.1.105 (2026-10-11)

- `lidza audit layout --stability` (#49):
  - Runs on every page, not only pages with nested scrollers: a page
    that scrolls only as a document (a list on a phone) used to report
    OK without running the trigger.
  - Checks the document: it scrolls part way, records the scroll
    position and the reading anchor (the element at the reader's eye
    line), and faults a document whose anchor moved on screen, or
    vanished while the offset moved, with the evidence (from, to, the
    anchor, how far). An update that keeps the anchor in place passes
    though the offset changed.
  - Focuses with `preventScroll` and records the baseline after focusing,
    so focusing a control off to the side no longer reads as a reset;
    with no nested scroller it focuses the first control in view.
  - Reports `triggered` (the trigger runs exactly once) and the number
    of nested scrollers checked.

## v0.1.104 (2026-10-10)

- `auth.RefreshGrace` is 15 minutes (was 1): a renewal whose reply never
  reached the browser (a navigation or a closed tab cancelled it) left
  the browser holding the replaced refresh token, which stopped working
  a minute later; it now works for the access token's default lifetime.
  A stolen replaced token is usable for as long, for access tokens only.

## v0.1.103 (2026-10-10)

- Signed-in sessions no longer end early:
  - Parallel requests after the access token expired (a page loading
    several things at once) each rotated the session: in a test 7 of 8
    did, and the browser kept whichever reply came last, a refresh token
    dead a minute later. Rotation is now conditional: one request
    rotates, the others renew their access token within the grace.
  - A database error while renewing or checking the session (a pool
    timeout, a restart) counted as an ended session and cleared the
    cookies: everyone signed in was signed out. It is now a 503 with the
    cookies kept.
  - Sessions slide as documented: renewing moves the session's end to
    `AUTH_REFRESH_TTL` after now; before, it ended that long after the
    sign-in however active the user was.
  - The refresh cookie is `SameSite=Lax` like the access cookie (it was
    Strict): a link from another site to a page rendered on the server
    arrived without it, the expired access token could not be renewed,
    and the session's cookies were cleared. An expired access cookie
    without the refresh cookie now leaves the cookies alone.
  - `auth.ErrSessionExpired` is `Refresh`'s 401; other errors are the
    database's.

## v0.1.102 (2026-10-10)

- `lidza gen deploy --k8s` writes `deploy/k8s/<name>.yaml`: a
  Deployment (nonroot, read-only root filesystem, capabilities dropped,
  `/healthz` and `/readyz` probes, settings from a Secret, migrations at
  start under the advisory lock), a Service and a PodDisruptionBudget.
  Verified on a local kind cluster: both replicas ready, one applied
  the migration, a request through the Service enqueued a job that ran.
  Once written, `lidza gen deploy` keeps the file current.
- `docs/configuration.md`: every setting an app reads (121), with its
  default and description, generated from the source: the packs'
  `Config` env tags, the `Env` constants and the settings read by name
  (`go generate ./pkg/configref`; the test fails while it is stale or a
  setting read by name is undocumented).
- `CONTRIBUTING.md` (what is accepted, set-up, the checks, conventions,
  the license of contributions) and issue templates for bugs and
  feature requests, with the private vulnerability report linked.
- Recipe "Sell a feature to teams": workspaces, billing per workspace
  and an LLM call behind the plan check, with the framework's own
  end-to-end test of it (`packs/billing/teamflow_test.go`: invite,
  402 before paying, a signed Stripe event, 200 for members, 402 for
  another workspace, 403 for a stranger).
- OpenTelemetry tracing (`pkg/tracing`), off until
  `OTEL_EXPORTER_OTLP_ENDPOINT` is set (OTLP/HTTP; the standard `OTEL_*`
  variables apply). Spans for requests (named by route pattern,
  continuing an incoming `traceparent`), database queries under a
  request or job (by sqlc name, without SQL or arguments), job enqueue
  and run (the run continues the enqueuing trace through the job row's
  new `trace_parent` column; a table without it keeps working), mail
  sends, LLM chat and embedding calls (model and token counts), and
  calls through `lidza.HTTPClient(ctx)`, which send `traceparent` on.
  Logs written with a request's context, and `lidza.Log(ctx)`, carry
  `trace_id` and `span_id`. `tracing.Span`/`End` for an app's own spans,
  `tracing.Install` for tests. Apps with the jobs pack: `lidza gen`
  adds the column (a nullable add, safe while serving).

## v0.1.101 (2026-10-10)

- Migrations without downtime:
  - Each statement waits at most `DB_MIGRATE_LOCK_TIMEOUT` (default 5s)
    for a lock and is retried three times after a timeout; the error
    then says which lock and what to do. `db.Migrate`, `MigrateUntil`
    and `Rollback` take options (`db.LockTimeout`); existing calls
    compile unchanged.
  - A migration starting with `-- lidza:no-transaction`
    (`db.NoTransaction`) runs statement by statement outside a
    transaction, as `CREATE INDEX CONCURRENTLY` needs.
  - `lidza gen` writes changes to existing tables in their non-blocking
    forms: indexes built and dropped `CONCURRENTLY`, foreign keys and the
    check behind `NOT NULL` added `NOT VALID` and validated, a unique
    field as a concurrent index that becomes the constraint. They go in
    a second migration, `<stamp>_..._concurrently`, after the first.
    Migrations already generated are not changed.
  - `lidza check` L021 (a warning) on new, uncommitted migrations: a
    rename, a type change, a dropped column or table, a volatile default
    on a new column, and hand-written statements that lock a table with
    rows; the message names the expand-and-contract steps.
    `docs/deploy.md` has the details.

## v0.1.100 (2026-10-10)

- Sign-in and account-connect redirects (`?redirect=`) refuse control
  characters and backslashes anywhere in the path: `/<TAB>/evil.example`
  passed the check, and browsers drop tabs, so it redirected to another
  site after sign-in. Found by CodeQL.
- `list.Read` refuses `offset` and `limit` beyond 2147483647; a larger
  offset wrapped to a negative number and the query failed with a 500.
  Found by CodeQL.
- Code scanning is the repository's CodeQL default setup (every push to
  master, pull requests, weekly); the workflow added in v0.1.99
  duplicated it and is removed.

## v0.1.99 (2026-10-10)

- Fuzz tests on every parser of untrusted input (webhook signatures,
  access tokens, sealed cookies, stored password hashes, provider keys,
  `schema.lidza`, the credentials file, decimals, dates, search
  highlights, forwarding headers, storage keys, webhook targets,
  timezones, mail addresses); their seeds run with `go test`, and
  `scripts/fuzz.sh [duration]` runs each target. Found and fixed:
  - `auth.CheckPassword` panicked on a stored hash with `p=0` and
    would spend whatever memory and passes a hash named; out-of-range
    parameters are now a mismatch.
  - Outgoing webhooks allowed IPv6 addresses that carry a private IPv4
    one (IPv4-compatible `::7f00:1`, 6to4, Teredo) and `0.0.0.0/8`;
    they are refused like the private address itself.
  - `list.Split` returned an empty highlighted part for a dangling
    start marker.
- Realtime bounds the topics one connection holds
  (`REALTIME_MAX_TOPICS`, default 100) and their length (256 bytes);
  before, repeated subscribe messages grew the hub without limit.
- i18n takes a client's timezone only when it is an IANA zone name:
  no paths, no `Local`, at most 64 bytes.
- `govulncheck` runs before every release (`scripts/release.sh`) and in
  CI. `golang.org/x/net` and `golang.org/x/crypto` move to releases
  without the advisories it reported (none was reachable from Līdza's
  code).
- Code scanning with CodeQL (Go, TypeScript, workflows; security-extended
  queries) per release tag, weekly and on demand, in place of the
  Fortify starter workflow, which needed an account the project does
  not have.
- `docs/security.md`: trust boundaries, what each pack defends against,
  what is left to the app, and how it is checked.
- Roadmap Phase 9, production readiness: security hardening (this
  release), zero-downtime migrations, OpenTelemetry tracing, a
  configuration reference and contributor docs, Kubernetes manifests.

## v0.1.98 (2026-10-10)

- Līdza is licensed under the Apache License 2.0 (`LICENSE`); before,
  the repository carried no license, so nobody else could legally use
  it and pkg.go.dev hid its documentation. The `lidza-core` crate's
  manifest said MIT and now says Apache-2.0 too.
- `docs/versioning.md`: what counts as public API (packages, CLI,
  `schema.lidza`, settings, routes, rule codes, MCP tools), the
  pre-v1.0 rules for breaking changes and deprecation, and a queued
  "v1.0: API freeze" item on the roadmap.

## v0.1.97 (2026-10-10)

- The Dockerfile's runtime copies belong to the image's nonroot user
  (`COPY --chown=65532:65532`, #48): built from a checkout made under
  umask 0077, root-owned 0600 files (a mail template, the migrations,
  the sealed credentials) were unreadable and the app exited with
  "permission denied". Modes are kept, nothing becomes world-readable,
  and the master key, `.env` files and the owner claim stay out of the
  image. Verified by building and running such an image read-only:
  before, exit 1; after, `/readyz` 200. Existing apps: `lidza gen
  deploy`.

## v0.1.96 (2026-10-10)

- The Dockerfile installs sqlc (#47): an app with a `sqlc.yaml` gets
  the supported release (`pack.SQLCVersion`, v1.31.1, the one
  `install.sh` pins) built with cgo in the builder, before its sources
  are copied; an app without one skips it. `lidza build` stops before
  any frontend, Rust or Go compiling when the app generates queries and
  sqlc is missing, naming the install command; `lidza build
  --pregenerated` (or `LIDZA_PREGENERATED=1`) builds with the committed
  `db/queries/gen` and fails when it is missing. `lidza gen` and
  `lidza dev` still only warn. Existing apps: `lidza gen deploy`
  refreshes the Dockerfile.

## v0.1.95 (2026-10-10)

- MCP: tools for the commands and packs that had none. `lidza_gen_llms`,
  `lidza_admins` and `lidza_owner_status` (read-only; adding admins and
  rotating the owner token stay in a terminal); read-only inspection
  tools for the enabled packs: `lidza_jobs` (queue counts, recent jobs),
  `lidza_hooks` (endpoints, deliveries; never secrets), `lidza_billing`
  (subscriptions), `lidza_audit` (events), `lidza_workspaces`
  (workspaces, the owner claim's state). `pkg/mcpserver/coverage.go`
  names each command's and pack's tools or why it has none, and
  `TestCoverage` fails when a new one has neither. The agent files no
  longer claim every command is a tool: they name the ones that stay in
  the terminal and the inspection tools.
- Docs: managed deploys from a portal with
  [Līdza Deploy](https://github.com/agim/lidza-deploy), in the README,
  `docs/deploy.md` and the app guide.

## v0.1.94 (2026-10-09)

- Payments (Phase 8): the billing pack (`lidza pack add billing`), on
  Stripe's HTTP API without an SDK. `billing.Plans` in code (a Stripe
  price and features per plan, `billing.FreePlan` for owners without a
  subscription); `plans.Mount` serves the account, Checkout and portal
  routes and Stripe's signed webhook, which keeps `billing_subscription`
  current (an older event never overwrites a newer one);
  `plans.Has(ctx, owner, feature)` and `plans.Require` (402) check
  without calling Stripe. The owner is the workspace, else the user;
  return addresses are paths on `APP_URL` only. Recipe "Add payments".
- Outbound webhooks (Phase 8): the hooks pack (`lidza pack add hooks`,
  with db and jobs). `hooks.From(ctx).Send(ctx, owner, event, data)`
  and `SendTx` queue a delivery to each enabled endpoint of the owner
  subscribed to the event (all, a name, or `order.*`), signed with the
  Standard Webhooks headers, the same body on every attempt, retried at
  5 s, 30 s, 2 min, 10 min, 30 min, 1 h, 3 h and 6 h, redirects not
  followed. Endpoints that keep failing are disabled. Internal
  addresses (loopback, private, link-local, metadata, CGNAT and
  documentation ranges) are refused when saved and at each connection
  after DNS; `HOOKS_ALLOW_PRIVATE=true` for development. Secrets are
  sealed with the master key. `hooks.Mount` serves `/api/v1/hooks` for
  users to manage their endpoints (create, change, secret, rotate,
  ping, deliveries, replay); the admin pages' Webhooks page lists
  endpoints and deliveries with Replay and Enable. Recipe "Send
  webhooks". `lidza new --packs hooks` adds db and jobs.
- `webhook.Standard` verifies Standard Webhooks deliveries (Svix,
  Resend, another Līdza app); `webhook.StandardSignature` and
  `StandardKey` sign them.

## v0.1.93 (2026-10-09)

- Full-text search (Phase 8): `@search` on string fields (weights
  `@search(A)` to `D`) and `@@search("english")` for the language make
  a weighted GIN index in the migration. `lidza gen resource` searches
  a model with them by full text instead of `position()`: stemmed words,
  quoted phrases, `or`, `-not` (websearch syntax), ranked by relevance
  when no sort is chosen, and the reply's `highlights` mark the matched
  words of the page's rows as parts (never markup; `list.Split`).
  `<Highlight>` and `highlightOf` in `src/list.tsx` show them. A changed
  index definition is now dropped and recreated by the next migration.
## v0.1.92 (2026-10-09)

- Teams and invitations (Phase 8): `auth.Teams` on `auth.Roles`, a
  workspace's id the scope of its memberships. `teams.Mount(r)` serves
  creating, listing, renaming and deleting workspaces, switching the
  current one, members and their roles, and invitations: a one-time
  link mailed through the mail pack, bound to the invited address,
  expiring (7 days), replaced by a newer one and revocable. Nobody
  grants a role with permissions they do not hold; the last owner
  stays; `OnDelete` removes the app's rows in the same transaction;
  `OnEvent` reports each change. `lidza gen` adds the `AuthWorkspace`
  and `AuthInvite` models.
- `auth.RequireWorkspace()` resolves the request's workspace (the
  `X-Workspace` header or the switch cookie; 400 without one, 404 for a
  non-member) and `auth.WorkspaceID(ctx)` returns it. `lidza gen
  resource` scopes a model with `workspaceId` (or `@ref(AuthWorkspace)`)
  to it: every query takes it, the routes sit behind the middleware.
- The admin pages list workspaces with their owners, members and open
  invitations. Recipe "Add teams and invitations".
- A mounted pack's routes reach the client only from the `Mount` the
  app calls, so mounting `auth.Mount` alone adds no workspace routes.

## v0.1.91 (2026-10-09)

- Go 1.27.2: the module's toolchain. Go 1.27.2 writes export data that
  staticcheck 2026.2.1 (its pinned `golang.org/x/tools`) cannot read:
  staticcheck printed internal errors and checked nothing. `lidza check`
  now reports that as one error with the fix (rebuild staticcheck
  against a newer `x/tools`), and `lidza doctor` probes for it.
- Client identity behind proxies (#46): `LIDZA_TRUSTED_PROXIES` (IPs,
  CIDRs, `loopback`, `private`) names the proxies whose
  `X-Forwarded-For` or `Forwarded` counts. Every request's client is
  resolved once (`middleware.ClientIdentity`, installed by `lidza.App`
  in front of every route): from a trusted peer the forwarded chain is
  read from the right, trusted hops skipped, the first other address
  taken, a malformed entry stopping the walk; headers are bounded.
  `middleware.ClientIP` returns it, so `RateLimit`, the auth throttles
  and sign-in events key on each visitor instead of the proxy (behind a
  local proxy every visitor shared one bucket: one client could lock
  everyone out of sign-in). Unset, no forwarded header is trusted.
- The request log adds `client_ip` (the resolved client only), cuts the
  path at 512 bytes and escapes control characters in it; the query,
  headers, cookies and body are never logged (now tested).
- The storage pack's local provider works through an `os.Root`: a
  symlink inside `STORAGE_DIR` pointing outside it is refused, not
  followed. `lidza.DirFS(dir)` serves a build from disk the same way;
  `os.DirFS` follows symlinks out of the directory. Regression tests
  pin the static server against encoded, double-encoded, backslash and
  NUL traversal, dotfiles, build internals and off-origin redirects
  (the 307s scanners see are Go's same-origin path cleaning).

## v0.1.90 (2026-10-09)

- `lidza check` (L020) no longer reports a linked directory at the
  project root as a stray file: a git worktree's `node_modules`, which
  `lidza install` links to the main checkout's, failed `lidza verify`.
- The owner claim (`AUTH_OWNER_CLAIM=true`, #45): on a deployment
  anyone can reach first, the app's first account (`FirstSubject`, the
  automatic admin) is the signed-in account that presents a one-time
  token, not the first to sign in. The token is the platform's
  `AUTH_OWNER_CLAIM_TOKEN` or generated once into
  `config/owner-claim/token` (0600, ignored by git and Docker); only its
  hash is stored (`AuthOwnerClaim`: `lidza gen`, then `lidza db
  migrate`). `status.json` beside it is the hosting agent's contract.
  `/admin` offers the claim form to a signed-in non-admin; `POST
  /api/v1/auth/owner/claim` and `GET /api/v1/auth/owner` serve an app's
  own page. Constant-time, throttled, one conditional update (one winner
  of simultaneous claims), events without the token; ownership never
  reopens; an app that already has a first account keeps it. `lidza
  admin owner status|rotate`. `docs/deploy.md` has the contract and what
  applies live or at a restart.
- Admin sidebar groups: `admin.Page.Group` lists an app's pages under
  labelled sections, in the order their first page comes; pages without
  one stay under "App" with the app's settings. Every labelled section
  (Services too) is a `<details>`, so it folds without a script; with
  `admin.Options.FoldGroups` only the section of the page shown starts
  open, so a long list fits the screen. (#43)

## v0.1.89 (2026-10-08)

- Breaking: app roots now fail `lidza check` and `lidza verify` (L020) for
  test files, extra application Go files and unexpected noise, including
  untracked and ignored files. Existing root wiring remains supported;
  move it into an importable package and set `appDir` before moving its
  integration tests to `tests/`. Preserve unit tests beside their non-root
  package. Keep docs in `docs/`, scripts in `scripts/`, fixtures in
  `testdata/`, and scratch/build output in `.lidza/` or `bin/`.
- New apps put wiring and an exported `New` factory in `app/`, integration
  tests in `tests/`, and only the Go entrypoint at the root. All four
  templates, the reference app, snippets and agent recipes follow it.

## v0.1.88 (2026-10-06)

- Static pages in the react template: a route with `staticData: {
  static: true }` is prerendered without the client runtime (no React,
  router or query code, no hydration payload; JSON-LD kept), so a
  visitor landing on it downloads its HTML and CSS only; `enhance:
  ['name']` adds `src/enhance/name.ts` alone, built as its own entry
  (`src/enhance/disclosure.ts` is the example), and a missing one fails
  the build. The template's About page is static. Apps made earlier copy
  `scripts/prerender.mjs`, `vite.config.ts`, `pageModes` in
  `src/entry-server.tsx` and the `StaticDataRouteOption` declaration in
  `src/router.tsx` from a new app ("Add a page", step 10). (#41)
- `lidza audit performance` (MCP `lidza_audit_performance`) builds and
  starts the app, or uses `--base-url`, and loads each page cold on a
  throttled phone, `--samples` times: median FCP, LCP, CLS and TBT, the
  bytes by kind, the JavaScript that does not run on load, and advice
  (uncompressed text, assets cached briefly, oversized or unsized
  images, a lazy LCP image, missing title, `lang`, viewport or
  description, an `llms.txt` served as HTML). Pages over a budget are
  faults: sizes and layout shift by default, timings (FCP, LCP, TBT)
  when `--budget` sets them. It runs on the app's Playwright; no Lighthouse install.
  `lidza audit layout` and `performance` share the start-up and the
  sign-in options. (#41)
## v0.1.87 (2026-10-06)

- Responsive images in the react and svelte templates: `import hero
  from './hero.jpg?responsive'` builds 480 to 2400 pixel widths (up to
  the image's own) in AVIF, WebP and the original format, content-hashed
  in `dist/assets/` (`vite-imagetools`, which brings its encoder with
  `npm install`), and `<Picture image={hero} alt sizes priority />`
  (`src/picture.tsx`, `src/Picture.svelte`) renders the sources, the
  fallback, the intrinsic size and the loading priority. Recipe "Add a
  responsive image" (Astro's `astro:assets` for the astro template);
  apps made earlier copy three files, as it says. (#41)
- The `add-page` skill (and the guide's "Add a page") is written for the
  app's template: Svelte and Astro apps were given the React recipe
  (`src/router.tsx`, `useQuery`), and htmx apps had none; each now has
  its own (a view in `App.svelte`; a page in `src/pages/`; a view,
  `pageTemplates` entry and route in `pages.go`). `lidza update`
  refreshes the skills.
- `lidza gen llms` writes a starting `llms.txt` for visiting agents
  (the app's name as the H1, a summary to write, a link per prerendered
  page by its title) in `public/`, served at `/llms.txt` as text; the
  htmx template serves it from `static/llms.txt`. Opt-in: without it
  `/llms.txt` is a 404. (#41)
- `lidza build` stores a Brotli (`.br`) and gzip (`.gz`) copy of each
  compressible frontend file of 1 KB or more, and the binary serves the
  one `Accept-Encoding` admits (quality values and exclusions honoured)
  with the original's type, `Vary: Accept-Encoding`, the copy's length
  and its own ETag; HEAD, 304 and ranges keep working (a range gets the
  uncompressed file). Pages built per request (`Head`, locales, the
  shell) are gzipped as they go out and carry an ETag, so an
  unchanged page revalidates with a 304. API responses are unchanged.
  (#41)
## v0.1.86 (2026-10-06)

- `lidza audit layout` lists the containers that scroll on their own
  (a wide table in its wrapper: selector, sizes, range), which the
  document's overflow never showed; they are not faults. `--stability
  6s` scrolls them, runs `--trigger` (a refresh) or only waits, and
  faults a container a re-render reset or that lost the focus inside
  it, with the nodes it replaced and the layout shift; `--allow` or
  `data-audit-follow` exempts one that moves on purpose. `--base-url`
  audits an app already running, with no `lidza.json` frontend needed
  (only `@playwright/test`), signed in with `--storage-state` or a
  `--login` module instead of a throwaway registration. A hash route
  reports `navigation: "same-document"` instead of status 0. The MCP
  tool takes the same options. (#42)
- The Līdza wordmark: Inter Bold, −1px at 26px, `#eee7e3` on `#241821`
  and `#241821` on `#f6f2ed`; outlined SVGs and the `lī` icon in
  `docs/brand/`, the spec in `docs/brand.md`. The admin sidebar shows it
  beside the version.

## v0.1.85 (2026-10-06)

- `SECURITY_CONTACT` serves `/.well-known/security.txt` (RFC 9116):
  the contacts (an email becomes `mailto:`; `https://` and `tel:` URLs
  as they are), `SECURITY_POLICY` as `Policy`, `Canonical` when
  `APP_URL` is `https://`, and an `Expires` always half a year ahead.
  A contact that is not an address stops the start with the setting
  named. Unset, the build's own `.well-known/` files are served (they
  were refused with the other dot directories).
- A built frontend answers a missing file with 404 instead of the app
  shell: anything under `assets/` (a stale hashed chunk after a deploy
  now fails as a 404, not as HTML parsed as JavaScript), `.well-known/`,
  or a name with a file's extension (`/robots.txt`, `/llms.txt`,
  `/favicon.ico`). Routes with a dot (`/u/jane.doe`) still get the
  shell.
- The HSTS default reads `APP_URL` as the packs do (`.env` files and
  credentials too), not the process environment alone.

## v0.1.84 (2026-10-06)

- An app whose `APP_URL` is `https://` sends `Strict-Transport-Security:
  max-age=31536000` outside `lidza dev` (it never sent one: the option
  existed but nothing turned it on). `App.HSTS` sets the value:
  `middleware.HSTSSubdomains` for every subdomain, `middleware.NoHSTS`
  for none.

## v0.1.83 (2026-10-06)

- `lidza audit layout` is an MCP tool, `lidza_audit_layout` (viewport,
  theme, routes, max_scroll), so an agent checks its own layout changes;
  v0.1.82 shipped the command without it. With `--json` the build and
  the app write to stderr and stdout is the report alone.

## v0.1.82 (2026-10-06)

- `lidza audit layout` (issue #38) builds and starts the app on the test
  database, visits every page the frontend build prerenders plus
  `--routes`, signed in as a throwaway user when the auth pack runs, at
  each `--viewport` (1440x900 and 390x844 by default) and `--theme`
  (light, dark), and reports what scrolls: sideways is a fault, with the
  elements past the edge named; down is a fault past `--max-scroll`
  pixels (`0` for an app whose design says no page scrolls; `-1`, the
  default, only reports). Non-zero exit on a fault; `--json` for a
  report. The react, svelte and astro templates gain `e2e/layout.ts`
  (`expectNoSidewaysScroll`, `expectFitsViewport`, `overflow`) and a home
  spec that checks a phone's width. `lidza test --e2e` and the audit
  share `startTestApp`.

- Lists with search, filters, a date range, sorting and pages (issue
  #37). `pkg/list`: `list.Read(req, list.Options{Sorts, Desc, Filters})`
  reads `limit` (50, at most 200), `offset`, `q`, `since`, `until`,
  `sort`, `order` and the filters, a 422 by parameter for anything else.
  `lidza gen resource` uses it: the list query searches the model's text
  fields (`position`, so a `%` is a plain character), filters on its
  enums, booleans and references, bounds its time (`createdAt` first),
  sorts by its plain fields (newest first by default) and pages, and the
  count query takes the same conditions; checked against Postgres. The
  react template gains `src/list.tsx`: `useListState` and `listQuery`
  keep the state in the address and send it, `ListToolbar`,
  `FilterSelect`, `SortHead` and `Pager` draw it, `pageRows` pages a list
  already in the browser. Recipe "Add a paginated, filterable list".
  The routes an older `gen resource` wrote keep working; regenerate one
  (`--force`) to get the new list.

## v0.1.81 (2026-10-06)

- Git worktrees get their own databases and setup (issue #35): `lidza
  install` in a linked worktree copies `.env` and `config/master.key`
  from the main checkout, links `node_modules` when `package-lock.json`
  is the same, and writes the worktree's databases
  (`<app>_<worktree>_dev`, `_test`) into `.env.local` and
  `.env.test.local`; `lidza test` writes the test one by itself.
  `LIDZA_DB_SUFFIX` names any checkout's databases apart. The settings
  files gain `.env.local` and `.env.<mode>.local` (`env.Files`): never
  committed, over the committed ones.
- Merges of parallel branches stop conflicting in the mechanical files
  (issue #36): `.gitattributes` (written by `lidza new` and `lidza gen`)
  merges `docs/decisions.md` and `CHANGELOG.md` with git's union driver,
  keeping both branches' entries, and `db/schema.lock.json` with `lidza
  gen --merge-lock`, which `lidza gen` registers in each clone's git
  configuration: model by model, line numbers ignored (an edit higher up
  moved them in every entry, the source of a thousand conflict hunks);
  two different changes to one model still stop the merge.
  `schema.MergeLocks` does it.

- New migrations are named by the UTC time they were written
  (`20261006140512_create_post`), always after the newest one there, so
  two branches that each change the schema no longer pick the same
  number and both apply after the merge (issue #33). Migrations of older
  releases keep their numbers (`0105_x`) and sort before every new one.
  `schema.NextStamp` names them; `schema.Clock` sets the time in tests.
- `lidza db new "backfill post slugs"` (MCP `lidza_db_new`) writes a
  hand-written migration for a step the schema cannot say: a data
  backfill, a hand-tuned index. It is named after the newest migration
  and `lidza gen` never touches it, so the SQL no longer gets appended to
  a generated file and lost in the next merge.

- The test guard of `lidza verify` tells a copy update from a weakened
  test (issue #40): an assertion replaced by one of the same shape whose
  string or regex literals changed (`'Work in this client'` to `'Show
  only this client'`) passes, and the verify report lists each, old and
  new; an assertion whose matcher becomes a loose one (`toBe` to
  `toBeTruthy`, `toBeDefined`, `assert.Equal` to `assert.NotNil`,
  `NotEmpty`) on the same subject is refused even though one assertion
  replaces another. Removed tests, removed assertions, skip and only are
  refused as before.

- Tests never see the app's secrets (issue #34): `lidza test`, the
  browser suite and `lidza verify` start the test processes without
  `LIDZA_MASTER_KEY`, without any variable named like one of the app's
  credentials, and with `LIDZA_MASTER_KEY_OFF=1`, which keeps
  `config/master.key` unread; a test that needs a key sets one itself.
  An agent environment with the production key no longer seals real
  values into the test database, and the hook needs no bypass.
- A browser whose session the server no longer knows (a reset
  database, a session ended elsewhere) is signed out, not stuck (issue
  #39): `auth.Optional()` routes, the session route among them, clear
  the stale cookies and serve the visitor signed out, `{"user": null}`,
  where they answered 401 and the page spun forever; `auth.Require()`
  routes still answer 401 and clear them too; a bad bearer token is
  still a 401.
- `lidza update` stops when the files it rewrites (`go.mod`, `go.sum`,
  the Dockerfile, the schema, generated and agent files) have
  uncommitted changes, naming them and the `git stash` sequence (issue
  #32); `--commit` commits the update through the hook; otherwise it
  ends with the commit command. `--allow-dirty` updates anyway.
- `lidza test` says a failed test-database migration plainly: "FAILED,
  no test ran", with `lidza test --fresh`, which drops and recreates the
  test database (only a local one whose name ends in `_test`).
  `db.DropTestDatabase` does it.

## v0.1.80 (2026-10-06)

Breaking: a `date` field in `schema.lidza` is a `civil.Date` in Go
(`github.com/agim/lidza/pkg/civil`), not a `time.Time`, in `schema/` and,
through an override `lidza gen` writes into `sqlc.yaml`, in
`db/queries/gen`. Code that used it as a `time.Time` converts:
`civil.DateOf(t)` from a time, `d.In(loc)` for the start of the day in a
zone, `d.String()` for `"2026-10-06"`. `go build ./...` after `lidza
update` names each place. A required `date` field now fails validation
when empty.

- Calendar days are days (a bug every app with a `date` field had): the
  API took only full timestamps, so `"2026-10-06"`, what a date input
  sends and what the OpenAPI document declared, was refused; and it sent
  `"2026-10-06T00:00:00Z"`, which a browser west of UTC shows as the day
  before. A `date` is now `"2026-10-06"` both ways (an old timestamp is
  still read, by its date as written) and a Postgres `date` through pgx.
- `localtime` (in API types) is a date and time as typed, with no zone:
  `"2026-10-06T10:30"`, Go `civil.DateTime`.
  `i18n.From(ctx).At(ctx, value)` makes it the instant in the request's
  zone; a time a daylight-saving change skips moves past the change
  (and says so), one it repeats is the first of the two.
- `@timezone` validates an IANA zone name on a string field, on the
  server (`validate.Timezone`) and in `validators.ts`, for an app that
  stores a user's zone; `validators.ts` also checks a `date` field.
- The `i18n` pack: `Today(ctx)` in the request's zone, `Relative(ctx, t)`
  ("3 hours ago", "in 2 days", with catalog keys `_relative.*` for other
  languages). The zone database is embedded (`time/tzdata`) in the
  `i18n` and `jobs` packs and `pkg/validate`, so a zone loads on any
  host and in the minimal image instead of falling back to UTC.
- `src/datetime.ts` in the react, svelte and astro templates:
  `formatDate`, `formatTime`, `formatDateTime`, `formatRelative` in the
  page's language and the visitor's zone (or `setTimeZone(user.zone)`),
  `toLocalInput` for a datetime-local input, `today()`. The generated
  client types document each date and time field.
- Recipe "Dates and time zones".

## v0.1.79 (2026-10-05)

- `lidza update` pulls the app's branch first when it is behind its
  upstream and the pull cannot go wrong: nothing uncommitted in tracked
  files and no local commit the upstream lacks, so it is a fast-forward
  (`git merge --ff-only`) with no merge and no conflict. Uncommitted
  changes or a diverged branch stop the update untouched, saying what to
  run. The pull comes before the framework version is chosen, so a
  teammate's `go.mod` on a newer release is followed. `--no-pull` stops
  instead of pulling (the previous behavior); `--allow-behind` still
  updates without pulling.

## v0.1.78 (2026-10-05)

- `lidza update` never downgrades (issue #31): with the newest tag older
  than the CLI or the app's module (a release commit not tagged yet), it
  keeps the newer version and says so; `--to` still names any release.
- `lidza update --to <commit>` (a hash, or `master`) takes a release
  that is not tagged yet: the CLI, the app's module and the Dockerfile
  move to the commit's pseudo-version, read from the repository rather
  than the proxy. `scripts/release.sh` with `RELEASE_TAG=ci` prints that
  command, and how a session with tag rights tags the release.

## v0.1.77 (2026-10-05)

- `lidza update` refuses a branch that is behind its upstream (after a
  `git fetch`), before it touches the project: regenerating from a stale
  schema wrote migrations whose numbers the pull then brought too, and
  the pull refused over the updated `go.mod`, `go.sum` and `Dockerfile`.
  `git pull` first; `--allow-behind` updates anyway.
- `lidza check` reports two migrations in `db/migrations` that share a
  number as an error (L019), so `lidza verify` and the pre-commit hook
  stop it, with how to renumber the one generated on a stale checkout.
- `lidza dev` no longer starts the app when a migration that drops data
  is held: the migrations after it waited too, and the app started on a
  schema its code did not match (a "column does not exist" at start). It
  stops with the fix, `lidza install --migrate`.
- `lidza gen deploy` (and so `lidza update`) says a deployment file that
  differs from its template keeps the app's changes, and that `--force`
  would discard them, instead of suggesting `--force`.

## v0.1.76 (2026-10-05)

- `lidza dev`: a page reloaded in the browser no longer fails under an
  app's Content-Security-Policy (React Refresh's "can't detect preamble").
  The dev proxy fetched the page conditionally, the frontend dev server
  answered 304, and the browser kept its cached page under a policy that
  lacked the hash of the page's inline script. Pages now always come
  whole through the proxy.

## v0.1.75 (2026-10-04)

- The framework block of `AGENTS.md` names the app's own `routes.go`,
  `packs.go` and `tools.go` where the app keeps them: under `appDir`
  when `lidza.json` sets one (`app/routes.go`), at the root otherwise.
  The block also says that the framework writes it and that the app's
  own instructions go below it.

- CI runs once per release (on the tag), for outside pull requests and
  by hand; no longer on every push to master, which ran the same release
  commit three times. Local checks are the gate before a push.

## v0.1.74 (2026-10-04)

- The agent files are a pre-commit requirement. `lidza verify` (the
  pre-commit hook) gains the step "agent files current": the framework
  block of `AGENTS.md` names the release that rendered it
  (`<!-- lidza:framework v0.1.74 -->`); while that is the CLI's release
  the step passes at once, otherwise it refreshes `AGENTS.md`, the guide
  and the MCP configurations and the commit waits until they are staged.
  The first commit after an update so records the new release even when
  nothing else changed. A CLI built from source, and an app whose
  `go.mod` points the framework at a local checkout, record nothing.
- App tools say what they do to the data: `lidza.Tool` gains `ReadOnly`
  and `Destructive`, sent to the MCP client as hints through the app's
  `/mcp` and `lidza mcp` (as `app_<name>`); a tool marked neither keeps
  the protocol's default (it may destroy, so the client asks).
- `scripts/release.sh` runs `go vet` and `staticcheck` before tagging:
  v0.1.73 was tagged with an unused constant that failed CI's
  staticcheck step (fixed here).

## v0.1.73 (2026-10-04)

- MCP tool hints are right: the read-only tools (`lidza_api`,
  `lidza_snippet`, `lidza_routes`, `lidza_logs`, the pack readers...)
  say so, and only `lidza_db_migrate`, `lidza_db_rollback` and
  `lidza_credentials_set` are destructive; before, 20 tools without a
  hint counted as destructive, so clients asked before each call.
  `TestToolHints` fails for a new tool without one.
- `lidza_api` answers a package larger than about 6000 tokens with its
  signatures (`apidoc.Source.Index`), and the docs of what the agent then
  names with a filter: the auth pack went from 54,000 characters to
  9,400. Tool replies in JSON are compact (a third fewer tokens:
  `lidza_context` 30,000 to 18,000 characters).
- Codex gets the MCP server: `.codex/config.toml` (`[mcp_servers.lidza]`,
  read once the project is trusted) is written by `lidza new`, and by
  `lidza gen` and `lidza update` for an app without it.
- The framework's guidance in an app's `AGENTS.md` follows the release:
  it sits between `<!-- lidza:framework -->` markers, rendered again on
  every `lidza gen` and `lidza update`. Before, only a few lines were
  refreshed, so older apps kept stale guidance (the Gemini commands
  directory, an old pack list, no rule against weakening tests). An app
  from before the markers has its framework bullets replaced once; its
  own bullets, working agreements and team notes stay.
- An app's `docs/lidza-guide.md` follows the release whole, not only its
  Recipes section: `lidza gen` and `lidza update` render it again and
  keep the app's own "App recipes" section. An app created before the
  Admin pages, Settings files, Security headers and Secrets sections
  gets them; the reference app's guide had drifted by 500 lines.

## v0.1.72 (2026-10-04)

- Roles and permissions per team (`auth.Roles`, issue #28). The app maps
  its roles to permissions in code (`"admin": {"*"}`, `"editor":
  {"posts.*"}`); memberships are rows in `auth_member` per scope (a team,
  a workspace, `auth.AppWide` for the whole app). `Roles.Require(perm,
  scope)` guards a route (401 signed out, 403 without the permission,
  500 when the check cannot run, never through); `Check` and `Can` serve
  handlers and jobs; `Grant`, `Revoke`, `RevokeAll`, `Of`, `Scopes` and a
  paginated `Members` manage them. Every check reads the database, so a
  revoked role or a deleted account (its memberships deleted with it) is
  refused on its next request with its session still valid; a role the
  map no longer names grants nothing. `lidza gen` adds the `AuthMember`
  model to an app with the auth pack; then `lidza db migrate`.
- The audit pack (`lidza pack add audit`, issue #28): `audit.Record` and
  `RecordTx` store who did what to which resource, in which scope, and
  the outcome, in `audit_event`, synchronously (a failed write is the
  caller's error). The actor is the signed-in user, or `audit.System(ctx,
  name)` for jobs, never the request's word. Metadata is at most 20 short
  strings; secret-named keys and secret-shaped values (API keys, tokens,
  database URLs with a password) are stored as `[redacted]`. `List`
  filters by actor, action, resource, scope, outcome and time, newest
  first, with an opaque cursor. `AUDIT_RETENTION` (a year) prunes at
  start and daily. With the admin pages, every admin form and download is
  recorded too. Recipes "Roles and permissions" and "Record an audit
  event".
- `pkg/secrets` recognises provider secrets in a string: rule L010 and
  the audit pack share it.

## v0.1.71 (2026-10-04)

- The auth pack's connection routes (`/api/v1/auth/connect/{provider}/...`,
  `/api/v1/auth/connections`) are mounted whenever connectors come from
  the environment, so one configured after boot (the admin settings,
  then `Reconfigure`) works without a restart; a provider not configured
  answers 404. A fixed empty `Options.Connectors` still mounts none.
- Reconfiguring the mail, LLM and storage packs while they work is
  race-free. Mail keeps its configuration, provider and templates in one
  snapshot swapped whole: a send or a queued delivery uses one from start
  to end, concurrent `Reconfigure` calls run one at a time, and a reload
  that fails (an unknown provider, a broken template) keeps the previous
  one. LLM chats and embeddings, and storage operations, read their
  configuration and provider together under the lock, so a storage key
  is never prefixed by one configuration and sent to another's
  provider.

## v0.1.70 (2026-10-04)

- The generated Dockerfile builds with the app's own versions: the
  framework release its `go.mod` pins (a versioned replace applied) for
  `go install .../cmd/lidza`, and its Go version (the newer of the `go`
  and `toolchain` lines) for the builder image, not the CLI's (an
  untagged CLI wrote `latest`). An app with Rust packs gets the Rust
  toolchain installed instead of commented lines. `lidza gen deploy`
  names a `go.mod` replace that points the framework at a local
  checkout, which a container build cannot reach. `scaffold.AppVersions`
  reads the pins.
- `credentials.Write` (and so `Set`, `Unset`, `lidza credentials set`, the
  admin settings' file store) replaces the sealed file atomically: a
  crash or a concurrent reader no longer sees a partial file.

## v0.1.69 (2026-10-04)

- `lidza dev` no longer shows a blank page in an app with its own
  Content-Security-Policy (`App.CSP`): the dev proxy hashes the inline
  scripts of the pages it passes on into the policy, as built pages
  already were, so the frontend dev server's inline module (React
  Refresh's preamble) runs. `TestProxyHashesInlineScripts` checks it.

## v0.1.68 (2026-10-04)

- `lidza install` is the one command after cloning and after every pull
  (`lidza setup` is its former name and still works): it adds to `.env`
  what packs enabled since need, creates and migrates the databases,
  installs missing frontend packages. `lidza update` runs it with the new
  CLI after moving the framework, so pending migrations are applied
  instead of named. A migration that drops data (`-- review: data loss`)
  is held on a development database that has data, until `lidza install
  --migrate` (or `lidza update --migrate`); a fresh database and the test
  database run everything. `lidza dev` does the `.env`, migration and
  package part on start, so `git pull && lidza dev` works.
  `db.MigrateUntil` and `db.HoldDataLoss` are the migration runner with
  that hold.

## v0.1.67 (2026-10-04)

- `lidza setup` on an existing `.env` adds every setting an enabled
  official pack writes into `.env.example` and no layer sets, not only
  `DATABASE_URL`, `AUTH_SECRET` and `MAIL_FROM`: a cache pack enabled
  since stopped `lidza dev` at "CACHE_URL is required". `CACHE_URL` is
  the Valkey or Redis on 127.0.0.1:6379 when one answers, else `memory`,
  for a new `.env` too.

## v0.1.66 (2026-10-04)

- `lidza db migrate`, `rollback` and `status` without a `DATABASE_URL`
  say where it is read from and that `lidza setup` adds it and creates
  the database, instead of a bare "env: DATABASE_URL is required".

## v0.1.65 (2026-10-04)

- After a pull that enabled packs or added frontend packages (another
  session's, a teammate's), `lidza dev` failed: `npm install` ran only
  when `node_modules` was missing, and `lidza setup` left an existing
  `.env` alone, so a pack enabled since had no `DATABASE_URL`. `lidza
  dev`, `setup`, `test` and `build` now install when a `package.json`
  dependency is not in `node_modules`, naming them; `lidza setup` adds
  to an existing `.env` the `DATABASE_URL`, `AUTH_SECRET` or `MAIL_FROM`
  an enabled pack needs and no layer sets, and leaves the rest. The db
  pack's start error says `lidza setup` adds the address.

## v0.1.64 (2026-10-04)

- The settings Save bar now really covers a secret field's Show button on
  a phone: z-index 20, above Tabler's `.input-group-text` (10, honoured on
  a flex item); v0.1.63's 6 was not enough.

## v0.1.63 (2026-10-04)

- The settings pages' sticky Save bar covers the fields scrolling under
  it on a phone: a secret field's Show button drew over it (z-index 6, above
  an input group's controls). `TestSaveBarAboveInputs` checks it.

## v0.1.62 (2026-10-04)

- Admin Settings and pack settings pages no longer scroll sideways on a
  phone: their grid's gutter is 1rem below the lg breakpoint (it was
  1.5rem, 4px wider than the page's 8px mobile padding).
  `TestRowGuttersFitPhones` keeps every admin template's rows within it.

## v0.1.61 (2026-10-04)

- External accounts (issue #23): a signed-in user connects an account of
  another service so the server calls its API as that user, apart from
  sign-in. `AUTH_CONNECT=github` with `AUTH_CONNECT_GITHUB_CLIENT_ID`
  and `_CLIENT_SECRET` (`_SCOPES`; by default `repo admin:repo_hook`,
  repositories with private ones and their webhooks), or
  `auth.Options.Connectors` with `auth.GitHubConnect` and
  `auth.OAuth2Connect` for any OAuth 2.0 provider. `auth.Mount` then
  serves `GET /api/v1/auth/connect/{provider}/start` and `/callback`
  (signed-in users only; the state a one-time token bound to the user,
  a cookie bound to the browser, ten minutes, PKCE), `GET
  /api/v1/auth/connections` (no token in it) and `DELETE
  /api/v1/auth/connections/{provider}` (revoked at the provider, then
  forgotten). A grant missing a requested scope is refused and
  withdrawn. The server calls the API with `auth.From(ctx).Connection(ctx,
  owner, "github")`: `Client()` sends the token and renews an expiring
  one (8 renewals at once per node, 15 seconds each, concurrent callers
  sharing one); a refused renewal is `auth.ErrReconnect` and the
  connection lists with `reconnect`. Grants are kept in `auth_connection`
  (model `AuthConnection`), the tokens sealed with the master key and
  scoped to their owner; `auth.Grant` prints, logs and marshals without
  them, and `auth.ConnectionStore` lets an app keep them its own way.
  `Options.ConnectAuthorize` may refuse a user; `OnEvent` reports
  `connected`, `connect_failed` and `disconnected`. Sign-in is
  unchanged. Existing apps: `lidza update` adds the model to
  schema.lidza (its `lidza gen`), then `lidza db migrate`. Recipe "Connect an external
  account".

## v0.1.60 (2026-10-03)

- Admin pages: `Options.OnAudit` reports every admin action for a staff
  audit log: each form sent on any page, the pack's own (admins, users,
  settings, credentials, jobs) and the app's, with its message or
  error, and each download with its status. The form comes with secret
  values redacted (secret settings, every credential, fields named like
  a password, secret, token, key or code) and long values cut; files
  by name and size.

## v0.1.59 (2026-10-03)

- Auth: `Options.OnEvent` reports each account event the routes handle,
  for an app's security log: sign-ins and failed sign-ins (with the
  reason, and the account when the address has one), sign-outs,
  sign-ups, password changes, wrong current passwords, reset requests,
  resets, verifications and deletions, each with the request. It cannot
  refuse anything; a panic in it is logged.

## v0.1.58 (2026-10-03)

- Recipes are no longer written as Gemini CLI commands
  (`.gemini/commands/lidza/<name>.toml`, `/lidza:<name>`). Gemini CLI
  reads the skills in `.agents/skills`, as Codex does, and offers each
  as `/<name>`, so every recipe showed twice there. `lidza gen` removes
  the commands it generated (a command the developer wrote stays) and
  the directories when empty; commit the deletions.

## v0.1.57 (2026-10-03)

- One agent instructions file: `AGENTS.md` holds them, and `CLAUDE.md`
  and `GEMINI.md` are the one line `@AGENTS.md`, an import Claude Code
  and Gemini CLI expand; Codex, which has no imports, reads `AGENTS.md`
  itself. The brief's working agreements, `lidza note` and the recipe
  list write `AGENTS.md` only. `lidza gen` and `lidza update` turn an
  app's three identical copies into the file and two stubs; a
  `CLAUDE.md` or `GEMINI.md` that differs is kept, still updated, and
  named with what to do: merge what it adds into `AGENTS.md`, then make
  it the one line `@AGENTS.md`.

## v0.1.56 (2026-10-03)

- Auth: `POST /api/v1/auth/verify/resend` emails the signed-in user a new
  verification link while the address is unverified (a verified address,
  or `NoVerifyEmail`, gets 204 and no mail). The guide's "Add sign-in"
  recipe says how a page offers it.

## v0.1.55 (2026-10-03)

- Admin pages: a form posts the frame's `.Back` as `back` to return to
  the view it was sent from (the same page and query, never another
  address), with the action's message. `Page.MaxUpload` lets a page's
  forms send files (multipart, limited to that many bytes; other pages
  refuse them), and `Page.Downloads` serves GET handlers at
  `<Path>/<name>` behind the admin gate, for exports and attachments.
  The guide's "Extend the admin pages" recipe says how.

## v0.1.54 (2026-10-02)

- Breaking: mail refuses custom `Message-ID` and `Date` headers; the pack
  sets both, and a custom Message-ID made the stored provider id wrong
  for bounce and reply correlation. Remove them from `Message.Headers`.
- Mail no longer sends a message twice: the queued job skips a row
  already marked sent (a stale claim taken over, a retry after the
  provider accepted it), and SMTP counts a message as sent once the
  server accepts DATA, whatever QUIT then does. `Deliver` called
  directly still resends.
- The CLI version guard treats a CLI built from source (a Go
  pseudo-version) as development, as the v0.1.47 notes said, so it no
  longer refuses `lidza gen`, `check`, `test` and `verify` against an
  app pinned to a release.

## v0.1.53 (2026-10-01)

- Mail supports bounded Reply-To address lists and inline byte attachments with
  independent filenames and content IDs. Keep MIME related resources inside
  the HTML alternative; preserve IDs, reply lists and headers in the outbox
  and retries. Mailgun uses its MIME endpoint for inline resources; SendGrid,
  Postmark and Resend use their documented attachment fields.
- Reject inline resources without HTML, invalid/duplicate content IDs and
  ambiguous custom header names differing only by case. Existing single
  Reply-To and ordinary attachment messages retain their wire formats.
- Cover all providers and SMTP with offline transport/MIME tests and real
  database-backed queued retry tests. Update the email recipe for all agents.

## v0.1.52 (2026-10-01)

- Encode empty attachment data as an empty base64 string instead of JSON
  null, matching the HTTP providers' content field contracts. Cover
  SendGrid, Postmark and Resend with local request regressions.

## v0.1.51 (2026-10-01)

- Breaking: reject duplicate recipients, control characters and reserved
  address/subject/MIME custom headers. Use `To`, `Cc`, `Bcc`, `From`,
  `ReplyTo`, `Subject` and attachment fields instead of overriding headers.
- Mail accepts a To address list, Cc/Bcc and byte attachments across
  Mailgun, SendGrid, Postmark, Resend and SMTP; queued messages and retries
  preserve them. Existing outbox rows with null new columns still deliver.
  `lidza update --migrate` adds the nullable outbox columns.
- Bound recipient counts and attachment count/total bytes with configurable
  defaults of 50 recipients, 10 files and 10 MiB. Validate filenames and
  content types before storing or contacting a provider.
- SMTP sends multipart attachments with hidden Bcc recipients, UTF-8 subjects
  and random message IDs. The whole exchange respects cancellation and
  `MAIL_SMTP_TIMEOUT` (30 seconds by default), including TLS and stalled peers.
- Record invalid outbox retries as failed attempts for operator visibility.
  Update the mail API and all three agents' generated email recipes.

## v0.1.50 (2026-10-01)

- Create the framework CI database when Postgres starts. Database-backed
  tests now run against the configured database; the transactional mail
  regression fails explicitly when a configured database is unavailable.

## v0.1.49 (2026-10-01)

- Mail `SendTx` stores the outbox row and delivery job in the caller's
  database transaction, so application writes and queued mail commit or
  roll back together. It requires the db and jobs packs.
- Queued `Send` now commits its outbox row and job atomically; a queue
  failure no longer leaves an orphaned outbox row. Synchronous delivery
  without jobs and direct delivery without db keep their existing behavior.
- Document transaction ownership and delivery retries in the mail API and
  all three agents' generated Send an email recipes.

## v0.1.48 (2026-10-01)

- Document application package placement under `internal/`, keeping models,
  handlers and generated contracts at their existing paths. Ship the Organize
  application packages recipe as MCP guidance and all three agents' recipes.
- API discovery lists and renders an app's own internal packages through CLI
  and MCP, while keeping framework internals outside its app-facing listing.
- Keep the framework's Claude Code, Codex and Gemini instructions identical;
  generated and refreshed apps receive the shared-guidance rule together.

## v0.1.47 (2026-10-01)

- Admin sidebars cover the full page while their navigation stays within the
  viewport. Long menus reveal the active page without moving page content;
  expanded mobile menus scroll within the available screen height.

- Generation refuses a released CLI that differs from the app's framework
  module before rewriting pack schemas, and shows how to install the
  matching CLI. Explicit local replacements and development builds remain
  supported. This prevents an old CLI from silently removing newer pack
  fields when running gen, setup, test, check or verify.

## v0.1.46 (2026-10-01)

- Refresh the reference app's generated mail recipe skills to match the guide;
  reference-app verification no longer reports unstaged generated recipes.

## v0.1.45 (2026-10-01)

- Mail outbox delivery preserves each message's sender, Reply-To and custom
  headers, including background delivery and retries. Previously the outbox
  dropped them. `lidza update --migrate` adds nullable fields to the mail
  schema; old queued rows use the configured sender.

## v0.1.44 (2026-09-30)

- `lidza.json` `"appDir"`: the app's package (`routes.go`, `start.go`,
  `tools.go`, the generated `packs.go`) can live in a directory, `app/`,
  instead of the root's package main, so it can be imported and the
  app's tests can live in `tests/`. `lidza gen` writes `packs.go` there
  (in that package), `lidza gen resource` registers in its `routes.go`,
  `lidza mcp` reads its `tools.go` and `lidza verify` checks its
  `packs.go`. Unset, nothing changes. The guide's Layout section has the
  steps to move an app.

## v0.1.43 (2026-09-29)

- `App.TLSHosts`: approve hostnames beyond `LIDZA_TLS_DOMAINS` while the
  app runs (a customer's own domain), `func(ctx, host) error`, nil
  approves, with the services in `ctx`. One policy decides in the TLS
  handshake, the ACME challenges (HTTP-01 on :80 and TLS-ALPN, whose
  challenge certificates autocert served without its policy) and before
  every certificate order: the ACME client's transport refuses an order
  naming a host the policy refuses, so a host the app stops approving is
  not renewed (autocert renews without asking its policy again). The
  verdict is cached per node, an approval 5 minutes and a refusal 1
  minute, at most 10,000 hosts. Approvals and refusals are logged
  (refusals at most 20 a minute); the admin overview gets a
  Certificates card for the node: the domains, the approved hosts with
  their expiry, the latest refusals (`lidza.TLSReporter`).

## v0.1.42 (2026-09-29)

- `lidza gen resource` and rule L018: a field named `userId` makes a
  model owned only with `@ref(User)` or `@ref(AuthUser)`; a bare
  `userId` (a membership table's) no longer does. `ownerId` still does.
- A new model attribute `@shared` (`lidza gen resource --shared`, MCP
  `shared`): rows every signed-in user shares, such as a team's
  projects or a membership table. Routes behind sign-in, queries not
  scoped, L018 silent, even with an owner-like field. `@public` stays
  "open to visitors"; the two exclude each other.

## v0.1.41 (2026-09-29)

- Breaking: `lidza verify`, and so the pre-commit hook, refuses a
  commit whose staged changes weaken the tests: a deleted test file
  (`*_test.go`, `*.spec.ts`, `*.test.ts(x)`), an added `t.Skip`,
  `t.Skipf`, `t.SkipNow`, `test.skip`, `it.skip`, `describe.skip`,
  `.only` or `.fixme`, or a test file that loses more assertions
  (`t.Error`, `t.Fatal`, `expect(`, `assert.`) than it gains. The new
  step "tests not weakened" compares the index with `HEAD` (skipped on
  the first commit) and names each file and line. Confirm a deliberate
  change with `LIDZA_ALLOW_TEST_CHANGES=1 git commit ...` or
  `lidza verify --allow-test-changes`; one skip with a stated reason
  passes with a `// lidza:allow-skip <reason>` comment on its line or
  the line above. The agent files and the guide say an agent never
  weakens a test to make it pass, and tells the developer when a test
  is wrong.
- Breaking: `lidza db migrate` and `lidza db rollback` refuse a
  `DATABASE_URL` on another host (not a Unix socket, `localhost` or a
  loopback address) unless `--production` is given; a deploy step that
  migrates a remote database adds the flag. `lidza db status`, `lidza
  test` and `DB_MIGRATE=true` are unchanged. The MCP tools never pass
  the flag. The command tools now carry MCP annotations:
  `lidza_db_migrate` and `lidza_db_rollback` are destructive (a client
  asks first), `lidza_db_status` and `lidza_doctor` read-only, the others
  additive; before, every tool had mcp-go's default, destructive.
- Breaking: `realtime.Handler()` without `realtime.Authorize` now refuses
  every topic (the connection opens, nothing is subscribed), and so does
  mounting the `Hub` itself. Pass `realtime.Authorize(fn)` deciding per
  topic, or `realtime.Authorize(realtime.AllowAll)` for the old
  behaviour. Publishing from the server is unchanged.
- Breaking: an app that sets no `App.CSP` now sends a strict
  Content-Security-Policy outside dev mode, `middleware.DefaultCSP`:
  `default-src 'self'; script-src 'self'; style-src 'self'; img-src
  'self' data: blob:; font-src 'self'; connect-src 'self'; object-src
  'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'`.
  `lidza dev` still sends none. Pages served from the build get the
  hashes of their own inline scripts and styles (the router's hydration
  payload) added to it; JSON-LD from `Head` needs none. An app that
  loads scripts, images, fonts or API calls from another origin extends
  it: `CSP: middleware.AddCSP(middleware.DefaultCSP, "script-src",
  "https://js.example.com")`, one call per directive (appending
  `"; script-src ..."` does not work: browsers keep the first). Inline
  `<script>` or `style=` in hand-written HTML moves to a file.
  `middleware.NoCSP` sends no policy.
- New apps' CI runs govulncheck and, with a frontend,
  `npm audit --omit=dev --audit-level=high`; new apps get
  `.github/dependabot.yml` (Go modules, npm with a frontend, the
  workflow's actions; weekly, minor and patch grouped; the framework
  left to `lidza update`). An existing app can copy both from a new one
  (`lidza new demo` in a scratch directory).
- Verified inbound webhooks: `pkg/webhook`. `webhook.Stripe("NAME",
  h)`, `webhook.Mailgun("NAME", h)` (JSON events and form posts),
  `webhook.HMAC("NAME", header, h)` (an HMAC-SHA256 of the body, hex
  or base64, after a `Prefix` such as `sha256=`), `webhook.Token` and
  `webhook.TokenField` (a shared token in a header or a JSON field)
  are http.Handlers for a route. The signature is checked on the raw
  body in constant time before anything decodes it; a signed timestamp
  more than 5 minutes off is refused; the body is capped at 1 MB and
  the handler has 10 seconds. The secret is read by name through the
  settings and credentials (`dev.NAME` / `production.NAME`); without
  it every delivery is refused with 503 and a log line naming it. Each
  delivery id (event id, token, `IDHeader`, or an `ID` func) is
  handled once: a repeat replies 200 without the handler, a failed
  handler releases the id for the retry. Ids live in the
  `webhook_delivery` table when the db pack runs (created on first
  use, 30 days, cleaned in bounded batches); dev and test fall back to
  a bounded map, production without the db pack refuses unless
  `webhook.WithStore` is given. `StripeSignature`, `MailgunSignature`
  and `HMACSignature` sign deliveries for tests. New recipe "Receive a
  webhook"; `lidza api` lists the package.
- The htmx template's time zone script is a file
  (`static/timezone.js`) and htmx's indicator styles live in
  `static/app.css`, so its pages hold under the default policy; the
  astro template writes styles and scripts as files instead of inlining
  them into the pages.
- install.sh in containers (cloud agents, CI images): with Go already
  installed, `lidza` landed in Go's bin directory, which nothing put on
  PATH, and the installer failed right after installing it; that
  directory is now on PATH and in `~/.lidza/env` whoever installed Go.
  `go install` runs with `GOTOOLCHAIN=auto`, so an image's older Go
  fetches the one the framework needs. `--services` refreshes apt's
  package lists first; a fresh container has none, and Valkey was not
  found. Tested as root in a container without systemd: Postgres and
  Valkey installed and started.
- Rule L010 reads the frontend source too (`src/`, generated files,
  `node_modules` and `dist` skipped): a key there ships to every
  browser. New shapes: Stripe secret and restricted keys (live and
  test; publishable `pk_` keys are public and pass), Stripe webhook
  secrets, JSON Web Tokens, and Postgres, MySQL and Redis URLs with a
  password in them (placeholders such as `user:password@` and
  `%s`/`${...}` interpolations pass).
- Rule L016: a call whose error is dropped, as a statement or assigned
  to `_`, type-checked. Deferred calls, a `Close` before a `return`,
  `fmt.Print*` and `fmt.Fprint*` to the terminal, and writes to a
  `bytes.Buffer`, a `strings.Builder` or a hash are exempt. A warning:
  `--strict` (CI, `lidza verify`) fails on it. The reference app logs a
  download cut short instead of dropping `io.Copy`'s error, and the
  `htmx` template checks `fs.Sub`'s.
- Rule L017: a run of at least 8 statements and 80 tokens that repeats
  another in the app, the function's own names and every literal
  aside (field, method and function names count, so resources of the
  same shape over different queries are not copies). Reported once at
  the copy, pointing at the first; `// lidza:ignore L017` above a
  function exempts it.
- `lidza gen resource` writes signed-in, owned resources by default.
  The routes are registered on a group behind `auth.Require()`; without
  the auth pack the generator says to add it or pass `--public`. A
  model with an owner field (the first of `ownerId`, `userId`, a field
  with `@ref(User)` or `@ref(AuthUser)`; `uuid` or `string`, required)
  is scoped to the signed-in user: list, count, get, update and delete
  filter by the owner column, create sets it from
  `auth.CurrentUser(ctx).ID`, the `Create` and `Update` types leave it
  out, and another user's row is a 404. `--public` (MCP: `public`)
  marks the model with the new schema attribute `@public`: routes open
  to visitors, rows not scoped. Files generated earlier are untouched;
  `--force` regenerates them this way, moves a `handlers.<Model>Routes(r)`
  line behind `auth.Require()` and names Create or Update types that
  still take the owner.
- `lidza gen resource` wrote handlers that did not compile for a model
  whose `@table` differs from its name (the row type is named after the
  table), for one with a single writable field (sqlc takes the value,
  not a Params struct), and for one with none (an UPDATE with nothing to
  set). The row type follows the table, a single field is passed as is,
  and a model with nothing to change gets no update route and inserts
  DEFAULT VALUES.
- Rule L018 (warning): a query in `db/queries/*.sql` on an owned table
  that neither filters by the owner column in its WHERE nor sets it in
  an INSERT. A query meant to cross users (an admin page) takes
  `-- lidza:ignore L018` on the line before its `-- name:`.

## v0.1.40 (2026-09-29)

- `lidza setup` in a clone of an app whose credentials are sealed (a
  teammate's checkout, CI, a cloud agent) created a new master key,
  which could not open the file: every `lidza credentials set` then
  failed with "wrong master key". No key is made when the sealed file
  exists or `LIDZA_MASTER_KEY` is set; setup says where the key goes
  and carries on, as the app and its tests run without it.

## v0.1.39 (2026-09-29)

- `lidza update` on an app without the db pack checked its migrations
  and reported "DATABASE_URL is required"; it skips them now. `lidza
  setup` said it wrote DATABASE_URL, AUTH_SECRET and MAIL_FROM into
  `.env` whatever the packs; it names only the values it wrote.

## v0.1.38 (2026-09-29)

- Credentials per mode: one sealed file holds values for every mode.
  `lidza credentials set dev.STRIPE_SECRET_KEY=sk_test_...
  production.STRIPE_SECRET_KEY=sk_live_...` writes them to the file's
  `dev:` and `production:` sections; a mode reads the plain values and
  its own section, which wins. Development keeps sandbox keys and
  production the live ones, and a deploy needs only `LIDZA_MASTER_KEY`.
  `list` shows the names as written; `show NAME` what the mode reads.
- The CLI reads the app's settings as `dev` when `LIDZA_MODE` is unset
  (`.env.dev`, the credentials' `dev:` section), so `lidza setup`,
  `db`, `doctor` and the MCP server's database tools never pick up a
  production value; `lidza ship` reads production's. `lidza setup`
  migrated the development database with no mode, which read
  `.env.production`; it now uses `dev`.

## v0.1.37 (2026-09-29)

- admin: settings a pack refuses are no longer kept. The Settings page
  said "saved, but a pack refused the new settings" and left the values
  in place, so the next start failed with the admin pages out of reach;
  the previous values are now put back and the page says "not saved".
- `lidza credentials list`, `show` and `unset` include the settings saved
  from the admin pages, which the db pack keeps in the app's database
  over the file: `unset NAME` clears a saved setting that stops the app
  from starting. A pack that fails to start names the saved settings in
  its error.

## v0.1.36 (2026-09-29)

- Templates: TypeScript 6.0, the newest that `typescript-eslint` supports.
  The tsconfigs drop `baseUrl`, which TypeScript 6 deprecates and 7
  removes; `paths` resolve from the tsconfig without it. Existing apps:
  delete the `"baseUrl": "."` line when moving to TypeScript 6.
- storage: `STORAGE_PREFIX` must be a plain folder name; one with `.` or
  `..` segments is refused at start instead of letting the local
  provider write outside `STORAGE_DIR`. The local provider also refuses
  any key outside its directory, whatever the caller.
- The paging helper `PageParams` (`handlers/convert.go`, written once by
  `lidza gen resource`) parsed `limit` and `offset` as `int` and
  converted them to `int32`: `?offset=2147483648` wrapped negative and
  the query failed with a 500. It now reads them as 32-bit numbers and
  ignores larger ones. Existing apps: copy the new `PageParams` from a
  fresh `lidza gen resource`, or change `strconv.Atoi` to
  `strconv.ParseInt(..., 10, 32)` as the template does.
- router: a cookie set with `Request.SetCookie` on a request that came
  over HTTPS is sent `Secure`. auth: the OAuth state cookie is cleared
  with the same `Secure` and `SameSite` it was set with.
- Templates: the analytics session id comes from
  `crypto.getRandomValues` instead of `Math.random`.
- CI runs with a read-only `GITHUB_TOKEN`.
- The official media pack pins its crates with a `Cargo.lock`, as geo does.

## v0.1.35 (2026-09-29)

- Templates: ESLint 10 in the `react` and `astro` templates. The a11y rules
  come from `eslint-plugin-jsx-a11y-x`, the maintained fork of
  `eslint-plugin-jsx-a11y` (which stops at ESLint 9), registered under the
  original name: rule ids stay `jsx-a11y/*`. `astro` moves to
  `eslint-plugin-astro` 3. Existing apps: swap the dependency and the
  import in `eslint.config.js` as the templates do.

## v0.1.34 (2026-09-29)

- `App.Head` (`devserver.WithHead`) sets each page's head per request
  without the SSR sidecar: title, description, canonical, Open Graph and
  Twitter tags, JSON-LD, noindex and the status, for the shell,
  prerendered, sidecar and dev pages, every value escaped. New recipe
  "Set the head of a page".
- The Permissions-Policy is set per app with `App.PermissionsPolicy`;
  `middleware.AllowGeolocation` lets the app's own pages ask for
  location. The default still turns camera, microphone and location off.
- cache: `Incr(ctx, key, by, ttl)` adds to a counter atomically (Valkey,
  Redis or memory) for rate limits and quotas shared across nodes.
- admin: `theme.css` and `layout.html` come from `Options.Templates`
  first, then `admin/` on disk, so an app that embeds `admin/` keeps its
  theme when the binary runs alone; the recipe embeds the folder.
- media: `fit: "cover"` fills the requested size and crops around the
  centre. HEIC, AVIF and TIFF fail with the code `unsupported_format`
  (keep the original). An app created before copies the pack's new
  source to use cover.
- packs: a Rust capability can return `abi::Error::code("kind", "msg")`;
  Go reads the code with `engine.ErrorCode(err)`.
- schema: `decimal(p, s)` fields are Postgres `numeric(p,s)` and
  `decimal.Decimal` in Go (`pkg/decimal`: string-backed, JSON as a
  string, no float rounding, exact `Cmp`, `Rat`/`FromRat` for
  arithmetic); a string in TypeScript, Dart and Rust. `Validate` and
  `validators.ts` check the value fits the column and apply `@min`/`@max`
  exactly. `lidza gen` maps sqlc's numeric to the same type in
  `sqlc.yaml` while a model has a decimal field.
- schema: `@default(autoincrement())` on an `int` or `bigint` is an
  identity column (`GENERATED BY DEFAULT AS IDENTITY`); `lidza gen
  resource` leaves it out of inserts, `@ref` to the model takes the id's
  type, and migrations add, drop or convert identities, moving the
  sequence past existing values.
- Breaking: `Router.Group` registers its routes on the root ServeMux
  with their full patterns and wraps the group's middleware around each
  route, so the most specific pattern wins across groups: a group's
  `GET /api/v1/things/prefill` is no longer answered by the parent's
  `GET /api/v1/things/{slug}`. What changes for an app: a path under a
  group's prefix that matches no route is a 404 (405 with `Allow`)
  without the group's middleware (it was a 401 behind `auth.Require()`),
  and a group pattern outside its prefix, or one that conflicts with
  another route, panics at start instead of being silently shadowed.
- `Router.Group` prefixes take wildcards: `r.Group("/api/v1/posts/{id}")`,
  with `req.Param("id")` in its handlers; groups nest.
- Typed uploads: `router.Route` with In = `router.File` passes the raw
  body to the handler (`Body`, `ContentType`, `Name`, `Size`), bounded by
  `router.UploadLimit(n)` (32 MB by default), 413 over it. The TypeScript
  client gets `api.uploadImage({ id }, file, { onProgress })`, the Dart
  client `uploadImage(bytes, id:, contentType:, filename:)`; OpenAPI
  documents the binary body. The "Store a file" recipe and the reference
  app use it. A handler error that is an `*http.MaxBytesError` replies
  413 instead of 500.
- `lidza check` L004 reads only real import and export statements,
  `import()` and `require()`: a JSX attribute such as
  `name="from" value={...}` is no longer reported as an undeclared
  package, and an import across several lines is read.
- auth: `OnSignIn` gets the request (`SignIn.Request`) and sets cookies
  on the reply (`s.SetCookie`), sent only when the sign-in succeeds.
- auth: "remember me": `remember: false` on `authLogin` or `authRegister`
  (or `?remember=false` on a provider's start) makes the auth cookies
  session cookies, on every renewal too; absent or `true` remembers as
  before. `LoginWith(ctx, id, claims, auth.SessionOptions{SessionOnly:
  true})` does the same for an app's own login. It needs
  `auth_session.remember`: run `lidza gen` and `lidza db migrate`; until
  then remembered sign-ins keep working.
- auth: `Options.NoVerifyEmail` stops registration from sending the
  "Verify your email" message; the verify route still redeems a link the
  app sends itself.
- auth: `auth.ThrottleSignIn()` gives the sign-in route its own limit,
  `AUTH_SIGNIN_RPS` and `AUTH_SIGNIN_BURST`, falling back to
  `AUTH_LOGIN_RPS` and `AUTH_LOGIN_BURST`; `auth.Mount`'s login uses it.
- jobs: `jobs.Unique(key)` makes an enqueue idempotent: while a job of
  the kind with that key is pending or running, on any node, Enqueue
  stores nothing and returns that job's id (`jobs.Existed(&found)` says
  so). The job table gets a `uniqueKey` column with a unique index on
  kind and key, cleared when the job finishes: run `lidza gen` and
  `lidza db migrate`; tables not yet migrated keep running jobs.
- jobs: `Handle(kind, fn, jobs.Concurrency(n))` caps how many jobs of a
  kind run at once across all nodes; jobs over the cap stay pending
  while workers take other kinds.
- jobs: `jobs.DailyAt(zone, "02:00", "10:00", "18:00")` runs at several
  clock times a day in a time zone, correct across daylight-saving
  changes.
- New apps get `appMiddleware()` in `start.go`, wired as
  `App.Middleware` in the generated `main.go`: middleware around the
  whole app (rate limits, a www redirect) without editing `main.go`. An
  older app adds `Middleware: appMiddleware(),` to `main.go` and the
  function to `start.go`. The scaffold writes its Go files through gofmt.
- `lidza.json`'s `deploy.env` holds the app's production settings that
  are not secrets (`MAIL_PROVIDER`, `STORAGE_BUCKET`): `lidza ship` writes
  them into `deploy/production.env` on every run (it rewrites the file)
  and counts them as set; a name that looks like a secret there is
  refused.
- `lidza test --e2e` loads `e2e/seed.sql` into the test database before
  the app starts, when the app has one: rows the browser suite needs that
  no page creates. It runs on every run, so it is written to be rerun.
- `lidza dev`: the framework's agent files are always at
  `/_lidza/llms.txt`, `/_lidza/llms-full.txt` and `/_lidza/openapi.json`,
  and at the root only until the app serves its own there: a product's
  `/llms.txt` for crawlers wins.
- `lidza mcp`: once the CLI on disk changes (`lidza update`), every tool
  of the running server refuses with the reconnect instruction instead
  of answering from the old release and regenerating files with its
  templates, which the new CLI then rewrote.
- Tests never read the sealed credentials file (`LIDZA_MODE=test`): it
  holds the deployment's real keys, which overrode `.env.test` and
  reached real services from tests. Values saved at runtime still count;
  a test that needs a key sets it with `t.Setenv` or in `.env.test`.

## v0.1.33 (2026-09-28)

- storage: `STORAGE_PREFIX` puts every key under a folder, for a bucket
  several apps share. The app's keys never carry it: `Put`, `Get`,
  `Stat`, `Delete`, `List`, the presigned URLs and `URL` add it, and the
  objects returned have it removed. The admin Storage settings have it
  as "Folder".

## v0.1.32 (2026-09-28)

- auth: `Options.OnSignIn(ctx, auth.SignIn{Profile, Method})` runs for
  every sign-in (a password, a provider, and the one after a sign-up),
  before the session opens, for work tied to the user arriving
  (claiming invitations sent to their address); an error refuses the
  sign-in (`?error=signin` for a provider). Refreshes do not run it.

## v0.1.31 (2026-09-27)

- `lidza credentials show` without a name prints every value, decrypted;
  `show NAME` still prints one.

## v0.1.30 (2026-09-27)

- llm: embeddings can come from a provider other than the chat one:
  `EMBED_PROVIDER` (openai, google, ollama, compatible, fake, or `none`
  to turn them off), `EMBED_MODEL`, `EMBED_API_KEY` (a secret) and
  `EMBED_BASE_URL`. Unset, Embed uses the chat provider as before. With
  an Anthropic chat and no `EMBED_PROVIDER`, Embed returns an error
  naming `EMBED_PROVIDER`. `LLM_EMBED_MODEL` is still read when
  `EMBED_MODEL` is empty. Errors when nothing can embed wrap
  `llm.ErrNoEmbeddings`.
- llm: `Embeddings(ctx, llm.EmbedRequest{Texts, Label})` returns vectors,
  model and tokens and records the call in `llm_usage` under its label,
  so usage per feature covers embeddings. `Embed(ctx, texts)` is
  unchanged and records the call unlabelled.
- admin: the Language model Settings tab has an Embeddings form (same as
  chat, off, OpenAI, Google Gemini, Ollama, custom server; model, key,
  address), applied without a restart.
- `lidza ship` flags `EMBED_PROVIDER=fake`; `pack.Setting.Optional`
  marks a production setting that may be unset.
- `.env.test` gets the test providers of every enabled pack, from setup
  and, for older apps, `lidza update`: `MAIL_PROVIDER=outbox`,
  `LLM_PROVIDER=fake`, `EMBED_PROVIDER=fake`, `STORAGE_PROVIDER=local`,
  `CACHE_URL=memory`. A provider set in `.env` (which tests read too)
  no longer reaches the tests.

## v0.1.29 (2026-09-27)

- sqlc names: a query's named parameters (`sqlc.arg`, `sqlc.narg`,
  `sqlc.slice`, `@name`) get the same renames as columns, so
  `sqlc.narg('ids')` is `IDs`, not `Ids`.
- `router.ErrorCode(status, code, ...)`: an error with a code beside the
  message (`{"error", "code"}`), read as `err.code` on the TypeScript
  `ApiError` and the Dart `ApiException`. The auth pack's 403s carry
  one: `wrong_password`, `reauthenticate` (the delete route),
  `email_not_verified`, `account_disabled`.
- `lidza dev` records itself in `.lidza/dev.pid`; `lidza update` names a
  dev server still running the old CLI. A dev server whose CLI was
  replaced on disk says so and stops generating, instead of rewriting
  generated files with the old release's names.
- The framework's TypeScript stream test compiles with TypeScript 7
  (v0.1.28's CI failed on it; the released code was not affected).

## v0.1.28 (2026-09-27)

- Admin: `ADMIN_USERS` counts every layer: the environment, the sealed
  credentials file deployed with the app (`lidza admin add`) and the
  list the Users page saved in the database. Before, a saved list hid
  the file's, so an admin added with `lidza admin add` and a deploy
  never arrived in production. Removing on the Users page someone
  another layer still lists says where to remove them.
- Translated pages from the first paint (react and svelte templates):
  with more than one `locales/<lang>.json`, `npm run build` prerenders
  every page once per locale (`dist/.locales/<lang>/`, the
  `I18N_DEFAULT` one also at the plain path). The binary serves the
  visitor's locale, negotiated as the i18n pack does (`?lang`, the
  `lang` cookie, `Accept-Language`), with `Vary: Accept-Language,
  Cookie`; `LIDZA_SSR=1` renders in the same locale. The page carries
  `<html lang>` and its catalog, so hydration matches and nothing
  flashes in the default language.
- New `src/i18n.ts` in the react and svelte templates: `t(key,
  ...args)`, `locale()`, `locales()`, `setLocale(lang)` (sets the
  `lang` cookie and reloads), over the same catalogs as the i18n pack.
  Apps created earlier copy it, `scripts/` and the i18n lines of
  `src/main.*` and `src/entry-server.*` from a new app.
- `lidza.LocaleNegotiator` (implemented by the i18n pack) and
  `devserver.WithLocale`; `devserver.Static` and `NewSidecar` take
  options.
- The SSR sidecar copies the whole `dist/.server` tree, so a server
  bundle split into chunks runs.

## v0.1.27 (2026-09-27)

- Breaking: Go names follow one rule, `schema.Initialisms` (id, url,
  api, http, json, uuid, sql, ip, html) in capitals and their plurals as
  `IDs`, `URLs`. `lidza gen` writes the list and the renames plurals
  need into `sqlc.yaml` (between `# lidza gen` comments; an app that
  sets `initialisms` or `rename` itself is told what to add) and lists
  every rename it causes; `lidza update` then runs `go build ./...`.
  Rename in app code: in `db/queries/gen` (models, query params and
  rows) `Url` to `URL`, `Html` to `HTML`, `Api` to `API`, `Http` to
  `HTTP`, `Json` to `JSON`, `Uuid` to `UUID`, `Sql` to `SQL`, `Ip` to
  `IP` inside any name (`ImageUrl` to `ImageURL`, `ApiKey` to `APIKey`
  for table `api_key`, enum constants such as `SourceApi` to
  `SourceAPI`), and `Ids` to `IDs`, `Urls` to `URLs` (`TagIds` to
  `TagIDs`); in `schema/` plurals only (`TagIds` to
  `TagIDs`, `KindUrls` to `KindURLs`).
- `router.Stream(r, pattern, h)`: a typed operation that replies with
  server-sent events; `send` flushes each event, and an error after the
  first reaches the client as an error event with its status. It is
  marked `stream` in `.lidza/context.json` and OpenAPI
  (`x-lidza-stream`); the TypeScript client returns an async iterable
  (`for await`; `options.signal` or leaving the loop closes it), the
  Dart client a `Stream`. A stream's deadline is `App.StreamTimeout`
  (10 minutes), not the 30 seconds of other requests. L005 checks the
  event type.
- The TypeScript client compiles under `noUnusedLocals` for an API
  without path parameters or schema rules; a test type-checks it.
- `schema.lidza`: `@ref(Model)` to a model whose id is `int`, `bigint`
  or `string`; the field takes the id's type, and another type is an
  error naming it. `@ref` on an array is an error. Tables are created
  after the ones they reference and dropped before them.
- The Dart client decodes an output that is not a named class (a list,
  a string) as that type.
- jobs: recurring schedules. `jobs.FromServices(s).Schedule(kind,
  jobs.Every(15*time.Minute) | jobs.Daily("06:30", zone) |
  jobs.Weekly(time.Monday, "09:00", "Europe/Tirane"), payload)` enqueues
  one job per due time however many nodes run, and after downtime one
  missed run. The `job_schedule` table comes from the jobs schema
  fragment: run `lidza gen` and `lidza db migrate`. The admin Jobs page
  lists the schedules with their next and last run.
- jobs: at shutdown, running jobs get `JOBS_DRAIN` (default 1s) to
  finish, then are cancelled and released back to pending with the
  attempt uncounted, so a restart (`lidza dev` rebuilds included) runs
  them at once instead of after `JOBS_STALE`. A job's result is written
  only while its claim holds.
- auth: `Options.OnSignUp(ctx, tx, auth.SignUp)` runs once per account
  the sign-in creates (a registration, or a provider's first sign-in
  that makes a new account), inside the transaction that inserts it,
  with the method, the provider's identity and the request's language;
  an error rolls the account back. Registration and provider sign-up now
  create the account in one transaction.
- auth: account deletion. `auth.From(ctx).DeleteUser(ctx, id)` removes
  the user, identities, sessions, tokens and account row in one
  transaction with `Options.OnDeleteUser(ctx, tx, subject)` for the
  app's rows (`DeleteUserTx` inside the app's own transaction). Setting
  `OnDeleteUser` also serves `POST /api/v1/auth/delete`
  (`api.authDelete`): the password for an account with one, else a
  sign-in within ten minutes (`ErrReauthenticate`). The first account
  keeps its admin marker, so admin does not pass to the next user.
- mail: templates per language. `mail/<name>.<lang>.txt.tmpl` (and
  `.html.tmpl`) is chosen for `Message.Lang`, else the request's
  language (the i18n pack's locale, else `Accept-Language`), falling
  back to the base language and then `<name>`; a template's
  `{{define "subject"}}` sets the subject. The auth pack's verification
  and reset emails use `auth_verify.<lang>` and `auth_reset.<lang>`.
- `lidza admin add EMAIL... | remove | list` edits `ADMIN_USERS` in the
  credentials, read within seconds. In development the "not an admin"
  page names the command: a test or screenshot script run against
  `lidza dev` may have signed up the first account, which is the
  automatic admin.
- `lidza dev` reads `lidza.json` before every build, so a pack added or
  scaffolded while it runs is generated into `packs.go` and watched;
  `lidza db migrate` and `rollback` restart the app it runs.
- `lidza mcp`: the app instance serving `app_*` tools runs no job
  workers (they ran old code against the dev database) and rebuilds
  itself when a Go source changed since its build.
- `lidza api` and MCP `lidza_api` without a package or filter list the
  packages instead of rendering every one (thousands of lines an agent
  then carries each turn); a filter alone searches them all; `all`
  renders everything.
- `lidza check` runs cargo check on the app's local pack crates (for
  wasm32-wasip1), not only a root `Cargo.toml`; `lidza pack build`
  regenerates `schema.rs` from `schema.lidza` first.
- `lidza ship` names the settings the enabled packs need in production
  that the credentials lack or hold with a development-only value
  (`CACHE_URL`, `APP_URL`, `LLM_PROVIDER=fake`), on screen and in
  `deploy/production.env`.
- `lidza test --e2e` raises the sign-in and analytics rate limits for the
  run (every account signs up from 127.0.0.1) unless `.env.test` sets
  them; Go tests keep the real limits.
- `.env.test` is tracked in new apps (it holds no secrets, and tests and
  CI need it); `lidza update` adds `!.env.test` to an older
  `.gitignore`. The guide explains the `.env` layers: `.env` applies to
  every mode, tests included, so development-only settings go in
  `.env.dev`.
- L005 no longer flags a function over `*http.Request` that is not a
  typed handler, such as an `http.RoundTripper`.
- Admin: a `multi` field renders as checkboxes in any section, not only
  as the section's selector; the `num` template function takes any
  number type.
- `lidza_brief` and `lidza brief` count an answer saved garbled before
  v0.1.26 (the pasted question, menu numbers) as open, so the agent asks
  again instead of building on it.
- realtime: a slow subscriber dropped on one topic is removed from all
  of its topics; before, a publish on another topic sent on its closed
  queue and panicked the node. The drop takes the hub's write lock.
- The repository no longer carries a 36 MB `lidza` binary committed by
  mistake in v0.1.23 to v0.1.25, which every app fetching the module
  downloaded; `scripts/release.sh` refuses tracked files over 2 MB.

## v0.1.26 (2026-09-26)

- `lidza brief`: several numbers combine suggestions on a free-text
  question too ("1,3" was saved as text); a pasted question header,
  question or explanation is removed from an answer, and an answer that
  was only the question is not saved (the interview asks again).

## v0.1.25 (2026-09-26)

- The brief can be skipped, whole or per question. In `lidza brief`,
  Enter still asks again later; `s` skips a question for good and `S`
  skips all the rest; `lidza brief skip [id...]` does it from a script
  (no ids: every open question), MCP `lidza_brief_skip` from an agent, and
  setup's offer takes "skip". A skipped question is shown as skipped, is
  never asked again and is not counted by L015; an answer given later
  replaces the skip. Agents offer "later", "skip" and "skip the rest"
  with every question.
- A new app's tests and CI pass on any machine: `.env.test` gets
  `CACHE_URL=memory` when the cache pack is enabled (setup writes it,
  `lidza gen` and `lidza update` add it to older apps), so tests need no
  Redis; and L011 (a pack no code uses yet) is a note, which a fresh app
  has for every pack and `lidza verify --strict` no longer fails on.

- `lidza update`, `lidza gen`, `lidza dev` and `lidza test` repair a
  `DATABASE_URL` written for another machine's Postgres socket (Linux's
  on a Mac), as `lidza setup` did; `lidza update` on a Mac no longer
  stops at "database not reachable" after an earlier failed setup.

## v0.1.24 (2026-09-26)

- The brief: every app has `docs/brief.md`, about thirty questions in
  eight areas (product, data, accounts, design, content, services,
  deployment, working agreements), each with suggested answers and room
  for the developer's own. `lidza brief` asks the open ones in a terminal
  (a number picks a suggestion, several for a "many" question, words are
  an answer of your own), and `lidza new` and `lidza setup` offer it
  before the first commit. An agent runs the same interview with the MCP
  tools `lidza_brief` and `lidza_brief_answer` (recipe "Start with the
  brief"), asking with its question tool and never inventing an answer.
- An answer lands where it acts: a decision for a real choice (sign-in,
  data ownership, palette, providers, hosting), the working agreements
  in `CLAUDE.md`, `AGENTS.md` and `GEMINI.md`, the chosen palette in
  `src/index.css` and `admin/theme.css` (four palettes of Līdza's own, or
  the app's brand colours), and a seeded app recipe for the ownership
  model ("Scope a query in this app"), the page style ("Style a page to
  match the app") or a dataset ("Import or seed data").
- Shared memory instead of an agent's local one: the agent files end with
  "Working agreements" and "Team notes"; `lidza note add` (MCP
  `lidza_note_add`) records a lasting fact there, in git for the team.
  The agent files' first line points every session at the brief.
- Rule L015, a note: the brief still has required questions open. A
  note is reported by `lidza check` but never fails `lidza verify
  --strict`. Existing apps get the brief and the two sections on
  `lidza update` or `lidza gen`.

## v0.1.23 (2026-09-26)

- `lidza setup`: a machine without a git author (a fresh CI runner, a new
  laptop) gets a note with the `git config` command instead of a failed
  setup; v0.1.22 counted the missing first commit as a problem and exited
  with an error there. A first commit that `lidza verify` refuses is
  still a problem.

## v0.1.22 (2026-09-26)

- macOS: `lidza setup` (and `lidza new --packs`) writes the address where
  this machine's Postgres actually listens: its Unix socket in
  /var/run/postgresql (Linux) or /tmp (Homebrew, Postgres.app), else TCP
  on 127.0.0.1:5432 (`db.LocalURL`). It was always the Linux socket, so
  setup failed on a Mac at the database step. Rerunning `lidza setup`
  repairs an `.env` and `.env.test` written that way (`db.RepairSocket`).
- `lidza setup` goes on past a failed step (the databases, npm install,
  the test browser, the agent CLI, the first commit), shows npm's own
  output when it fails, and lists what needs attention at the end; it
  used to stop at the first failure and hide npm's error, leaving the
  later steps silently undone.
- `lidza doctor` connects with the app's own `DATABASE_URL` (the port
  answering was not enough) and says how to fix it, and notes a Node major
  version other than the one the templates are tested on (22).
- Installer: says plainly at the end when Postgres and Valkey were not
  installed (piped without `--services`, it cannot ask) with the command
  that adds them; on macOS starts an installed Redis instead of failing on
  Homebrew's Valkey/Redis conflict; reports a failed service install
  instead of moving on silently.

## v0.1.21 (2026-09-26)

- A palette of Līdza's own instead of the stock blue: a mulberry accent
  on warm paper neutrals, and a warm charcoal dark mode, in the admin
  pages and the app templates (the React template's `brand` tokens; the
  Svelte, Astro and htmx templates' neutrals). Apps keep their own
  tokens; a new app starts from this one.
- Admin theme: `--admin-bg`, `--admin-surface`, `--admin-surface-2`,
  `--admin-line`, `--admin-fg`, `--admin-muted` and `--admin-accent-fg`
  apply again, per theme, mapped onto Tabler's variables. That undoes
  the part of v0.1.20's breaking note about them; a custom
  `admin/layout.html` still needs the two template lines.

## v0.1.20 (2026-09-26)

- Breaking: the admin pages are rebuilt on Tabler. An app's own
  `admin/layout.html` must now call `{{template "admin-head" .}}` in
  `<head>` and `{{template "admin-scripts" .}}` before `</body>`, or the
  pages render without styles. In `admin/theme.css`, `--admin-accent`,
  `--admin-font`, `--admin-mono` and `--admin-radius` still apply;
  `--admin-bg`, `--admin-surface`, `--admin-fg`, `--admin-muted` and
  `--admin-line` no longer do (the light and dark themes come from
  Tabler; set `--tblr-*` variables instead). A test that looked for the
  word "Credentials" on the Overview page needs another anchor. Apps
  without a custom layout change nothing.
- Admin pages: a sidebar with light, dark and system themes, a setup
  checklist on the Overview, avatars, status badges, row menus with
  confirmations, empty states, a token chart. The stylesheet, script
  and 59 icons are served from the binary, gzipped and cached by content
  hash, with no inline script or style, so a strict
  Content-Security-Policy holds.
- Admin settings live on each pack's page: Mail, Language model and
  Storage have a Settings tab and sign-in providers sit under Users. The
  provider is picked from named tiles and only its fields show, with
  placeholders per provider, links to where each provider issues keys,
  an Advanced fold, the origin of each value, and a lock on values the
  process environment sets. `/admin/credentials` redirects there.
- Admin extension points: `admin.Options.Pages` adds the app's own
  pages in the same frame (`admin.Page` with a template, a data loader
  and form actions), and `admin.Options.Sections` adds the app's own
  settings on a Settings page. Recipe "Extend the admin pages", snippets
  `admin-page` and `admin-page-template`, and rule L014 for an admin page
  no decision names.
- Mail: SMTP settings in parts (`MAIL_SMTP_HOST`, `MAIL_SMTP_PORT`,
  `MAIL_SMTP_USERNAME`, `MAIL_SMTP_PASSWORD`, `MAIL_SMTP_SECURITY` of
  starttls, tls or none; starttls now refuses a server that cannot
  upgrade), and `MAIL_REGION=eu` for Mailgun and SendGrid.
  `MAIL_SMTP_URL` keeps working and wins.
- Language model: provider `compatible` for any server speaking the
  OpenAI API (llama.cpp's llama-server, vLLM, LM Studio), with
  `LLM_BASE_URL` required and the key optional.
- Storage: providers `r2`, `spaces`, `b2`, `gcs` and `minio` fill in the
  address from `STORAGE_ACCOUNT_ID` or `STORAGE_REGION`; `s3` outside
  us-east-1 uses the regional address.
- `env.Origins` reports which layer each setting comes from; the jobs
  pack's `Counts` reports jobs by state.

## v0.1.19 (2026-09-26)

- Sign-in: `auth.Mount(r, auth.Options{})` serves registration, login,
  logout, session, email verification, password reset and change on the
  pack's own `auth_user` table, and sign-in providers from
  `AUTH_PROVIDERS`: Google, GitHub, Microsoft and any OIDC issuer with
  discovery (authorization code with PKCE, the nonce and the issuer's
  keys checked), identities linked to accounts in `auth_identity`, an
  identity with a vouched-for email joining the local account of that
  address. The generated client carries the routes (`api.authLogin`
  and the rest: the inspector reads a mounted pack's routes). The admin
  pages hold the provider credentials ("Sign-in providers") and the
  Users page shows how each account signs in. Rule L013 flags OAuth and
  OIDC client libraries. Recipe "Add sign-in".
- Compatibility: additive. An app with its own users table keeps calling
  `Login`, `Require` and `Optional` unchanged; the two new tables arrive
  as a migration with `lidza update --migrate` and stay empty until the
  app mounts the sign-in.
- Container image: the runtime stage copies `mail/`, `admin/` and the
  sealed credentials next to the binary, so templated mail, the admin
  theme and `config/credentials.yml.enc` work in a container;
  `.dockerignore` keeps `config/master.key` and `storage/` out.
- `lidza gen deploy [--force]` writes the Dockerfile, `.dockerignore` and
  the systemd unit from the current templates; `lidza update` runs it,
  so an app created by an earlier release gets the fixes (a file the app
  edited is kept and named).
- `lidza test --run Regexp` filters the Go tests; the MCP tool's `run`
  option works again.
- MCP: `lidza_ship` (`domains`, `email`, `no_e2e`).
- Generated client: `RequestOptions` takes `query` (a query string) and
  `body` with `contentType` (a raw body for an upload), so a list with
  filters and a file upload need no hand-written `fetch`.

## v0.1.18 (2026-09-26)

- Admin pages: the app's first account (the first user ever to sign in)
  is an admin; the Overview page adds and removes admins, saved sealed
  and applied at once; `ADMIN_USERS` still works. `auth.WithUser` and
  `auth.From(ctx).FirstSubject`.
- User management: the auth pack keeps every account that signed in
  (`auth_account`: subject, label, first and last seen, disabled);
  `Accounts`, `AccountOf`, `Disable` (ends the sessions, refuses sign-in
  and refresh), `Enable`, `Sessions`. The admin Users page lists and
  searches them with sign out everywhere, disable, enable, make and
  unmake admin. `lidza gen` writes the migration for existing apps.

## v0.1.17 (2026-09-26)

- `lidza update` reads the newest release from the repository's tags
  first; the module proxy's cached list lagged a fresh tag by up to half
  an hour. `go get` of a release the proxy has not indexed falls back to
  the repository.

## v0.1.16 (2026-09-26)

- `lidza mcp` refreshes its lists while it runs: the pack tools follow
  `lidza.json`, the prompts the guide, the app tools `tools.go`, at once
  after `lidza_pack_add` and `lidza_recipe_add` and within two seconds of
  any other change, with list-changed notifications to the client. A
  newer CLI binary is the one case that needs a reconnect: command
  results say so, and `lidza update` prints the hint.

## v0.1.15 (2026-09-26)

- `lidza pack add --why "..."` records the decision in
  `docs/decisions.md`; the MCP tool `lidza_pack_add` requires `why`.
  `lidza new --packs` records the packs chosen at creation.
- Rule L011: a pack enabled in `lidza.json` that no app code imports.
- `lidza new` writes a `README.md`: run, build with an agent, deploy.
- Rule L012: a pack or a direct dependency (one the framework does not
  bring itself) with no entry in `docs/decisions.md` naming it.
- `lidza verify --strict`: warnings fail the check step. `lidza new`
  writes `.github/workflows/ci.yml` running it and the browser suite
  against Postgres and Valkey, with the CLI at the version `go.mod`
  requires.

## v0.1.14 (2026-09-26)

- `lidza pack add` keeps a declaration `schema.lidza` already has (an
  add that stopped halfway, or a model `lidza gen` synced) and appends
  only what is missing, instead of refusing.

## v0.1.13 (2026-09-26)

- Rule L010: a string literal shaped like an API key or token (AWS,
  Anthropic, OpenAI, Google, SendGrid, Mailgun, Resend, Slack, GitHub, a
  private key) is flagged; secrets go in the credentials.

## v0.1.12 (2026-09-26)

- Rule L009: a file written to the local disk (`os.WriteFile`,
  `os.Create`, `os.OpenFile`, `os.MkdirAll`) is flagged; uploads and
  generated files go through the storage pack. The MCP tool
  `lidza_storage` lists and describes stored objects.

## v0.1.11 (2026-09-26)

- `lidza update [--to vX.Y.Z] [--cli-only] [--migrate]`: the CLI to the
  newest release and, in a project, the framework module to the same
  version (`go get`, `go mod tidy`, the Dockerfile pin, `lidza gen`), with
  a note when migrations wait. `lidza doctor` reports a CLI that differs
  from the project's module.

## v0.1.10 (2026-09-26)

- `lidza version` and the version an app shows (`/api/v1/health`, the
  admin header) read the framework's version from the app's dependency,
  not from the app's own version stamp.

## v0.1.9 (2026-09-25)

- Admin pages: `admin.Mount(r, admin.Options{})` serves `/admin` for the
  users `ADMIN_USERS` names: an overview of the packs, the credentials
  of the mail, language-model and storage providers (saved sealed with
  the master key, applied without a restart), token usage by day, model
  and label, the mail outbox, jobs with a retry, stored files. Themed by
  `admin/theme.css` (CSS variables) and `admin/layout.html`. The
  reference app mounts it; the recipe "Add the admin pages".
- Core: `router.Mount` serves a handler outside `/api` ahead of the
  frontend; `lidza.Optional`, `lidza.ServicesFrom`, `env.Values`; the
  jobs pack's `Recent` and `Retry`; `router.WriteError` for raw handlers.

## v0.1.8 (2026-09-25)

- `llm`: every call is recorded in `llm_usage` with the db pack
  (provider, model, `Request.Label`, tokens, time, status);
  `llm.From(ctx).Usage(ctx, since)` and `RecentCalls` report it, the MCP
  tool `lidza_llm_usage` too.
- Credentials: `config/credentials.yml.enc` sealed with AES-256-GCM under
  `config/master.key` (git-ignored) or `LIDZA_MASTER_KEY`; `lidza
  credentials init | set | unset | list | show | edit` and the MCP tools
  `lidza_credentials_set` and `lidza_credentials_list`. Every pack reads
  the sealed values by their environment names through `pkg/env`, between
  the `.env` files and the process environment. Values saved at runtime
  live in the `credential` table through the db pack, sealed with the
  same key, and `lidza.Reconfigure` lets the mail, llm and storage packs
  switch provider without a restart. `lidza setup` creates the key.
- `lidza ship --domains a.example.com --email ops@example.com` records
  the deployment in `lidza.json` (`deploy`) and writes
  `deploy/production.env` (`LIDZA_TLS_DOMAINS`, `LIDZA_TLS_EMAIL`,
  `LIDZA_LOG=json`, `DB_MIGRATE=true`) on every ship; the Dockerfile
  exposes 80 and 443; the report names the URL and the deploy commands.
- `storage` pack: `Put`, `Get`, `Stat`, `List`, `Delete`, `PresignGet`,
  `PresignPut`, `URL`, `Handler`; any S3-compatible service with
  Signature V4 spoken directly, and a `local` provider. Rule L008 against
  storage SDKs; the recipe "Store a file".

## v0.1.7 (2026-09-25)

- TLS without a proxy: `LIDZA_TLS_DOMAINS=app.example.com` makes the
  binary serve HTTPS on 443 with Let's Encrypt certificates
  (`golang.org/x/crypto/acme/autocert`), renewed on their own, and
  redirect 80. Certificates are stored in Postgres through the db pack
  (`tls_certificate`, shared by every node) or, for one node,
  `LIDZA_TLS_CACHE_DIR`. `APP_URL` and `AUTH_COOKIE_SECURE` follow from
  the domain unless set. `lidza doctor` checks the DNS record, the ports
  and the right to bind them; the systemd unit grants
  `CAP_NET_BIND_SERVICE`; `docs/deploy.md` has the section.

## v0.1.6 (2026-09-25)

- `llm` pack: language models behind one `Chat`, `Stream`, `Embed`,
  `Generate[T]` (structured output from a schema type, validated) and
  `Run` (the app's `lidza.Tool` values offered to the model, its calls
  run with the packs in the context). Anthropic, OpenAI, Google and
  Ollama spoken directly over HTTP; `fake` scripts replies in tests.
  Deadlines, retries on 429 and 5xx with Retry-After, token counts on
  `/metrics`, the MCP tool `lidza_llm`, rule L007 against vendor SDKs
  and client libraries, the recipe "Add an LLM feature", and the
  reference app's tag suggestion as the snippet `llm-handler`.

## v0.1.5 (2026-09-25)

- A per-app decision log, `docs/decisions.md`: why the app is built a
  way (a pack added, Rust for a module, a dependency, a schema tradeoff),
  written with `lidza decision add "Title" --why "..."` or the MCP tool
  `lidza_decision_add`, read as `lidza://decisions`. `lidza new` creates
  it, `lidza gen` adds it to an existing app with the line in its agent
  files; rule 12 and the pack recipe point at it.

## v0.1.4 (2026-09-25)

- A change to a foreign key's delete rule (`@ref(Model)` to `@ref(Model,
  cascade)` or back) gets a migration: the constraint is dropped and
  added again with the new rule.

## v0.1.3 (2026-09-25)

Lessons from the first app built by an agent on v0.1.2 (a team task
tracker): every gap it worked around by hand is closed here.

- `auth`: sessions slide. `Require` and `Optional` renew an expired
  access cookie from the refresh cookie on the request itself, claims
  carried over, and set both cookies again; a refresh token just
  replaced keeps working for a minute for requests in flight
  (`prevRefreshHash`, `rotatedAt` on `AuthSession`: `lidza gen` writes
  the migration). The refresh cookie's path is `/`; logout clears the
  old path too. No refresh route or client code is needed.
- `jobs`: a handler's context carries the packs (`db.From(ctx)`,
  `mail.From(ctx)`); `EnqueueTx` queues inside the caller's transaction.
- `realtime`: `Handler(realtime.Authorize(fn))` decides per topic who
  may subscribe.
- `mail`: `Link(path)` makes links absolute with `APP_URL`; `WaitFor`
  finds a message in the outbox for tests, waiting for one a job sends.
- `schema.lidza`: `@ref(Model, cascade)` and `@ref(Model, setnull)`.
- Apps own a start hook: `start.go` with `onStart`, wired in `main.go`
  by `lidza new`, where job handlers are registered.
- `lidzatest.Server.Context()`: a context with the app's services.
- `lidza test -v` and `lidza_test` `verbose`; `lidza setup` installs the
  browser for the e2e suite.
- Guide: recipes "Scope a query to the signed-in user" (ownership and
  membership), "Add a background job", "Publish live updates"; a
  reference of schema types and attributes; sessions, links, `WaitFor`,
  `exact: true` locators. The reference app follows all of it.
- `scripts/release.sh`, a test that the installer's pin is the newest
  release in this file, and a CI job on tags that installs the tag.

## v0.1.2 (2026-09-25)

- `lidza setup` and `lidza new --packs ... --agent ...`: packs, `.env` with
  a random `AUTH_SECRET`, `.env.test`, generation, databases created and
  migrated, `node_modules`, the agent CLI, the first commit.
- `lidza ship`: verify, the browser suite, the production build.
- `install.sh` installs the CLI release it was tested with
  (`LIDZA_VERSION`, overridable) instead of `@latest`, and replaces an
  older release on rerun.
- An app's `go.mod` and Dockerfile pin the framework version the CLI was
  built from, a pseudo-version for a build from an untagged commit, so
  the module matches the generated code.

## v0.1.1 (2026-09-25)

- `install.sh` installs the prerequisites (git, curl, C toolchain), Node
  22, and with `--services` Postgres and Valkey with a role for the user;
  `lidza doctor` names the fix per package manager.
- `lidza test` and `DB_MIGRATE` no longer fail on an app whose schema has
  no model yet (no `db/migrations` directory): nothing to apply.
- Every CLI command is an MCP tool (`lidza_gen`, `lidza_gen_resource`,
  `lidza_pack_*`, `lidza_db_*`, `lidza_test`, `lidza_verify`,
  `lidza_build`, `lidza_doctor`, `lidza_recipes`); `lidza_check` runs the
  CLI's check.
- App-scoped recipes: "App recipes" in the guide, `lidza recipe add`,
  `lidza_recipe_add`; the framework's recipes are refreshed by `lidza gen`,
  the app's are not; agent files list both.
- `mail` pack: transactional email behind one `Send` (Mailgun, SendGrid,
  Postmark, Resend, SMTP; `log` and `outbox` providers), templates in
  `mail/`, outbox table, delivery through the jobs pack, `lidza_mail`,
  rule L006 against vendor SDKs; the reference app uses it.

## v0.1.0 (2026-09-25)

The first release: everything in `docs/roadmap.md` phases 0 to 7 and what
followed.

- **CLI**: `new`, `dev`, `build`, `check`, `gen`, `gen resource`, `pack`,
  `db`, `test` (`--e2e`), `verify` (with the pre-commit hook), `benchmark`,
  `doctor`, `context`, `api`, `snippet`, `mcp`, `version`.
- **Contract**: `schema.lidza` generates Go structs with validation, SQL
  and migrations, Rust structs, JSON Schema, the TypeScript client
  `@lidza/client` with validators, the Dart client, OpenAPI 3.1.
- **Control plane**: typed routes (`router.Route`, groups, per-route
  middleware), the middleware pipeline, `/metrics`, `/healthz`, `/readyz`,
  structured logs with request ids, services registry, lifecycle hooks,
  `lidzatest`.
- **Packs**: official Go packs `db`, `auth` (sessions, throttling,
  password policy, one-time tokens, revocation), `jobs`, `cache`, `i18n`
  (time zones), `realtime`, `analytics`; Rust packs `geo` and `media`
  under wazero with memory caps and deadlines, `uninterruptible` for
  input-bounded loops; `lidza pack scaffold` for local packs.
- **Frontends**: react (TanStack Router and Query, Tailwind v4,
  prerendering with the hydration payload, per-request SSR sidecar),
  svelte (prerendered and hydrated), astro (static), htmx (Go templates);
  accessibility lint as errors, browser tests, time zone cookie, opt-in
  analytics reporter in each.
- **Agents**: `lidza check --json` across every layer with rules L001 to
  L005; `lidza mcp` with routes, context, diagnostics, logs, the
  framework's API, the reference app's snippets, pack capabilities and
  the app's own tools; the guide's recipes as MCP prompts and as skills
  for Claude Code and Codex and commands for Gemini CLI; `/llms.txt`;
  `.claude/skills`, `.agents/skills`, `.gemini/commands` written by
  `lidza new` and `lidza gen`.
- **Reference app** `examples/notes`; **evals** (`go test -tags evals`)
  and agent-driven evals (`-tags agenteval`); CI on GitHub Actions.
- **Deployment**: `Dockerfile`, `.dockerignore`, `deploy/<name>.service`
  from `lidza new`; `docs/deploy.md`.
