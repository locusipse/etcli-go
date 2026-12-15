package readme_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	etcli "github.com/locusipse/etcli-go"
)

type greetArgs struct {
	Times int64  // --times, with its default
	Shout *bool  // --shout, absent unless given
	Name  string // <name>
}

var root = etcli.Cmd{
	Name: "tool",
	Cmds: []etcli.Cmd{{
		Name: "greet",
		Desc: "Print a greeting",
		Flags: []etcli.Flag{
			{Long: "--times", Short: 'n', Kind: etcli.Int, Default: int64(1), Desc: "How many times"},
			{Long: "--shout", Kind: etcli.Bool, Desc: "Use capitals"},
		},
		Positionals: []etcli.Positional{{Name: "name", Desc: "Who to greet"}},
		Run: etcli.Handle(func(ctx context.Context, a *greetArgs) error {
			for i := int64(0); i < a.Times; i++ {
				fmt.Println("hello,", a.Name)
			}
			return nil
		}),
	}},
}

func TestTree(t *testing.T) {
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
}

func main() {
	etcli.Main(root, etcli.Options{Version: "tool 0.1.0"})
}

// Example_readme runs the command lines the README shows. Run writes both
// streams to standard output here, so that the example can check them.
func Example_readme() {
	for _, args := range [][]string{
		{"tool", "greet", "-n", "2", "ana"},
		{"tool", "greet"},
		{"tool", "gret", "ana"},
	} {
		fmt.Println("$", strings.Join(args, " "))
		code := etcli.Run(context.Background(), root, etcli.Options{
			Args:   args,
			Stdout: os.Stdout,
			Stderr: os.Stdout,
		})
		if code != 0 {
			fmt.Println("exit", code)
		}
	}
	// Output:
	// $ tool greet -n 2 ana
	// hello, ana
	// hello, ana
	// $ tool greet
	// error: required positional missing: <name>
	// exit 2
	// $ tool gret ana
	// error: unknown subcommand (got gret) [in: tool]; did you mean greet?
	// exit 2
}
