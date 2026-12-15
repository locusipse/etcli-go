package organized

import (
	"context"
	"fmt"
	"sort"

	etcli "github.com/locusipse/etcli-go"
)

type tagsArgs struct {
	Verbose bool
}

func tagsListCmd(app *App) etcli.Cmd {
	return etcli.Cmd{
		Name: "list",
		Desc: "List the tags in use",
		Run: etcli.Handle(func(ctx context.Context, a *tagsArgs) error {
			seen := map[string]bool{}
			for _, item := range app.Inventory.Items() {
				seen[item.Tag] = true
			}
			tags := make([]string, 0, len(seen))
			for tag := range seen {
				tags = append(tags, tag)
			}
			sort.Strings(tags)
			for _, tag := range tags {
				fmt.Fprintln(app.Out, tag)
			}
			return nil
		}),
	}
}
