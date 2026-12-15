# Handlers and typed arguments

This guide covers how a command's handler gets its values: the struct that
matches the command, how a field is matched to a flag or positional, the
field types, and how a program that does not use `Run` reads the same struct.

The code is [examples/handlers_test.go](../../examples/handlers_test.go), a
tool called `tasks`. Its transcripts are checked by `go test ./...`.

## A handler and its struct

A command's handler is made with `etcli.Handle`, from a function that takes a
`context.Context` and a pointer to a struct of the program's own:

<!-- from examples/handlers_test.go -->
```go
type assignArgs struct {
	DryRun   bool     // --dry-run, with its default
	Assignee *string  // --assignee, absent unless given
	Label    []string // --label, a list
	Verbose  int      // --verbose, a count
	TaskID   string   `etcli:"task-id"` // <task-id>, bound by a tag
}
```

<!-- from examples/handlers_test.go -->
```go
assign := etcli.Cmd{
	Name: "assign",
	Desc: "Assign a task",
	Flags: []etcli.Flag{
		{Long: "--dry-run", Kind: etcli.Bool, Default: false, Desc: "Show what would change"},
		{Long: "--assignee", Desc: "Who gets the task"},
		{Long: "--label", List: true, Desc: "Label to add; repeatable"},
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Count: true, Desc: "More output"},
	},
	Positionals: []etcli.Positional{{Name: "task-id", Desc: "The task"}},
	Run: etcli.Handle(func(ctx context.Context, a *assignArgs) error {
		who := "nobody"
		if a.Assignee != nil {
			who = *a.Assignee
		}
		fmt.Printf("task %s to %s, labels %v, dry run %t, verbosity %d\n",
			a.TaskID, who, a.Label, a.DryRun, a.Verbose)
		return nil
	}),
}
```

The struct has one exported field per flag visible at the command, inherited
ones included, and per positional. `args` is never nil. The context is the
one given to `Run` (`Main` uses `context.Background()`).

<!-- output of examples/handlers_test.go -->
```text
$ tasks assign T-7
task T-7 to nobody, labels [], dry run false, verbosity 0
$ tasks assign --dry-run --assignee ana --label bug --label ui -vv T-7
task T-7 to ana, labels [bug ui], dry run true, verbosity 2
```

## Which field is which

A field is matched to a flag or positional by name. The name is the flag's
long name without `--`, or the positional's name, in Go's exported form: each
part between hyphens or underscores is capitalised and the separators are
dropped. `--dry-run` gives `DryRun`, `task-id` gives `TaskId`, and `--json`
gives `Json`, not `JSON`.

A field can carry the tag `etcli:"<name>"` to bind another Go name. The
tag is the flag's long name (`etcli:"--task-id"`), or the positional's name
(`etcli:"task-id"`), or the value of `Rest`. A tagged field is bound by its tag
alone: `TaskID` above is bound to `<task-id>`, and the name rule is not
applied to it.

Exported fields that the tree does not name are left at their zero value, and
unexported fields are ignored.

## Field types

The field's type follows from how the flag or positional is declared:

| Declaration | Field type |
|---|---|
| Flag with `List` | `[]string` |
| Flag with `Count` | `int` |
| Flag with a `Default`, or `Required` | the kind's type |
| Any other flag | a pointer to the kind's type |
| Positional that is required or has a `Default` | the kind's type |
| `Optional` positional with no `Default` | a pointer to the kind's type |
| `Rest` | `[]string` |

The kind's type is `bool` for `Bool`, `int64` for `Int`, `float64` for
`Float`, `time.Duration` for `Duration`, and `string` for `String`, `Path` and
`Choice`. The same table is in the documentation of `Handle`
(`go doc github.com/locusipse/etcli-go Handle`).

## Check reports a struct that does not match

Go cannot match a struct to a command when the program compiles, so `Check`
does it: for each command with a handler it reports a flag or positional with
no field, a field of the wrong type, a tag that names nothing, and two fields
bound to the same flag. It also reports a handler whose type parameter is not
a struct and a handler made from a nil function. `Run` calls `Check` and
panics with the report; a program also calls it in a test
([Testing a CLI](testing-a-cli.md)).

<!-- from examples/handlers_test.go -->
```go
type wrongArgs struct {
	DryRun string  // a bool flag wants a bool
	Extra  int     // not named by the tree: left at zero
	Other  *string `etcli:"--other"` // names no flag of the command
}
```

<!-- output of examples/handlers_test.go -->
```text
check: tasks assign: handler: field Other: tag etcli:"--other" names no flag or positional of this command
check: tasks assign: handler: field DryRun has type string; flag --dry-run wants bool
check: tasks assign: handler: flag --assignee has no field; want Assignee of type *string
check: tasks assign: handler: positional task-id has no field; want TaskId of type string
```

`Check` returns a `*etcli.CheckError`, whose `Defects` holds one entry per
defect in the order the tree is walked; its message is those entries, one per
line.

## Without Run

`Run` is for a program that wants the library to write help and errors and to
exit with a code. A program that wants its own output reads the struct itself.

`Parse` reads argv against the tree and returns a `Result`. It calls no
handler, writes nothing and does not read the environment. `Result.Path` holds
the canonical names of the matched commands, without the root, and
`Result.Args` is a pointer to the matched leaf's struct, which the program
asserts to its type; it is nil when the leaf has no handler or when `Help` is
true.

`Dispatch` parses argv, calls the handler with the context it is given and
returns the handler's error unchanged. It writes help and the error line to
the writer it is given, and returns a `*etcli.ParseError` for a parse error.
It does not call `Check`, warn about deprecated commands, colour help or read
the environment.

<!-- from examples/handlers_test.go -->
```go
// Parse fills the struct and returns it without calling the handler.
res, err := etcli.Parse(root, []string{"tasks", "show", "T-7"})
if err != nil {
	fmt.Println(err)
	return
}
args := res.Args.(*showArgs)
fmt.Println(res.Path, args.Id)

// Dispatch calls the handler and returns its error unchanged.
err = etcli.Dispatch(context.Background(), root, []string{"tasks", "show", "T-7"}, os.Stdout)
fmt.Println(err)
```

<!-- output of examples/handlers_test.go -->
```text
[show] T-7
no task T-7
```

## Related

- [Flags and arguments](flags-and-arguments.md), for the kinds.
- [Errors and exit codes](errors-and-exit-codes.md), for a handler's error.
