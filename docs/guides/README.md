# Guides

Each guide covers one task in depth. They assume the tool built in the
[quickstart](../quickstart.md). Every Go block is copied from a program or
test in [`examples/`](../../examples/), and every transcript is output that an
example checks. `go test ./...` runs the examples and fails when a snippet or
a transcript in `README.md` or `docs/` no longer matches its example.

| Guide | What it covers | Example |
|---|---|---|
| [Commands and groups](commands-and-groups.md) | Leaves and groups, aliases, hidden and deprecated commands, flags inherited by the commands below | [`commands_test.go`](../../examples/commands_test.go) |
| [Flags and arguments](flags-and-arguments.md) | Every kind, defaults, required flags, choices, negation, counts, lists, the environment, flag groups, positionals, the rest of the line, validators, durations | [`flags_test.go`](../../examples/flags_test.go) |
| [Handlers and typed arguments](handlers-and-typed-arguments.md) | The struct of a handler, field names and tags, field types, `Parse` and `Dispatch` without `Run` | [`handlers_test.go`](../../examples/handlers_test.go) |
| [Errors and exit codes](errors-and-exit-codes.md) | Parse errors and their kinds, the error line, exit codes and how to change them, handler errors, deprecation warnings | [`errors_test.go`](../../examples/errors_test.go) |
| [Help](help.md) | What a page contains, `WriteHelp` and its options, colour, `--version` and `--about` | [`help_test.go`](../../examples/help_test.go) |
| [Completions](completions.md) | `WriteCompletion`, the `completion` built-in, what the scripts offer and what they leave out | [`completions_test.go`](../../examples/completions_test.go) |
| [Schema](schema.md) | `WriteSchema` and its options, what the JSON contains, `Doc` and completion hints, and the differences from etcli-zig | [`schema_test.go`](../../examples/schema_test.go) |
| [Organizing a CLI](organizing-a-cli.md) | One file per command, an app that handlers share, and what the layout costs | [`organized/`](../../examples/organized/) |
| [Testing a CLI](testing-a-cli.md) | `Check`, `Run` with buffers, `Parse` and `WriteHelp` in a program's tests | [`testing_test.go`](../../examples/testing_test.go) |
