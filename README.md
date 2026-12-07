# go_dev

A Go learning sandbox: 300 small, runnable examples for beginners, plus a minimal `hello` module.

## Requirements
- Go 1.27.4 or newer (examples use range-over-int, range-over-func, `slices`, `maps`, `min`/`max`/`clear`)
- Standard library only. No third-party dependencies.

## Quick start

```bash
# run one example
go run ./examples/001_hello

# run the hello module (separate module, run from inside it)
cd hello && go run .
```

## Layout
- `examples/NNN_topic/main.go`: 300 standalone programs, numbered 001–300, one per directory
- `examples/README.md`: topic index by number range
- `hello/`: separate module (`module hello`) with a single `hello.go`
- `go.mod`: root module `go_dev`

## Topics
- 001–025: basics (printing, variables, constants, types, operators)
- 026–050: control flow (if, switch, for, labels)
- 051–075: functions (closures, variadics, recursion, defer, panic/recover)
- 076–100: arrays and slices
- 101–145: maps, strings, `strconv`, `unicode`
- 146–175: structs, methods, pointers, data structures
- 176–200: interfaces, errors, `io`, `bufio`
- 201–225: generics, `slices`, `maps`, `sort`, `math`
- 226–250: concurrency (goroutines, channels, `sync`, `context`)
- 251–275: `encoding/json`, `time`, `regexp`, files, `bytes`, `text/template`
- 276–300: iterators, scope, algorithms, mini to-do app

## Useful commands

```bash
go vet ./examples/...        # static checks
go build ./examples/...      # compile-check all examples
gofmt -l examples            # list unformatted files (should print nothing)
gofmt -w examples            # format in place
```

Run every example:

```bash
for d in examples/*/; do echo "== $d"; go run ./$d; done
```

## Adding an example
- Create `examples/NNN_snake_case_topic/main.go` using the next free number
- Keep it `package main`, one concept, deterministic output, safe to run unattended
- Run `gofmt -w examples && go vet ./examples/...` and `go run` the new directory

See `AGENTS.md` for full conventions.
