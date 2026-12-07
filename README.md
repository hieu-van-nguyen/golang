# go_dev

A Go learning sandbox: 300 small, runnable examples for beginners, numbered in learning order.

## Requirements
- Go 1.27.4 or newer (examples use range-over-int, range-over-func, `slices`, `maps`, `min`/`max`/`clear`)
- Standard library only. No third-party dependencies.

## Quick start

```bash
go run ./src/001_hello
```

## Layout
- `src/NNN_topic/main.go`: 300 standalone programs, numbered 001–300, one per directory
- `go.mod`: the single module, `go_dev`
- `AGENTS.md`: conventions for contributors and AI assistants

## Topics
- 001–025: basics (printing, variables, constants, types, operators)
- 026–050: control flow (if, switch, for, labels, goto)
- 051–075: functions (closures, variadics, recursion, defer, panic/recover)
- 076–100: arrays and slices
- 101–145: maps, strings, `strconv`, `unicode`
- 146–175: structs, methods, pointers, data structures (stack, queue, linked list, binary tree)
- 176–200: interfaces, errors, `io`, `bufio`
- 201–225: generics, `slices`, `maps`, `sort`, `math`, `math/rand/v2`
- 226–250: concurrency (goroutines, channels, `select`, `sync`, `context`)
- 251–275: `encoding/json`, `time`, `regexp`, files, `bytes`, `text/template`, `fmt`
- 276–300: `flag`, iterators, scope, algorithms, mini to-do app

## Useful commands

```bash
go vet ./src/...        # static checks
go build ./src/...      # compile-check all examples
gofmt -l src            # list unformatted files (should print nothing)
gofmt -w src            # format in place
```

Run every example (Git Bash / macOS / Linux):

```bash
for d in src/*/; do echo "== $d"; go run ./$d; done
```

PowerShell:

```powershell
Get-ChildItem src -Directory | ForEach-Object { "== $($_.Name)"; go run "./src/$($_.Name)" }
```

> On Windows with `core.autocrlf=true`, files are checked out with CRLF endings and `gofmt -l src` lists every file. The code is formatted; that output only reflects the line endings.

## Adding an example
- Create `src/NNN_snake_case_topic/main.go` using the next free number (301, 302, ...)
- Keep it `package main`, one concept, deterministic output, safe to run unattended
- Run `gofmt -w` on the new file, `go vet ./src/...`, and `go run` the new directory

See `AGENTS.md` for full conventions.
