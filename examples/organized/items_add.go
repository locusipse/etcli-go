package organized

import (
	"context"
	"fmt"

	etcli "github.com/locusipse/etcli-go"
)

type addArgs struct {
	Verbose  bool
	Tag      string
	Name     string
	Quantity int64
}

func addCmd(app *App) etcli.Cmd {
	return etcli.Cmd{
		Name: "add",
		Desc: "Add an item",
		Flags: []etcli.Flag{
			{Long: "--tag", Short: 't', Default: "misc", Desc: "Tag to file it under"},
		},
		Positionals: []etcli.Positional{
			{Name: "name", Desc: "Item name"},
			{Name: "quantity", Kind: etcli.Int, Desc: "How many"},
		},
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
	}
}
