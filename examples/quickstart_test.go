package examples_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	etcli "github.com/locusipse/etcli-go"
)

type greetArgs struct {
	Times int64  // --times, with its default
	Shout bool   // --shout, with its default
	Name  string // <name>
}

type addArgs struct {
	A int64 // <a>
	B int64 // <b>
}

var root = etcli.Cmd{
	Name: "tool",
	Desc: "A small tool",
	Cmds: []etcli.Cmd{
		{
			Name: "greet",
			Desc: "Print a greeting",
			Flags: []etcli.Flag{
				{Long: "--times", Short: 'n', Kind: etcli.Int, Default: int64(1), Desc: "How many times"},
				{Long: "--shout", Kind: etcli.Bool, Default: false, Desc: "Use capitals"},
			},
			Positionals: []etcli.Positional{{Name: "name", Desc: "Who to greet"}},
			Run: etcli.Handle(func(ctx context.Context, a *greetArgs) error {
				text := "hello, " + a.Name
				if a.Shout {
					text = strings.ToUpper(text)
				}
				for i := int64(0); i < a.Times; i++ {
					fmt.Println(text)
				}
				return nil
			}),
		},
		{
			Name: "add",
			Desc: "Add two integers",
			Positionals: []etcli.Positional{
				{Name: "a", Kind: etcli.Int},
				{Name: "b", Kind: etcli.Int},
			},
			Run: etcli.Handle(func(ctx context.Context, a *addArgs) error {
				fmt.Println(a.A + a.B)
				return nil
			}),
		},
	},
}

func TestTree(t *testing.T) {
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
}

func main() {
	etcli.Main(root, etcli.Options{Version: "tool 0.1.0"})
}

func Example_quickstart() {
	run(root, "--help")
	run(root, "greet", "--help")
	run(root, "greet", "-n", "2", "ana")
	run(root, "add", "2", "40")
	run(root, "greet")
	// Output:
	// $ tool --help
	// tool
	//
	//   A small tool
	//
	// USAGE:
	//   tool <command>
	//
	// COMMANDS:
	//   greet           Print a greeting
	//   add             Add two integers
	// $ tool greet --help
	// greet
	//
	//   Print a greeting
	//
	// USAGE:
	//   greet [flags] <name>
	//
	// FLAGS:
	//   --times, -n           (int) default=1 — How many times
	//   --shout               (bool) default=false — Use capitals
	//
	// POSITIONAL ARGUMENTS:
	//   <name>          (string) — Who to greet
	// $ tool greet -n 2 ana
	// hello, ana
	// hello, ana
	// $ tool add 2 40
	// 42
	// $ tool greet
	// error: required positional missing: <name>
	// exit 2
}
