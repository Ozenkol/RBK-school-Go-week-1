# CLI Text Processor

Small, extensible CLI text-processing application written in Go.  
This repo implements a pipeline-style processor that tokenizes input, parses commands, applies transformations (handlers/strategies), and formats output according to punctuation, quotes and article rules.

This README covers:

- project layout
- how to build/run locally (Windows)
- example usage
- architecture & extension points
- testing tips

## Table of Contents

- [Project layout](#project-layout)
- [Build & Run](#build--run)
- [Examples](#examples)
- [Architecture](#architecture)
- [Extending / Adding Commands](#extending--adding-commands)
- [Testing](#testing)
- [Notes & Design Decisions](#notes--design-decisions)

## Project layout

Key folders and files (relative to repo root):

- `cmd/cli/main.go` - composition root for the CLI (wires repos, services, use-cases and handlers)
- `cmd/engine_demo/main.go` - small demo harness for the processor (string-based)
- `internal/textproc/` - core text processing engine (tokenizer, parser, processor, handlers)
  - `processor.go` - processor implementation, lexer and assembler
  - `errors.go` - MultiError helper
- `internal/usecases/` - application use-cases (file IO + processing)
  - `text_process_usecase.go`
- `internal/services/` - service layer / facade around engine (optional)
- `internal/repositories/` - repository abstractions and file repository
  - `FileRepository.go`, `TextRepository.go`
- `go.mod` - module definition

## Build & Run

From Windows PowerShell or CMD, from repo root:

1. Build CLI executable:
   - go build -o bin\cli.exe ./cmd/cli

2. Run directly with `go run`:
   - go run ./cmd/cli <input-file> <output-file>
     - Example: go run ./cmd/cli data.txt out.txt

3. Demo processor (string inputs):
   - go run ./cmd/engine_demo -- "one two three (up, 2) , a apple"

Notes:

- The composition root (main) wires dependencies via constructors — avoid package globals when adding features.
- For development you can run `go run ./cmd/engine_demo` to iterate on processing logic without file IO.

## Examples

String-mode (engine demo):

- Input: `ff (hex)` → Output: `255`
- Input: `one two three (up, 2)` → Output: `one TWO THREE`
- Input: `hello , world !` → Output: `hello, world!`
- Input: `' hello world '` → Output: `'hello world'`
- Input: `a apple` → Output: `an apple`

File-mode (use-case):

- CLI reads input file, processes content, writes to output file via repository.

## Architecture

The system is a small pipeline with clear separation:

1. Lexer (tokenizer)
   - Rune-based; does not use `strings.Fields`.
   - Produces tokens: Word, Command, Punctuation, Quote.

2. Command parser
   - Converts `(up, 3)` into structured `Command{Name: "up", Count: 3}`.
   - Validates syntax and numeric arguments.

3. Processor (core engine)
   - Applies commands using a CommandHandler strategy map:
     ```
     map[string]CommandHandler
     ```
   - Uses an efficient index stack to locate last N words (O(N) in N, not O(total\*N)).

4. Formatter (post-processing)
   - Attaches punctuation to previous words, enforces one-space separation after punctuation.
   - Normalizes single quotes (no internal spaces).
   - Replaces article `a` with `an` before vowel or `h` (heuristic).

Key design choices:

- Handlers return new slices (no in-place mutation).
- Errors are wrapped and returned (no silent ignores). Non-fatal handler errors are collected and returned as `MultiError` while still producing output.
- All dependencies are injected via constructors (no `*interface` usage).
