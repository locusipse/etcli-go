# Organizing a CLI

A tool with two or three commands fits in one file: the tree, the handlers
and `main`, as in the [quickstart](../quickstart.md). As it grows, that file
fills with handlers that have nothing to do with each other. This guide shows
a layout that keeps each command in its own file and its tests apart from the
domain code, and says what the layout costs.

The example is the package [examples/organized/](../../examples/organized/),
a tool called `stock` that keeps an inventory. `go test ./...` runs its
test; the transcript below is checked by it and prints `exit N` after a
command that fails.

## The rule of thumb

- **Up to three commands:** keep everything in `main.go`, as the quickstart
  does.
- **More than three:** one file per command, in the package that builds the
  tree. A **domain** is the noun the commands act on (`items`, `tags`); a
  **verb** is the command (`list`, `add`).

The package that holds the tree has three jobs: holding what every handler
needs, assembling the command tree from the command files, and, in `main`,
running it. A command file holds one command's declaration and its handler,
and the handler calls into domain code that knows nothing about command
lines.

## The layout

```text
examples/organized/
├── app.go          what every handler needs, and the tree
├── items_list.go   `stock items list`
├── items_add.go    `stock items add`
├── tags_list.go    `stock tags list`
├── inventory.go    domain code: no etcli in it
└── stock/main.go   the program: builds the app and runs the tree
```

No command file imports another, and no file holds state at package level:
the tree is built from an `App` that the caller passes in.

## A command file

Each command file has a function that returns the command, with its handler,
for an `App`:

<!-- from examples/organized/items_list.go -->
```go
type listArgs struct {
	Verbose bool
	Tag     *string
	Low     *int64
}

func listCmd(app *App) etcli.Cmd {
	return etcli.Cmd{
		Name:    "list",
		Aliases: []string{"ls"},
		Desc:    "List items in stock",
		Flags: []etcli.Flag{
			{Long: "--tag", Short: 't', Desc: "Only items with this tag"},
			{Long: "--low", Kind: etcli.Int, Desc: "Only items with fewer than N in stock"},
		},
		Run: etcli.Handle(func(ctx context.Context, a *listArgs) error {
			for _, item := range app.Inventory.Items() {
				if a.Tag != nil && item.Tag != *a.Tag {
					continue
				}
				if a.Low != nil && item.Quantity >= *a.Low {
					continue
				}
				fmt.Fprintf(app.Out, "%-6s %4d  %s\n", item.Name, item.Quantity, item.Tag)
			}
			return nil
		}),
	}
}
```

The handler is a closure over `app`, which carries what every handler needs
besides its arguments. Put configuration, clients and writers there. The
arguments struct is private to the file and has a field for each flag the
command sees, the root's `--verbose` included, even when the handler does not
read it.

A handler that does read an inherited flag uses it like any other field.
`add` reads the root's `--verbose`, and turns a domain error into a message:

<!-- from examples/organized/items_add.go -->
```go
Run: etcli.Handle(func(ctx context.Context, a *addArgs) error {
	item := Item{Name: a.Name, Quantity: a.Quantity, Tag: a.Tag}
	if err := app.Inventory.Add(item); err != nil {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	if a.Verbose {
		fmt.Fprintf(app.Out, "%d items in stock\n", len(app.Inventory.Items()))
	}
	fmt.Fprintf(app.Out, "added %d %s\n", a.Quantity, a.Name)
	return nil
}),
```

## The app and the tree

<!-- from examples/organized/app.go -->
```go
type App struct {
	Out       io.Writer
	Inventory *Inventory
}
```

`Root` assembles the tree from the command files. It is the one place that
shows the whole command line:

<!-- from examples/organized/app.go -->
```go
func Root(app *App) etcli.Cmd {
	return etcli.Cmd{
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
					listCmd(app),
					addCmd(app),
				},
			},
			{
				Name: "tags",
				Desc: "Work with tags",
				Cmds: []etcli.Cmd{
					tagsListCmd(app),
				},
			},
		},
	}
}
```

Because the tree is plain data, `Root` can be called as often as needed: once
in `main`, and once per test with a fresh `App`. `Check` of the assembled tree
checks the files' handlers against their commands together.

## Running it

A program's `main` builds the app and runs the tree. It is in
[examples/organized/stock/](../../examples/organized/stock/main.go), so that
`go run ./examples/organized/stock items list --low 10` runs the example:

<!-- from examples/organized/stock/main.go -->
```go
func main() {
	app := &organized.App{Out: os.Stdout, Inventory: organized.Seeded()}
	etcli.Main(organized.Root(app), etcli.Options{Version: "stock 0.1.0"})
}
```

The tree runs like any other:

<!-- output of examples/organized/organized_test.go -->
```text
$ stock items list --low 10
glue      3  supplies
nut       8  hardware
$ stock items add -v washer 40 --tag hardware
4 items in stock
added 40 washer
$ stock items add bolt 1
error: bolt: item already exists
exit 1
$ stock tags list
hardware
supplies
```

A domain error such as `ErrExists` travels up from `inventory.go` through the
handler, which adds the context, and `Run` turns it into the `error:` line and
exit code 1. A program that wants other codes or messages for some errors sets
`Options.OnHandlerError` ([Errors and exit codes](errors-and-exit-codes.md)).

## What the layout costs

- A command's arguments struct and its declaration live in one file, but the
  tree is assembled in another, so adding a command is two edits: the file
  and the `Cmds` list in `Root`. `Check` does not notice a command file that
  `Root` never calls.
- Nothing ties a command file's `Aliases` or names to the others; a clash is a
  defect `Check` reports when the tree is checked, not a compile error.
- Every handler that sees an inherited flag repeats its field in its own
  struct.

## Related

- [Commands and groups](commands-and-groups.md)
- [Testing a CLI](testing-a-cli.md)
