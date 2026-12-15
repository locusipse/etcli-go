# Flags and arguments

This guide covers everything a command can accept: flags of each kind,
defaults and required flags, choices, counts, lists, negation, the
environment, flag groups, positional arguments, the rest of the line,
validators and durations.

The code is [examples/flags_test.go](../../examples/flags_test.go). Its
transcripts are checked by `go test ./...`; each prints `exit N` after a
command that fails, and writes standard error where standard output is.

## Terms

- A **flag** is a named option: `--port 8080`. Its **long name** starts with
  `--`; it may also have a one-letter **short name** (`-p`) and **aliases**,
  other long names that mean the same flag.
- A **positional** is a value identified by its place: in `copy a b`, `a` is
  the first positional.
- A flag's **kind** says what its value is, and so what Go type the handler's
  field has.

## Kinds

| `Kind` | Accepts | Field type | Notes |
|---|---|---|---|
| `Bool` | no value, or `=true` or `=false` | `bool` | `--no-<name>` sets it to false |
| `String` | any text | `string` | the zero value of `Kind` |
| `Int` | the text `strconv.ParseInt` accepts in base 10 with 64 bits: digits with an optional leading `-` or `+` | `int64` | |
| `Float` | the text `strconv.ParseFloat` accepts with 64 bits, such as `1.5`, `1e3`, `inf` or `nan` | `float64` | |
| `Duration` | `500ms`, `10m`, `1h`, or bare seconds | `time.Duration` | units `ns`, `us`, `ms`, `s`, `m`, `h` |
| `Path` | any text | `string` | |
| `Choice` | one of `Choices` | `string` | flags only, not positionals |

The `serve` command of the example declares one flag of each kind. It also
shows a count, a list, an alias and a required flag:

<!-- from examples/flags_test.go -->
```go
serve := etcli.Cmd{
	Name: "serve",
	Desc: "Start the service",
	Flags: []etcli.Flag{
		{Long: "--name", Aliases: []string{"--service"}, Required: true, Desc: "Service name"},
		{Long: "--host", Env: "FLAGDEMO_HOST", Desc: "Address to bind"},
		{Long: "--port", Short: 'p', Kind: etcli.Int, Default: int64(8000), ValueName: "PORT", Desc: "Port to listen on"},
		{Long: "--ratio", Kind: etcli.Float, Default: 0.5, Desc: "Share of traffic to sample"},
		{Long: "--timeout", Kind: etcli.Duration, Default: 30 * time.Second, Desc: "Request timeout"},
		{Long: "--config", Short: 'c', Kind: etcli.Path, Desc: "Configuration file"},
		{Long: "--log-format", Kind: etcli.Choice, Choices: []string{"text", "json", "logfmt"}, Default: "text", Desc: "Log line format"},
		{Long: "--color", Kind: etcli.Bool, Default: true, Desc: "Colour the logs"},
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Count: true, Desc: "More output; repeat for more"},
		{Long: "--tag", Short: 't', List: true, Desc: "Tag to attach; repeatable"},
	},
```

Its handler's struct has one field for each flag:

<!-- from examples/flags_test.go -->
```go
type serveArgs struct {
	Name      string        // required
	Host      *string       // absent unless given
	Port      int64         // has a default
	Ratio     float64       // has a default
	Timeout   time.Duration // has a default
	Config    *string       // a path, absent unless given
	LogFormat string        // a choice with a default
	Color     bool          // has a default
	Verbose   int           // a count
	Tag       []string      // a list
}
```

With only the required flag given, every other field holds its default, or is
nil for the two optional flags:

<!-- output of examples/flags_test.go -->
```text
$ flagdemo serve --name api
name       api
host       (none)
port       8000
ratio      0.5
timeout    30s
config     (none)
log-format text
color      true
verbose    0
tag        []
```

And with everything set:

<!-- output of examples/flags_test.go -->
```text
$ flagdemo serve --service api -p 8080 --ratio=0.25 --timeout 2m -c app.toml --log-format json --no-color -vvv -t a --tag=b -tc
name       api
host       (none)
port       8080
ratio      0.25
timeout    2m0s
config     app.toml
log-format json
color      false
verbose    3
tag        [a b c]
```

