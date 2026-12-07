# AGENTS.md

## Overview
- Purpose: Go learning sandbox. Beginner-friendly, runnable examples.
- Not a git repository (no history, no CI).
- Module: `go_dev` (root `go.mod`), Go 1.27.4.

## Stack
- Language: Go 1.27.4 (darwin/arm64 dev machine)
- Dependencies: none. Standard library only. No `go.sum`.
- Uses modern Go features on purpose: range-over-int, range-over-func (`iter`), `min`/`max`/`clear` builtins, `slices`, `maps`, `cmp`, `math/rand/v2`, per-iteration loop vars (1.22+).

## Structure
- `examples/NNN_topic_name/main.go`: 300 standalone `package main` programs, numbered 001–300. One program per directory.
- `examples/README.md`: maps number ranges to topics. Update it if ranges change.
- `hello/`: separate nested module (own `go.mod`, module `hello`, one `hello.go`). Excluded from `./...` of the root module.
- Topic order: basics (001–025), control flow (026–050), functions (051–075), arrays/slices (076–100), maps/strings (101–145), structs/methods/pointers (146–175), interfaces/errors/io (176–200), generics/slices/sort/math (201–225), concurrency (226–250), stdlib (251–275), iterators/algorithms/capstone (276–300).

## Commands
- Run one example: `go run ./examples/001_hello`
- Run the hello module: `cd hello && go run .` (bare `go run` fails with "no go files listed")
- Vet everything: `go vet ./examples/...`
- Compile-check everything: `go build ./examples/...` (discards binaries; to keep one: `go build -o /tmp/x ./examples/001_hello`)
- Format check: `gofmt -l examples` (must print nothing)
- Format fix: `gofmt -w examples`
- No tests exist. Do not run `go test` expecting results.
- macOS has no `timeout` command. Use `perl -e 'alarm 10; exec @ARGV' <binary>` to bound runs.

## Conventions for examples
- Each file: `package main`, imports sorted by gofmt, one concept per program, roughly 5–40 lines.
- Directory name: `NNN_snake_case_topic`. Next free number goes at the end; do not renumber existing ones.
- Short comments only where they teach a gotcha or non-obvious behavior.
- Output must be deterministic. Sort map keys before printing, seed any RNG (`rand.New(rand.NewPCG(1, 2))`), avoid wall-clock values in output.
- Must be safe to run unattended: no stdin reads, no servers, no infinite loops, no sleeps over ~50ms.
- Files and dirs: use `os.MkdirTemp` plus `defer os.RemoveAll`. Never write into the repo or home directory.
- Stdlib only. Do not add third-party modules.
- Avoid deprecated APIs (e.g. `strings.Title`, `ioutil`, `math/rand` v1 top-level seeding).

## Working rules for AI assistants
- After adding or editing examples: run `gofmt -w examples`, then `go vet ./examples/...`, then `go run` each changed dir.
- Write heredoc-created Go files with quoted delimiters (`<<'EOF'`) so `$` and backticks survive.
- Go rejects constant conversions like `int(3.99)` and unused variables or imports. Check vet output before declaring done.
- Keep the root and `hello/` modules separate. Do not merge them or delete either `go.mod` unless asked.
- Do not run `go mod tidy` at the root unless a dependency is added (none expected).
- Read before editing. Preserve existing style and numbering.
