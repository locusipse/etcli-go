package examples_test

import (
	"fmt"
	"os"

	etcli "github.com/locusipse/etcli-go"
)

// schemaTree is the tree the schema guide writes the schema of.
func schemaTree() etcli.Cmd {
	return etcli.Cmd{
		Name: "mirror",
		Cmds: []etcli.Cmd{
			{
				Name: "sync",
				Desc: "Copy a folder",
				Flags: []etcli.Flag{
					{Long: "--host", Completion: etcli.Completion{Kind: etcli.CompleteDynamic}},
				},
				Doc: etcli.Doc{
					Examples:     []etcli.DocExample{{Title: "Copy", Command: "mirror sync --host box"}},
					ExitStatuses: []etcli.ExitStatus{{Code: 0, Desc: "Success."}},
				},
			},
		},
	}
}

func Example_schema() {
	root := schemaTree()
	if err := etcli.WriteSchema(os.Stdout, root, etcli.SchemaOptions{ExcludeInheritedFlags: true, ExcludeEnv: true}); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println()
	// Output:
	// {"schemaVersion":1,"layout":"flat","root":"mirror","commands":[{"name":"mirror","aliases":[],"hidden":false,"deprecated":null,"path":[],"command":"mirror","summary":"","description":"","subcommands":["sync"],"flags":[],"flagGroups":[],"positionals":[],"docs":{"examples":[],"exitCodes":[],"notes":[],"seeAlso":[],"files":[],"bugs":[],"authors":[],"homepage":"","license":"","copyright":"","version":"","sourceUrl":""}},{"name":"sync","aliases":[],"hidden":false,"deprecated":null,"path":["sync"],"command":"mirror sync","summary":"Copy a folder","description":"Copy a folder","subcommands":[],"flags":[{"long":"--host","aliases":[],"hidden":false,"deprecated":null,"short":null,"kind":"string","choices":[],"list":false,"count":false,"required":false,"source":"local","valueName":"VALUE","default":null,"description":"","completion":{"kind":"dynamic","values":[]}}],"flagGroups":[],"positionals":[],"docs":{"examples":[{"title":"Copy","command":"mirror sync --host box","description":""}],"exitCodes":[{"code":0,"description":"Success."}],"notes":[],"seeAlso":[],"files":[],"bugs":[],"authors":[],"homepage":"","license":"","copyright":"","version":"","sourceUrl":""}}]}
}
