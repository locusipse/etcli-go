# Commands and groups

This guide covers how a program's commands are laid out as a tree: leaves and
groups, names and aliases, hidden and deprecated commands, and flags that
reach the commands below the one that declares them.

The code is [examples/commands_test.go](../../examples/commands_test.go), a
tool called `stock`. Its transcripts are checked by `go test ./...`; each
prints `exit N` after a command that fails.

## Leaves and groups

A tree is made of `etcli.Cmd` values. The root is the program: its `Name` is
the program's name, and it is never matched as a command. Every other command
is one of two things:

- a **leaf** has a `Run` handler, or no `Cmds`. It is what a command line
  names last, and it receives the program's arguments.
- a **group** has `Cmds` and no handler. It only leads to its children.

The `stock` tree has a group, `items`, with two leaves, `add` and `list`:

<!-- from examples/commands_test.go -->
```go
root := etcli.Cmd{
	Name: "stock",
	Desc: "Keep track of what is in stock",
	Flags: []etcli.Flag{
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Default: false, Desc: "Say more"},
	},
	Cmds: []etcli.Cmd{
		{
			Name: "items",
			Desc: "Work with items",
			Cmds: []etcli.Cmd{
				{
					Name:        "add",
					Desc:        "Add an item",
					Positionals: []etcli.Positional{{Name: "name", Desc: "Item name"}},
					Run: etcli.Handle(func(ctx context.Context, a *itemArgs) error {
						fmt.Println("added", a.Name)
						return nil
					}),
				},
				{
					Name:    "list",
					Aliases: []string{"ls"},
					Desc:    "List items",
					Run: etcli.Handle(func(ctx context.Context, a *listArgs) error {
						fmt.Println("verbose:", a.Verbose)
						return nil
					}),
				},
			},
		},
```

A command name is made of letters, digits and hyphens, starts with a letter
or digit, and does not end in a hyphen; `Check` reports any other name.

A group named with nothing after it is a help request, not an error, and so
is the root with no arguments. A leaf with no handler prints its help when it
is matched.

<!-- output of examples/commands_test.go -->
```text
$ stock items
items

  Work with items

USAGE:
  items [flags] <command>

COMMANDS:
  add             Add an item
  list, ls        List items

FLAGS:
  --verbose, -v         (bool) default=false — Say more
$ stock items add bolt
added bolt
```

## Aliases

`Aliases` are other spellings of the command's name. They match the same
command, and the path a parse reports uses the canonical name. Help lists
them after the name (`list, ls`).

<!-- output of examples/commands_test.go -->
```text
$ stock items ls -v
verbose: true
```

Two siblings may not share a name or an alias, and two leaves whose paths are
the same once aliases are resolved are a defect; `Check` reports both.

## Unknown commands

A word that is not one of a group's commands is a parse error, with exit code
2. When a command name is within two edits of the word, the line suggests it.

<!-- output of examples/commands_test.go -->
```text
$ stock itmes list
error: unknown subcommand (got itmes) [in: stock]; did you mean items?
exit 2
```

## Hidden and deprecated commands

`Hidden` leaves a command out of its parent's help unless the help is
written with `HelpOptions.IncludeHidden`; it still runs.

`Deprecated` marks a command that still runs. Help shows the note beside the
command, and `Run` writes a warning line to standard error before it calls the
handler. A deprecation needs a `Message`, a `Replacement`, or both.

<!-- from examples/commands_test.go -->
```go
{
	Name:       "purge",
	Desc:       "Remove everything",
	Deprecated: &etcli.Deprecation{Replacement: "items remove"},
```

<!-- output of examples/commands_test.go -->
```text
$ stock debug
state dumped
$ stock purge
warning: 'purge' is deprecated; use items remove
purged
```

The root's help lists `purge` with its note and leaves `debug`, which is
hidden, out:

<!-- output of examples/commands_test.go -->
```text
COMMANDS:
  items           Work with items
  purge           Remove everything (deprecated; use items remove)
```

`Dispatch` and `Parse` do not warn; they report the deprecated flags of a
parse in `Result.DeprecatedFlags` and leave the command to the program.

## Flags that reach the commands below

A flag declared on a command is visible at that command and at every command
below it. The `--verbose` flag of `stock` is accepted by `items list`, as in
`stock items ls -v` above, and is shown in the help of `items`. Each
handler's struct needs a field for every flag visible at its command,
inherited ones included; `Check` reports a missing field. See [handlers and
typed arguments](handlers-and-typed-arguments.md).

Along the path from the root to a leaf, every long name, alias and short
letter is unique, inherited flags included; `Check` reports a repeat.

## Related

- [Flags and arguments](flags-and-arguments.md)
- [Organizing a CLI](organizing-a-cli.md), for a tree that outgrows one file.
