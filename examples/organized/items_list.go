package organized

import (
	"context"
	"fmt"

	etcli "github.com/locusipse/etcli-go"
)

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
