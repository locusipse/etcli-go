package examples_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	etcli "github.com/locusipse/etcli-go"
)

// completionTree is the tree the completions guide prints scripts for.
func completionTree() etcli.Cmd {
	return etcli.Cmd{
		Name: "mirror",
		Cmds: []etcli.Cmd{
			{
				Name: "sync",
				Flags: []etcli.Flag{
					{Long: "--mode", Kind: etcli.Choice, Choices: []string{"fast", "safe"}},
					{Long: "--dir", Kind: etcli.Path},
				},
			},
		},
	}
}

func Example_completions() {
	root := completionTree()
	var script bytes.Buffer
	if err := etcli.WriteCompletion(&script, root, etcli.Bash); err != nil {
		fmt.Println(err)
		return
	}
	for _, l := range strings.Split(script.String(), "\n") {
		if strings.HasPrefix(l, "complete ") {
			fmt.Println(l)
		}
	}

	etcli.Run(context.Background(), root, etcli.Options{
		Args:       []string{"mirror", "completion", "powershell"},
		Stderr:     os.Stdout,
		Completion: true,
	})
	// Output:
	// complete -F _mirror 'mirror'
	// error: invalid value (expected bash, zsh or fish): <shell> (got powershell)
}
