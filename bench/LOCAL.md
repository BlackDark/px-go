# Local PAC performance benches (opt-in)

These are **not** run by normal `go test ./...`. They use the `bench` build tag.

## Why here

| Location | Role |
|----------|------|
| `internal/pac/bench_test.go` | Microbench: cache hit/miss, parallel miss, eval during soft-reload |
| `internal/proxy/pac_bench_test.go` | E2E: local httptest PAC + backend + `proxy.Server` |

Same module as production code; no second module. Default CI/tests stay clean.

## Run once

```bash
chmod +x bench/local.sh
./bench/local.sh
# or:
go test -tags=bench -run='^$' -bench=. -benchmem -count=5 ./internal/pac/ ./internal/proxy/
```

## Compare two git refs (recommended)

```bash
# terminal 1 — main
git checkout main
./bench/local.sh | tee /tmp/pac-bench-main.txt

# terminal 2 — PR branch
git checkout <branch>
./bench/local.sh | tee /tmp/pac-bench-new.txt

# needs: go install golang.org/x/perf/cmd/benchstat@latest
benchstat /tmp/pac-bench-main.txt /tmp/pac-bench-new.txt
```

## What to look at

| Benchmark | Meaning |
|-----------|---------|
| `FindProxyCacheHit` / `…Parallel` | Cache path |
| `FindProxyCacheMiss` / `…Parallel` | goja pool contention |
| `FindProxyDuringReload` | Soft reload must not serialize evaluations |
| `PACProxyE2EHit(Parallel)` | Full proxy + PAC DIRECT + local backend |
| `PACProxyE2EMissParallel` | E2E with unique URLs (PAC cache miss) |

## Notes

- No corporate proxy / WSL required.
- Noise: close other heavy processes; use `-count=10` + `benchstat` for confidence.

## A/B against a Windows host (from WSL)

`bench/run.sh` compares two running px instances: the live one (`MAIN_PORT`, default 3128) and a candidate (`NEW_PORT`, default 3129) started with a copy of the live config, see [`px-bench.ini.example`](px-bench.ini.example). Never stop the live instance: WSL would lose internet access. Options: `./bench/run.sh --help`. Results land in `bench/results/`.