A field is named from the flag: `--log-format` is `LogFormat`. Only the first
letter of each part is capitalised, so `--json` is `Json`, not `JSON`; a tag
binds another name. [Handlers and typed arguments](handlers-and-typed-arguments.md)
has the rule.

## Writing values on the command line

A flag that takes a value accepts it in these forms, and `Parse` and `Run`
read them the same way:

| Form | Example |
|---|---|
| Separate | `--port 9`, `-p 9` |
| Long with `=` | `--port=9` |
| Short, attached | `-p9` |

Flags may come before, between or after positionals. A scalar flag given
twice is an error (`flag specified more than once`); only list and count
flags repeat. Boolean flags take no value, but `--color=true` and
`--color=false` are accepted, and any other value is an error. Several
boolean short flags can be bundled, as in `-vvv`.

`--` ends the flags: every token after it is a positional, even if it starts
with `-`. A token such as `-5` is read as a number when the next positional is
an `Int`; as a flag's value it is read normally (`--port=-3`).

<!-- output of examples/flags_test.go -->
```text
$ tool show --port 9 1
port 9, color true, timeout 30s, level 1
$ tool show --port=9 1
port 9, color true, timeout 30s, level 1
$ tool show -p 9 1
port 9, color true, timeout 30s, level 1
$ tool show -p9 1
port 9, color true, timeout 30s, level 1
$ tool show 1 --no-color
port 8000, color false, timeout 30s, level 1
$ tool show 1 --color=false
port 8000, color false, timeout 30s, level 1
$ tool show 1 --color=maybe
error: invalid value: --color (got maybe)
exit 2
$ tool show -5
port 8000, color true, timeout 30s, level -5
$ tool show --port=-3 -- -5
port -3, color true, timeout 30s, level -5
```

## Defaults, required flags and optional fields

What a handler sees for a flag depends on how it is declared:

| Declaration | Field type | When the flag is absent |
|---|---|---|
| `Default: int64(8000)` | `int64` | the default |
| `Required: true` | `int64` | parse error `required flag missing` |
| neither | `*int64` | nil |

A `Default` has the Go type of the kind: `bool`, `string`, `int64`,
`float64`, `time.Duration`, and `string` for a path or a choice. Any other
type, such as `8000` where `int64(8000)` is wanted, is a defect `Check`
reports, as is a flag that is both required and defaulted. A bool flag with
neither gives a `*bool`; give booleans a default unless the program needs to
tell "not given" from "false".

<!-- output of examples/flags_test.go -->
```text
$ flagdemo serve
error: required flag missing: --name
exit 2
$ flagdemo serve --name api --port http
error: invalid value: --port (got http)
exit 2
```

## Choices

A `Choice` flag accepts only its `Choices`. `Check` requires a non-empty list
without duplicates or empty entries, made of letters, digits and `- _ . / @ % + , =`,
and containing the default. A near miss gets a suggestion, and help shows the
choices where it shows the kind (`(text|json|logfmt)`):

<!-- output of examples/flags_test.go -->
```text
$ flagdemo serve --name api --log-format jsn
error: invalid value: --log-format (got jsn); did you mean json?
exit 2
```

