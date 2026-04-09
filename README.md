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

## Extending / Adding Commands

To add a new command, register a handler in the processor:

```go
// Register a handler that uppercases the first letter only
proc := textproc.NewProcessor()
proc.RegisterHandler("mycmd", textproc.HandlerFunc(func(words []string, count int) ([]string, error) {
    out := make([]string, len(words))
    for i, w := range words {
        // transform w -> out[i]
    }
    return out, nil
}))
```

Handler contracts:

- Do not mutate the provided `words` slice.
- Return a new slice sized >= number of words to replace; processor will map results back to the last N word positions.
- Return error for fatal handler failures; processor will surface wrapped errors.

## Testing

Run unit tests:

- go test ./...

Recommended tests:

- Tokenizer: ensure quotes, commands, punctuation are tokenized properly.
- Command parser: parse good/bad inputs, ensure errors for malformed commands.
- Handlers: table-driven tests for hex/bin/up/low/cap transformations.
- Processor: integration-style tests for full pipeline (tokenize -> apply -> assemble).

Tips:

- Use `os.CreateTemp` to produce temporary files when testing file-based use-cases.
- Test `MultiError` behavior for non-fatal handler errors.

## Notes & Design Decisions

- The processor operates on strings only; file IO is the responsibility of the use-case/repository layer. This improves testability.
- Handlers are pluggable and you can add runtime registration before serving requests.
- Error policy: malformed commands and conversion failures are collected and returned, but the processor keeps producing the best-effort output. This is suitable for user-facing CLI tools where failing entirely for a single bad token is undesirable — adjust policy if you prefer strict failure behavior.
- The article correction (`a` → `an`) uses a simple heuristic (vowels + 'h'); languages and special cases (e.g., "hour") may require more advanced phonetic rules.

## Next steps / Suggestions

- Add table-driven unit tests and benchmarks in `internal/textproc` to verify performance with large inputs.
- Consider an io.Reader -> io.Writer streaming API for very large files.
- Add configurable rules (e.g., list of punctuation, article rules) via a `Config` struct for the processor.

If you want, I can:

- Generate unit tests for tokenizer, parser and handlers,
- Add a streaming API and benchmarks,
- Produce example `go test` table-driven tests for hex/bin conversions.

````// filepath: c:\Users\Ferrum\rbk_it_school\go\CLI in go\README.md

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
   - Uses an efficient index stack to locate last N words (O(N) in N, not O(total*N)).

4. Formatter (post-processing)
   - Attaches punctuation to previous words, enforces one-space separation after punctuation.
   - Normalizes single quotes (no internal spaces).
   - Replaces article `a` with `an` before vowel or `h` (heuristic).

Key design choices:
- Handlers return new slices (no in-place mutation).
- Errors are wrapped and returned (no silent ignores). Non-fatal handler errors are collected and returned as `MultiError` while still producing output.
- All dependencies are injected via constructors (no `*interface` usage).

## Extending / Adding Commands

To add a new command, register a handler in the processor:

```go
// Register a handler that uppercases the first letter only
proc := textproc.NewProcessor()
proc.RegisterHandler("mycmd", textproc.HandlerFunc(func(words []string, count int) ([]string, error) {
    out := make([]string, len(words))
    for i, w := range words {
        // transform w -> out[i]
    }
    return out, nil
}))
````

Handler contracts:

- Do not mutate the provided `words` slice.
- Return a new slice sized >= number of words to replace; processor will map results back to the last N word positions.
- Return error for fatal handler failures; processor will surface wrapped errors.

## Testing

Run unit tests:

- go test ./...

Recommended tests:

- Tokenizer: ensure quotes, commands, punctuation are tokenized properly.
- Command parser: parse good/bad inputs, ensure errors for malformed commands.
- Handlers: table-driven tests for hex/bin/up/low/cap transformations.
- Processor: integration-style tests for full pipeline (tokenize -> apply -> assemble).

Tips:

- Use `os.CreateTemp` to produce temporary files when testing file-based use-cases.
- Test `MultiError` behavior for non-fatal handler errors.

## Notes & Design Decisions

- The processor operates on strings only; file IO is the responsibility of the use-case/repository layer. This improves testability.
- Handlers are pluggable and you can add runtime registration before serving requests.
- Error policy: malformed commands and conversion failures are collected and returned, but the processor keeps producing the best-effort output. This is suitable for user-facing CLI tools where failing entirely for a single bad token is undesirable — adjust policy if you prefer strict failure behavior.
- The article correction (`a` → `an`) uses a simple heuristic (vowels + 'h'); languages and special cases (e.g., "hour") may require more advanced phonetic rules.

## Next steps / Suggestions

- Add table-driven unit tests and benchmarks in `internal/textproc` to verify performance with large inputs.
- Consider an io.Reader -> io.Writer streaming API for very large files.
- Add configurable rules (e.g., list of punctuation, article rules) via a `Config` struct for the processor.

If you want, I can:

- Generate unit tests for tokenizer, parser and handlers,
- Add a streaming API and benchmarks,
- Produce example `go test` table-driven tests for hex/bin conversions.
