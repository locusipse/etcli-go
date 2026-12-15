package examples_test

import (
	"context"
	"fmt"
	"os"
	"strings"

	etcli "github.com/locusipse/etcli-go"
)

// run runs root on args as a process would and prints what the user would
// see: the command line, the output, with standard error written where
// standard output is, and, when it is not 0, the exit code. The guides'
// transcripts are made with it.
func run(root etcli.Cmd, args ...string) {
	fmt.Printf("$ %s\n", strings.TrimSpace(root.Name+" "+strings.Join(args, " ")))
	code := etcli.Run(context.Background(), root, etcli.Options{
		Args:   append([]string{root.Name}, args...),
		Stdout: os.Stdout,
		Stderr: os.Stdout,
	})
	if code != 0 {
		fmt.Println("exit", code)
	}
}
