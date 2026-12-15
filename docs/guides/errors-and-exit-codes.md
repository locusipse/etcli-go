# Errors and exit codes

A command-line program fails in two ways: the user typed something the
program does not accept (a **parse error**), or the program accepted it and
the work failed (a **handler error**). This guide covers how etcli-go reports
each, which exit codes `Run` returns and how to change them, and the warnings
it writes for deprecated commands and flags.

Mistakes in the tree itself, such as a duplicate flag or a default of the
wrong type, are not run-time errors: `Check` reports them, and `Run` panics
with its report. See [Testing a CLI](testing-a-cli.md).

The code is [examples/errors_test.go](../../examples/errors_test.go). Its
output is checked by `go test ./...`.

## Parse errors

`Parse` and `Dispatch` return a `*etcli.ParseError` when a command line does
not match the tree. Its `Kind` says which rule it broke, and each kind has a
stable name, `Kind.String()`, for programs that report errors in their own
format.

| `ErrorKind` | Stable name | Cause |
|---|---|---|
| `UnknownFlag` | `unknown_flag` | a flag the command does not accept |
| `MissingValue` | `missing_value` | a flag that takes a value came last |
| `InvalidValue` | `invalid_value` | a value of the wrong kind, not one of the choices, or refused by a validator |
| `MissingRequired` | `missing_required` | a required flag is absent |
| `MissingRequiredPositional` | `missing_required_positional` | a required positional is absent |
| `TooManyPositionals` | `too_many_positionals` | more positionals than declared |
| `UnknownSubcommand` | `unknown_subcommand` | a word that is not a command where one is expected |
| `MissingSubcommand` | `missing_subcommand` | a group given only flags, so no command |
| `UnexpectedArgument` | `unexpected_argument` | never returned: etcli-zig reports its fixed limits with it, and etcli-go has none |
| `DuplicateFlag` | `duplicate_flag` | a flag that does not repeat was given twice |
| `FlagGroupViolation` | `flag_group_violation` | a [flag group](flags-and-arguments.md#flag-groups) rule was broken |

The fields of a `ParseError` that do not apply are empty:

| Field | Holds |
|---|---|
| `Kind` | the kind above |
| `Arg` | the offending command-line text |
| `Flag` | the flag's canonical long name |
| `Positional` | the positional's name |
| `Message` | a validator's message |
| `Suggestion` | the closest valid command, flag or choice, when one is within two edits |
| `CmdPath` | where the error happened: the command whose children were searched for an unknown or missing command, and the full path with the program name for a flag group |
| `Group`, `GroupMode`, `GroupFlags` | the flag group, its rule, and the members that appeared (all members when none did) |

### The error line

`(*ParseError).Error()` is one line, without the leading `error: `:

```text
<what>[ (<validator message>)][: <flag>][: <<positional>>][: <group> (<mode>) [<flags>]][ (got <arg>)][ [in: <command>]][; did you mean <suggestion>?]
```

`etcli.FormatError(w, err)` writes it with `error: ` in front and a newline.
`Run` writes it to standard error, `Dispatch` to its writer; a program that
uses `Parse` calls `FormatError` itself. For an error that is not a
`*ParseError`, `FormatError` writes the error's own text the same way.

<!-- from examples/errors_test.go -->
```go
for _, line := range []string{
	"fetch --retrys 2 u",
	"fetch u --retries",
	"fetch u --retries x",
	"login",
	"fetch",
	"fetch a b",
	"fetsh u",
	"--verbose",
	"fetch u --retries 1 --retries 2",
	"fetch u --json --csv",
} {
	_, err := etcli.Parse(root, append([]string{"fetchy"}, strings.Fields(line)...))
	var perr *etcli.ParseError
	if errors.As(err, &perr) {
		fmt.Printf("%-28s %s\n", perr.Kind, perr)
	}
}
```

<!-- output of examples/errors_test.go -->
```text
unknown_flag                 unknown flag (got --retrys); did you mean --retries?
missing_value                flag missing value: --retries
invalid_value                invalid value: --retries (got x)
missing_required             required flag missing: --token
missing_required_positional  required positional missing: <url>
too_many_positionals         too many positional arguments (got b)
unknown_subcommand           unknown subcommand (got fetsh) [in: fetchy]; did you mean fetch?
missing_subcommand           missing subcommand [in: fetchy]
duplicate_flag               flag specified more than once: --retries
flag_group_violation         flag group violation: format (mutually_exclusive) [--json, --csv] [in: fetchy fetch]
```

Help is not an error. A help request, or a group named with nothing after it,
is a `Result` with `Help` set.

## Exit codes and streams

`Run` returns the exit code and never calls `os.Exit`; `Main` calls `Run` and
exits with its code. The default codes, which `Options.ExitCodes` can change,
are:

| Outcome | Code | Output |
|---|---|---|
| A handler, help, `--version` or `--about` finished | 0 (`ExitCodes.Success`) | help, version and about to standard output |
| A parse error | 2 (`ExitCodes.ParseError`) | `error: ...` to standard error |
| A handler returned an error | 1 (`ExitCodes.HandlerError`) | `error: <message>` to standard error |

A field of `ExitCodes` left at zero takes its default, so a code of 0 cannot
be set for a parse error or a handler error. A failed write to standard
output or standard error is ignored; `Run` returns the code it would have
returned.

<!-- from examples/errors_test.go -->
```go
// Run writes to the two writers it is given and returns the exit code.
for _, args := range [][]string{{"fetchy", "fetch"}, {"fetchy", "fetsh"}, {"fetchy", "--help"}} {
	var stdout, stderr bytes.Buffer
	code := etcli.Run(context.Background(), root, etcli.Options{
		Args: args, Stdout: &stdout, Stderr: &stderr,
	})
	fmt.Printf("%v: exit %d, stdout %d bytes, stderr %q\n", args[1:], code, stdout.Len(), stderr.String())
}
```

<!-- output of examples/errors_test.go -->
```text
[fetch]: exit 1, stdout 0 bytes, stderr "error: connection refused\n"
[fetsh]: exit 2, stdout 0 bytes, stderr "error: unknown subcommand (got fetsh) [in: fetchy]; did you mean fetch?\n"
[--help]: exit 0, stdout 64 bytes, stderr ""
```

A nil `Stdout` or `Stderr` discards what would be written to it.

## Handler errors

A handler's error is returned by `Dispatch` unchanged. `Run` writes
`error: <err.Error()>` to standard error and returns `ExitCodes.HandlerError`.
To write something else, or to give some errors their own exit code, set
`Options.OnHandlerError`. It receives the error and standard error, and
returns a code and true to use that code, or false to use
`ExitCodes.HandlerError`. When the hook is set, `Run` writes no line of its
own, so the hook writes the message.

<!-- from examples/errors_test.go -->
```go
opts := etcli.Options{
	ExitCodes: etcli.ExitCodes{ParseError: 64, HandlerError: 70},
	// The hook replaces the default "error: ..." line, so it writes its own.
	OnHandlerError: func(err error, stderr io.Writer) (int, bool) {
		fmt.Fprintf(stderr, "stock: %v\n", err)
		if errors.Is(err, errNotFound) {
			return 4, true
		}
		return 0, false // use ExitCodes.HandlerError
	},
}
```

<!-- output of examples/errors_test.go -->
```text
[remove bolt]: exit 0, stderr ""
[remove nut]: exit 4, stderr "stock: remove nut: no such item\n"
[remove locked]: exit 70, stderr "stock: the item is locked\n"
[remove]: exit 64, stderr "error: required positional missing: <name>\n"
```

The hook does not apply to a parse error: the last line is still the library's
error line, with the changed code.

## Deprecation warnings

`Run` writes a warning line to standard error when a deprecated command is
matched and for each deprecated flag that appeared, then runs the handler:

```text
warning: '<name>' is deprecated[; use <replacement>][; <message>]
```

`Parse` records the deprecated flags in `Result.DeprecatedFlags`, and neither
`Parse` nor `Dispatch` writes a warning. The commands guide shows [a
deprecated command](commands-and-groups.md#hidden-and-deprecated-commands).

## Related

- [Help](help.md), for what is written to standard output.
- [Testing a CLI](testing-a-cli.md), for checking exit codes and lines.
