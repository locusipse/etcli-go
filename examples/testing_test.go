package examples_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	etcli "github.com/locusipse/etcli-go"
)

type echoArgs struct {
	Upper bool
	Word  string
}

// newEcho builds the tree with the writer its handler prints to, so that a
// test can read what the handler wrote.
func newEcho(out io.Writer) etcli.Cmd {
	return etcli.Cmd{
		Name: "echo",
		Cmds: []etcli.Cmd{{
			Name:        "say",
			Flags:       []etcli.Flag{{Long: "--upper", Kind: etcli.Bool, Default: false}},
			Positionals: []etcli.Positional{{Name: "word"}},
			Run: etcli.Handle(func(ctx context.Context, a *echoArgs) error {
				if a.Word == "silence" {
					return errors.New("nothing to say")
				}
				word := a.Word
				if a.Upper {
					word = strings.ToUpper(word)
				}
				fmt.Fprintln(out, word)
				return nil
			}),
		}},
	}
}

func TestEchoCheck(t *testing.T) {
	if err := etcli.Check(newEcho(io.Discard)); err != nil {
		t.Fatal(err)
	}
}

func TestEchoRun(t *testing.T) {
	tests := []struct {
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{[]string{"say", "hi"}, 0, "hi\n", ""},
		{[]string{"say", "--upper", "hi"}, 0, "HI\n", ""},
		{[]string{"say"}, 2, "", "error: required positional missing: <word>\n"},
		{[]string{"sya", "hi"}, 2, "", "error: unknown subcommand (got sya) [in: echo]; did you mean say?\n"},
		{[]string{"say", "silence"}, 1, "", "error: nothing to say\n"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := etcli.Run(context.Background(), newEcho(&stdout), etcli.Options{
				Args:   append([]string{"echo"}, tt.args...),
				Stdout: &stdout,
				Stderr: &stderr,
			})
			if code != tt.code || stdout.String() != tt.stdout || stderr.String() != tt.stderr {
				t.Errorf("got %d %q %q; want %d %q %q",
					code, stdout.String(), stderr.String(), tt.code, tt.stdout, tt.stderr)
			}
		})
	}
}

func TestEchoParse(t *testing.T) {
	res, err := etcli.Parse(newEcho(io.Discard), []string{"echo", "say", "--upper", "hi"})
	if err != nil {
		t.Fatal(err)
	}
	args := res.Args.(*echoArgs)
	if strings.Join(res.Path, " ") != "say" || !args.Upper || args.Word != "hi" {
		t.Errorf("got path %v, args %+v", res.Path, *args)
	}

	_, err = etcli.Parse(newEcho(io.Discard), []string{"echo", "say", "--loud", "hi"})
	var perr *etcli.ParseError
	if !errors.As(err, &perr) || perr.Kind != etcli.UnknownFlag || perr.Arg != "--loud" {
		t.Errorf("got %v; want an unknown flag --loud", err)
	}
}

func TestEchoHelp(t *testing.T) {
	var help bytes.Buffer
	if err := etcli.WriteHelp(&help, newEcho(io.Discard), []string{"say"}, etcli.HelpOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help.String(), "--upper") {
		t.Errorf("the help of say does not list --upper:\n%s", help.String())
	}
}

func Example_testingCheck() {
	broken := etcli.Cmd{
		Name: "tool",
		Cmds: []etcli.Cmd{{
			Name: "greet",
			Flags: []etcli.Flag{
				{Long: "--times", Kind: etcli.Int, Default: "1"},
				{Long: "--times", Kind: etcli.Int},
				{Long: "--format", Kind: etcli.Choice},
			},
		}},
	}
	fmt.Println(etcli.Check(broken))
	// Output:
	// check: tool greet: duplicate flag long name or alias "--times" (or inherited)
	// check: tool greet: flag "--times" has a default of type string but kind int
	// check: tool greet: choice flag "--format" must declare Choices
	// check: tool greet: generated field "Times" collides: flag --times and flag --times
}