A positional cannot be a `Choice`; use a `String` positional with a
[validator](#validators).

## Negation

Every boolean flag `--name` also accepts `--no-name`, which sets it to
false. This makes a boolean with a default of true useful:

<!-- from examples/flags_test.go -->
```go
{Long: "--color", Kind: etcli.Bool, Default: true, Desc: "Colour the logs"},
```

`--no-color` turns it off, as in the transcripts above. `Check` rejects a
tree in which another flag is named like a generated `--no-` form. A count
flag has no `--no-` form.

## Counts

<!-- from examples/flags_test.go -->
```go
{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Count: true, Desc: "More output; repeat for more"},
```

A count flag takes no value and counts how often it appears: `-v` is 1, and
`-vvv`, `-v -v -v` and `--verbose --verbose -v` are 3. The field is an `int`
that starts at 0. A count flag must have kind `Bool`, and cannot also be a
list, required or defaulted, or have a `ValueName`.

## Lists

<!-- from examples/flags_test.go -->
```go
{Long: "--tag", Short: 't', List: true, Desc: "Tag to attach; repeatable"},
```

A list flag may repeat; every value is collected, in order, into a
`[]string` that is nil when the flag is absent. The kind of a list flag is
`String`, `Path` or `Choice`, and a list takes no default. A list has no
limit on its length.

## Names, aliases and short forms

`Check` enforces these rules:

- A long name is `--` followed by letters, digits and hyphens.
- A short name is one ASCII letter or digit.
- `--help` and `-h` are reserved: the parser uses them for help on every
  command.
- Along the path from the root to a leaf, every long name, alias and short
  letter is unique, inherited flags included.
- No two flags or positionals of a command give the same field name.

Aliases fill the same field, so `--service api` sets `Name`; help lists
them (`--name, --service`). A mistyped flag gets a suggestion from the names
the command accepts:

<!-- output of examples/flags_test.go -->
```text
$ flagdemo serve --name api --colour
error: unknown flag (got --colour); did you mean --color?
exit 2
$ flagdemo serve --name api --port 1 --port 2
error: flag specified more than once: --port
exit 2
```

## Environment variables

`Env` names an environment variable that `Run` uses when the flag is absent
from the command line. `Run` reads it only when `Options.LookupEnv` is set;
`Main` sets it to `os.LookupEnv` only when it is nil. Without it, the environment is never read.

<!-- from examples/flags_test.go -->
```go
login := etcli.Cmd{
	Name: "login",
	Flags: []etcli.Flag{
		{Long: "--token", Required: true, Env: "FLAGDEMO_TOKEN", Desc: "Access token"},
		{Long: "--host", Default: "localhost", Env: "FLAGDEMO_HOST", Desc: "Address to log in to"},
	},
```

The order of precedence is the command line, then the environment, then the
default, then the `required flag missing` error. The environment satisfies a
required flag. A value from the environment goes through the normal parser,
so a bad value fails there like one from the command line.

<!-- output of examples/flags_test.go -->
```text
$ [login], environment read: false
error: required flag missing: --token
$ [login], environment read: true
token s3cret host example.org
$ [login --host ::1], environment read: false
error: required flag missing: --token
$ [login --host ::1], environment read: true
token s3cret host ::1
```

A program that calls `Parse` itself does not get the fallback: `Parse` and
`Dispatch` never read the environment. `WithEnv` returns argv with the
fallbacks inserted, for `Parse(root, WithEnv(root, argv, lookup))`; it does
not change its argument.

<!-- output of examples/flags_test.go -->
```text
required flag missing: --token
<nil>
[flagdemo login --token s3cret --host example.org]
```

Help lists each variable under `ENVIRONMENT:`.

## Flag groups

A flag group states a rule about several flags of one command:

<!-- from examples/flags_test.go -->
```go
FlagGroups: []etcli.FlagGroup{
	{Name: "format", Mode: etcli.RequiredExactlyOne, Flags: []string{"--json", "--csv"}, Desc: "Output format"},
	{Name: "target", Mode: etcli.MutuallyExclusive, Flags: []string{"--out", "--stdout"}, Desc: "Where to write"},
},
```

| `Mode` | Rule |
|---|---|
| `MutuallyExclusive` | at most one of the flags |
| `RequiredOne` | at least one |
| `RequiredExactlyOne` | exactly one |

Members are the canonical long names of flags visible at the command,
inherited ones included. A flag counts as given when it appears on the
command line, whatever its value; through `Run`, a value filled from the
environment counts too. Only the matched leaf's own groups are enforced.

<!-- output of examples/flags_test.go -->
```text
$ reports export --json
exported
$ reports export
error: flag group violation: format (required_exactly_one) [--json, --csv] [in: reports export]
exit 2
$ reports export --json --csv
error: flag group violation: format (required_exactly_one) [--json, --csv] [in: reports export]
exit 2
$ reports export --csv --out r.csv --stdout
error: flag group violation: target (mutually_exclusive) [--out, --stdout] [in: reports export]
exit 2
```

The error lists the members that appeared, or every member when none did.
Help lists the groups under `FLAG GROUPS:`:

<!-- output of examples/flags_test.go -->
```text
FLAG GROUPS:
  format              exactly one required: --json, --csv — Output format
  target              mutually exclusive: --out, --stdout — Where to write
```

## Positionals

A positional is declared in order. The first ones are required; an `Optional`
positional may follow them, and `Check` rejects a required positional after
an optional one. A positional's field has the type the same table gives a
flag with the same declaration: the kind's type when it is required or has a
`Default`, and a pointer when it is optional with no default.

## The rest of the line

`Rest` names a field that collects the positional tokens beyond the declared
ones, as a `[]string`; it implies `AllowExtraPositionals`. Without either, an
extra token is a `too many positional arguments` error.
`AllowUnknownFlags` makes the parser skip a flag it does not know, and the
next token when that does not start with a dash.

<!-- from examples/flags_test.go -->
```go
cp := etcli.Cmd{
	Name: "copy",
	Desc: "Copy a file",
	Positionals: []etcli.Positional{
		{Name: "src", Kind: etcli.Path, Desc: "Source"},
		{Name: "dst", Kind: etcli.Path, Desc: "Destination"},
		{Name: "limit", Kind: etcli.Int, Optional: true, Desc: "Largest size to copy"},
	},
	Rest: "more",
```

<!-- output of examples/flags_test.go -->
```text
$ tool copy a b
a -> b, limit none, more []
$ tool copy a b -5 x y
a -> b, limit -5, more [x y]
$ tool copy a
error: required positional missing: <dst>
exit 2
$ tool copy a b big
error: invalid value: <limit> (got big)
exit 2
$ tool copy a b 3 -- --odd
a -> b, limit 3, more [--odd]
```

## Validators

A `Validator` is a function from the raw text to a message: it returns `""`
to accept and a message to reject. It runs on the text before the kind
conversion, and a rejected value is an `invalid value` error that carries the
message. A flag and a positional each have one.

<!-- from examples/flags_test.go -->
```go
port := func(text string) string {
	if n, err := strconv.Atoi(text); err != nil || n < 1 || n > 65535 {
		return "must be from 1 to 65535"
	}
	return ""
}
```

<!-- output of examples/flags_test.go -->
```text
$ tool listen --port 9000 web
web 9000
$ tool listen --port 0 web
error: invalid value (must be from 1 to 65535): --port (got 0)
exit 2
$ tool listen a/b
error: invalid value (no spaces or slashes): <name> (got a/b)
exit 2
```

## Durations

A `Duration` value is one or more digits, optionally followed by a unit
(`ns`, `us`, `ms`, `s`, `m` or `h`, in lower case), with spaces or tabs
allowed around the unit, and read into a
`time.Duration`. A number with no unit is seconds. Fractions, signs and
compound values such as `1h30m` are invalid. Help writes a default in the
largest unit that divides it evenly, such as `90s` or `10m`.

<!-- output of examples/flags_test.go -->
```text
$ tool show 1 --timeout 90
port 8000, color true, timeout 1m30s, level 1
$ tool show 1 --timeout 250ms
port 8000, color true, timeout 250ms, level 1
$ tool show 1 --timeout 1h30m
error: invalid value: --timeout (got 1h30m)
exit 2
$ tool show 1 --timeout 1.5s
error: invalid value: --timeout (got 1.5s)
exit 2
```

The handler prints `1m30s` because that is how `time.Duration` formats
itself; the syntax accepted on the command line is the one above.

## Related

- [Handlers and typed arguments](handlers-and-typed-arguments.md)
- [Errors and exit codes](errors-and-exit-codes.md)
