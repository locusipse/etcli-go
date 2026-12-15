package examples_test

import (
	"context"
	"fmt"

	etcli "github.com/locusipse/etcli-go"
)

func Example_commands() {
	type itemArgs struct {
		Verbose bool // inherited from the root
		Name    string
	}
	type listArgs struct {
		Verbose bool // inherited from the root
	}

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
			{
				Name:   "debug",
				Desc:   "Dump internal state",
				Hidden: true,
				Run: etcli.Handle(func(ctx context.Context, a *listArgs) error {
					fmt.Println("state dumped")
					return nil
				}),
			},
			{
				Name:       "purge",
				Desc:       "Remove everything",
				Deprecated: &etcli.Deprecation{Replacement: "items remove"},
				Run: etcli.Handle(func(ctx context.Context, a *listArgs) error {
					fmt.Println("purged")
					return nil
				}),
			},
		},
	}

	run(root)
	run(root, "items")
	run(root, "items", "add", "bolt")
	run(root, "items", "ls", "-v")
	run(root, "itmes", "list")
	run(root, "debug")
	run(root, "purge")
	// Output:
	// $ stock
	// stock
	//
	//   Keep track of what is in stock
	//
	// USAGE:
	//   stock [flags] <command>
	//
	// COMMANDS:
	//   items           Work with items
	//   purge           Remove everything (deprecated; use items remove)
	//
	// FLAGS:
	//   --verbose, -v         (bool) default=false — Say more
	// $ stock items
	// items
	//
	//   Work with items
	//
	// USAGE:
	//   items [flags] <command>
	//
	// COMMANDS:
	//   add             Add an item
	//   list, ls        List items
	//
	// FLAGS:
	//   --verbose, -v         (bool) default=false — Say more
	// $ stock items add bolt
	// added bolt
	// $ stock items ls -v
	// verbose: true
	// $ stock itmes list
	// error: unknown subcommand (got itmes) [in: stock]; did you mean items?
	// exit 2
	// $ stock debug
	// state dumped
	// $ stock purge
	// warning: 'purge' is deprecated; use items remove
	// purged
}
