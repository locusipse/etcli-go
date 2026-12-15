# Quickstart

From nothing to a program with two commands, its help, one error line and
the test that checks its tree, in a few minutes. Every Go snippet here is from
[examples/quickstart_test.go](../examples/quickstart_test.go), which `go test
./...` runs, and every transcript is output that test checks. A transcript
prints `exit N` after a command that fails; the library returns the code and
`Main` passes it to the process.

## Install

etcli-go needs Go 1.22 or newer and nothing else. The repository is private
until its first release, so a program that uses it today takes it from a
local clone with a `replace` directive in its `go.mod`.

```sh
go get github.com/locusipse/etcli-go
```

The package is `etcli`; the examples import it under that name:

<!-- from examples/quickstart_test.go -->
```go
import (
	"context"
	"fmt"
	"strings"
	"testing"

	etcli "github.com/locusipse/etcli-go"
)
```

## The arguments

Each command gets a struct of the program's own. It has one field per flag
and positional of the command, named from the flag or positional, and the
library fills it before it calls the handler.

<!-- from examples/quickstart_test.go -->
```go
type greetArgs struct {
	Times int64  // --times, with its default
	Shout bool   // --shout, with its default
	Name  string // <name>
}

type addArgs struct {
	A int64 // <a>
	B int64 // <b>
}
```

## The tree

A program declares its commands, flags and positionals as one `etcli.Cmd`.
The root is the program: its `Name` is the program's name. A command with a
`Run` handler, or with no `Cmds`, is a leaf; a command with `Cmds` and no
handler is a group.

<!-- from examples/quickstart_test.go -->
```go
var root = etcli.Cmd{
	Name: "tool",
	Desc: "A small tool",
	Cmds: []etcli.Cmd{
		{
			Name: "greet",
			Desc: "Print a greeting",
			Flags: []etcli.Flag{
				{Long: "--times", Short: 'n', Kind: etcli.Int, Default: int64(1), Desc: "How many times"},
				{Long: "--shout", Kind: etcli.Bool, Default: false, Desc: "Use capitals"},
			},
			Positionals: []etcli.Positional{{Name: "name", Desc: "Who to greet"}},
			Run: etcli.Handle(func(ctx context.Context, a *greetArgs) error {
				text := "hello, " + a.Name
				if a.Shout {
					text = strings.ToUpper(text)
				}
				for i := int64(0); i < a.Times; i++ {
					fmt.Println(text)
				}
				return nil
			}),
		},
		{
			Name: "add",
			Desc: "Add two integers",
			Positionals: []etcli.Positional{
				{Name: "a", Kind: etcli.Int},
				{Name: "b", Kind: etcli.Int},
			},
			Run: etcli.Handle(func(ctx context.Context, a *addArgs) error {
				fmt.Println(a.A + a.B)
				return nil
			}),
		},
	},
}
```

`etcli.Handle` makes the handler from a function of `*T`, where `T` is the
arguments struct. A flag with a `Default` gives a plain field; a flag with
neither a default nor `Required` gives a pointer, which is nil when the flag
is absent.

## Run it

`Main` runs the tree on the process: it reads `os.Args`, writes to standard
output and standard error, and exits with the code `Run` returns.

<!-- from examples/quickstart_test.go -->
```go
func main() {
	etcli.Main(root, etcli.Options{Version: "tool 0.1.0"})
}
```

Built as `tool`, the program has generated help at every level:

<!-- output of examples/quickstart_test.go -->
```text
$ tool --help
tool

  A small tool

USAGE:
  tool <command>

COMMANDS:
  greet           Print a greeting
  add             Add two integers
```

<!-- output of examples/quickstart_test.go -->
```text
$ tool greet --help
greet

  Print a greeting

USAGE:
  greet [flags] <name>

FLAGS:
  --times, -n           (int) default=1 — How many times
  --shout               (bool) default=false — Use capitals

POSITIONAL ARGUMENTS:
  <name>          (string) — Who to greet
```

The commands run, and a command line that does not match the tree gets one
error line on standard error and exit code 2:

<!-- output of examples/quickstart_test.go -->
```text
$ tool greet -n 2 ana
hello, ana
hello, ana
$ tool add 2 40
42
$ tool greet
error: required positional missing: <name>
exit 2
```

A handler that returns an error gets `error: <message>` on standard error and
exit code 1. [Errors and exit codes](guides/errors-and-exit-codes.md) covers
both.

## Check the tree

Go cannot check a tree when it compiles. `etcli.Check` walks it and reports
every defect at once: a duplicate flag, a default of the wrong type, a field
missing from a handler's struct. Call it in one test of the program:

<!-- from examples/quickstart_test.go -->
```go
func TestTree(t *testing.T) {
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
}
```

`Run` calls `Check` too and panics with its error when the tree is broken, so
a defect never reaches a user; the test finds it before the program is run.

## Next

- [Commands and groups](guides/commands-and-groups.md): nesting, aliases,
  hidden and deprecated commands, inherited flags.
- [Flags and arguments](guides/flags-and-arguments.md): every kind, lists,
  counts, negation, flag groups, positionals and the environment.
- [Handlers and typed arguments](guides/handlers-and-typed-arguments.md):
  how a struct is matched to a command.
- [Errors and exit codes](guides/errors-and-exit-codes.md),
  [help](guides/help.md), [organizing a CLI](guides/organizing-a-cli.md) and
  [testing a CLI](guides/testing-a-cli.md).
