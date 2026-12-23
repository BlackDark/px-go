# px-go

Go reimplementation of [px](https://github.com/genotrance/px): a local proxy that authenticates to upstream corporate proxies (NTLM/Kerberos/Negotiate) via Windows SSPI or explicit credentials. Used by developers and AI agents on Windows, macOS and Linux.

## Verify

`mise run check` green before every commit: gofmt, `go mod tidy -diff`, `go vet`, golangci-lint, build, race tests, govulncheck. CI runs the same task on Ubuntu, plus `go test` on Windows; macOS runs before a release is published and on manual CI runs.

Extra checks:
- Proxy integration tests after proxy changes: `go test -v ./internal/proxy/ -run TestIntegration`
- Windows SSPI/Negotiate and PAC discovery cannot run in CI: test manually (see below) after touching `internal/auth`, `internal/platform` or `internal/pac`.

Manual Windows test: build `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o px.exe ./cmd/px`, run `px.exe --config=px.ini --verbose`, then `curl http://127.0.0.1:<port>/health`, `curl --proxy http://127.0.0.1:<port> https://httpbin.org/get`, `curl http://127.0.0.1:<port>/PxQuit`. Verify SSPI auth succeeds against the corporate proxy (`--verbose`), `--quiet` suppresses startup logs, `--test` exits cleanly.

CI time is a cost: after touching `.github/workflows/`, deps or the build, check the run's job timings. New slow step: cache it (main saves, PRs restore, key on `go.sum`) or skip it by path.

## Stack

Presets: https://github.com/BlackDark/agent-presets (aligned 2026-12-20; read `stack/core.md` or the relevant preset when choosing a new library/pattern or when asked to align with presets — bump the date after aligning; do not fetch during routine edits). Go branch: stdlib `net/http`, `mise` for toolchain and tools.

Deviations:
- Go toolchain and tools pinned in `.mise.toml`. The `go` directive in `go.mod` equals the mise pin (Renovate bumps both in one PR).
- release-please opens the release PR and the GitHub release from Conventional Commits. Goreleaser, called with that tag, attaches binaries and the GHCR image. Kept because releases include a Windows console build and a headless build (`pxw-go`). No app framework.
- Frozen dependency: `github.com/bigkraig/go-ntlm` (see `.github/renovate.json5`).

## Map

- `cmd/px/`: entry point, CLI flags, signal handling
- `internal/config/`: INI/env/CLI config, logger setup
- `internal/proxy/`: HTTP server, CONNECT tunnel, route resolution, integration tests
- `internal/auth/`: upstream auth (SSPI, NTLM, Negotiate, Basic, Digest)
- `internal/clientauth/`: client-side auth (authenticating clients to px)
- `internal/pac/`: PAC evaluation (JavaScript via goja)
- `internal/platform/`: OS proxy discovery (WinHTTP on Windows)
- `internal/network/`: IP/CIDR/wildcard matching for allow/noproxy rules
- `internal/kerberos/`: Kerberos ticket management
- `internal/version/`: build-time version info
- `docs/`, `px.ini` (commented full config), `px.toml`

Build variants:
- Windows console: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o px.exe ./cmd/px`
- Windows headless (Task Scheduler, autostart): add `-ldflags="-s -w -H=windowsgui"` and name it `pxw.exe`; `--install` registers `pxw.exe` when it sits beside `px.exe`.

## Every change

Same PR, only what the change touches:
- tests for the changed behaviour
- docs in `docs/` and `px.ini` for new or changed config keys
- README when a user-visible feature changes

## Code style

- Reuse first: existing repo code → installed deps → stdlib → propose an established library → own code (ask first; record under Stack).
- Data in, data out: pure functions; I/O, time and randomness at the edges.
- Expected failures are `error` values; panic only for bugs.
- Small units: split a file past ~400 lines, a function past ~60.
- Comments only for constraints the code can't show (workaround, external limit, invariant) or machine-read directives; never restate what the code does.
- Refactors keep behaviour and land in their own commit.
- Auth sessions (SSPI especially) hold native handles: always `Session.Close()` via defer.
- Zero-cost debug logs: `slog.Debug` calls must not allocate in hot paths.
- PAC results: strip the `PROXY` prefix; treat `;` as separator.
- CONNECT tunnels release their concurrency slot after setup (dial + auth); the relay runs without a slot.
- SSPI target name is `HTTP/<proxy-host>` so Negotiate can use Kerberos.

## Stewardship

Leave touched areas cleaner than found. Small fixes beside the change go in their own commit in the same PR. Whatever the change makes obsolete (code, flags, config, docs, deps) goes in the same PR. Larger problems: report with `file:line`, keep the PR on topic.

## Git

- Conventional Commits. One topic per PR.
- Merge: rebase when commits are logically separate, squash otherwise.
- GitHub PRs with CodeRabbit: wait until CodeRabbit finishes before merging. Let CodeRabbit resolve every review thread itself (fix valid comments or reply to clarify; it still responds while rate-limited). Once all its threads are resolved and CodeRabbit is rate-limited, you may dismiss its review and merge.
- PR already merged → branch anew from `origin/main`, open a new PR.
- Force-push: `--force-with-lease` on own branches only.

## Boundaries

- `sudo`, system packages, global installs: the user runs them.
- Running px instances stay up; test on other ports.
- Language: code, comments, docs and commits in English.

## Gotchas

- Windows headless build (`-H=windowsgui`) has no console: file logging is required (`log=1` or `log_file`).
- Config keys for agent workloads (recommended):

```ini
[settings]
threads = 128 # gates connection setup only, not active tunnels
idle = 300 # AI tools keep connections idle for minutes between bursts
socktimeout = 20 # auth handshake timeout
log = 1
log_file = /var/log/px-go/px-go.log # explicit path for systemd (overrides binary-dir default)
```
