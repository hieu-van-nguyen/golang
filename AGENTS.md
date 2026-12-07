# AGENTS.md

## Overview
- Purpose: Go learning sandbox. Beginner-friendly, runnable examples.
- Git repository (`origin`: github.com/hieu-van-nguyen/golang), branch `main`. No CI, no tests.
- Single module: `go_dev` (root `go.mod`), Go 1.27.4.

## Stack
- Language: Go 1.27.4 (current dev machine: windows/amd64, Git Bash + PowerShell)
- Dependencies: none. Standard library only. No `go.sum`.
- Uses modern Go features on purpose: range-over-int, range-over-func (`iter`), `min`/`max`/`clear` builtins, `slices`, `maps`, `cmp`, `math/rand/v2`, per-iteration loop vars (1.22+).

## Structure
- `src/NNN_topic_name/main.go`: 300 standalone `package main` programs, numbered 001–300. One program per directory.
- `go.mod`: root module `go_dev`. All examples belong to it; there are no nested modules.
- `README.md`: human-facing overview and topic index. Update its Topics list if ranges change.
- `AGENTS.md`: this file.
- Topic order: basics (001–025), control flow (026–050), functions (051–075), arrays/slices (076–100), maps/strings (101–145), structs/methods/pointers (146–175), interfaces/errors/io (176–200), generics/slices/sort/math (201–225), concurrency (226–250), stdlib (251–275), iterators/scope/algorithms/capstone (276–300).

## Commands
- Run one example: `go run ./src/001_hello`
- Vet everything: `go vet ./src/...`
- Compile-check everything: `go build ./src/...` (discards binaries; to keep one, build into the scratch/temp dir, never into the repo)
- Format check: `gofmt -l src` (must print nothing, see line-ending note below)
- Format fix: `gofmt -w src`
- No tests exist. Do not run `go test` expecting results.
- Bound a run: `timeout 10 go run ./src/NNN_name` (available in Git Bash).

## Line endings (Windows gotcha)
- Files are stored with LF in git, but `core.autocrlf=true` checks them out as CRLF.
- With CRLF in the working tree, `gofmt -l src` lists every file even though the code is formatted. That is not a real formatting problem.
- `gofmt -w` rewrites files to LF; git normalizes on commit, so this is harmless, but it makes every file look modified until git re-checks. Prefer running `gofmt -l`/`-w` only on files you changed.

## Conventions for examples
- Each file: `package main`, imports sorted by gofmt, one concept per program, roughly 5–40 lines.
- Directory name: `NNN_snake_case_topic` under `src/`. Next free number goes at the end (301+); do not renumber existing ones.
- Short comments only where they teach a gotcha or non-obvious behavior.
- Output must be deterministic. Sort map keys before printing, seed any RNG (`rand.New(rand.NewPCG(1, 2))`), avoid wall-clock values in output.
- Must be safe to run unattended: no stdin reads, no servers, no infinite loops, no sleeps over ~50ms.
- Files and dirs: use `os.MkdirTemp` plus `defer os.RemoveAll`. Never write into the repo or home directory.
- Stdlib only. Do not add third-party modules.
- Avoid deprecated APIs (e.g. `strings.Title`, `ioutil`, `math/rand` v1 top-level seeding).

## Working rules for AI assistants
- After adding or editing examples: `gofmt -w` the changed files, then `go vet ./src/...`, then `go run` each changed dir.
- Write heredoc-created Go files with quoted delimiters (`<<'EOF'`) so `$` and backticks survive.
- Go rejects constant conversions like `int(3.99)` and unused variables or imports. Check vet output before declaring done.
- Do not run `go mod tidy` unless a dependency is added (none expected).
- Commit or push only when asked.
- Read before editing. Preserve existing style and numbering.
