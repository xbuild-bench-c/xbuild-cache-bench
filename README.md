# XBuild cache bench

This public repository measures cache behavior with reproducible workloads. No application data or external services are needed by the fixtures.

| Directory | Workload | Variants |
| --- | --- | --- |
| py | FastAPI signal analysis, Arrow-backed data, spectral estimates and regression tests on Python 3.12 | pip, uv, Poetry |
| ts | React, CSV window statistics, TypeScript, Vitest and a Vite production build on Node 24 | npm, pnpm, Yarn |
| go | Standard Caddy v2.11.8 distribution built from a pinned Go module and a Caddyfile adapter test | setup-go cache enabled or disabled |
| docker | The same UI and Go server in a distroless image, followed by an image smoke test | GitHub Actions cache, GHCR or XBuild BuildKit |

Upstream packages are fetched from the committed dependency snapshots. Caddy is linked as a module under the [Apache 2.0 license](go/CADDY-LICENSE). Image bases and actions are pinned by digest or commit. Each fixture targets a cold run of two to five minutes on two vCPUs. Calibration needs measurements on the target runner.

## Workflow

Manual dispatch selects only the two GitHub-hosted smoke jobs in [the plan](bench/plan.json). The normal matrix starts empty. The plan job separates trusted registry exports from read-only measurements. Only the registry export job can write packages. Docker PRs import caches without publishing. The XBuild variant needs an XBuild runner.

## Collector

Run from `bench/collect` with Go, Git, gh and iddio available. Preview is the default.

```sh
go run . -dry-run -arm XB0
```

Each invocation covers one randomized block. Use `GH`, `XB0`, `XB0.5` (Go only), or `XB1`. To collect a completed run without changing the repository, use `go run . -run RUN_ID -out NEW_DIRECTORY`.

A live block requires `-dry-run=false`. **This deletes the repository's GitHub Actions caches** after matching the API name, numeric ID and default branch, then pushes commits and creates real PRs from a temporary clone. Use -calibrate with -arm XB0 for S1 alone. Job names, uv keys, Docker GHA scopes and GHCR tags use the block ID. Other setup actions use the guarded purge. The XBuild BuildKit action has no scope input and may reuse prior runs.

1. S1 seeds the default branch with every applicable variant. The commit also stores the S2 matrix.
2. S2 changes only this README. The workflow selects the warm matrix by commit subject.
3. S3 adds a source comment on a PR. S4 applies the pinned FastAPI, Papa Parse and Caddy updates in `bench/s4.patch`. S5 changes the source revision.
4. S6 changes runner size, purchase option or architecture. GH uses its arm64 label. S7 schedules five readers per representative variant. The collector shuffles S2 through S7 after S1.

The collector closes successful measurement PRs without merging and restores the idle plan at the end. On failure, inspect the current plan, open measurement PR and waiter files before starting another block.

The results directory contains separate waiter JSON and stderr files plus `jobs.csv`. Each measured job has one row. Queue and wall times are separate. Step durations include setup, tests, builds and post steps. Restore time within a setup action is included in that action's duration. Cache evidence contains matched phrases and reported sizes. Blank values mean the metric was unavailable. XBuild rows use read-only Logs Insights queries in scratch, eu-west-1. The collector joins job IDs to final metrics through slots. Only named fields are retained.

Warm run XB0-1798402517024174000

<!-- iso5 marker 2026-12-28 pull_request_target fork isolation probe -->
