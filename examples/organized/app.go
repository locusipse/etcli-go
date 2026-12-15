package organized

import (
	"io"

	etcli "github.com/locusipse/etcli-go"
)

// App is what every handler needs besides its arguments: where to write and
// the domain it works on. The command files take it as a parameter, so no
// file holds state of its own.
type App struct {
	Out       io.Writer
	Inventory *Inventory
}

// Root assembles the command tree from the command files. It is the one
// place that shows the whole command line.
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
