package examples_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	etcli "github.com/locusipse/etcli-go"
)

func Example_errors() {
	type fetchArgs struct {
		Verbose bool
		Retries int64
		Json    *bool
		Csv     *bool
		URL     string `etcli:"url"`
	}
	type loginArgs struct {
		Verbose bool
		Token   string
	}

	root := etcli.Cmd{
		Name:  "fetchy",
		Flags: []etcli.Flag{{Long: "--verbose", Kind: etcli.Bool, Default: false}},
		Cmds: []etcli.Cmd{
			{
				Name: "fetch",
				Flags: []etcli.Flag{
					{Long: "--retries", Kind: etcli.Int, Default: int64(3)},
					{Long: "--json", Kind: etcli.Bool},
					{Long: "--csv", Kind: etcli.Bool},
				},
				FlagGroups: []etcli.FlagGroup{
					{Name: "format", Mode: etcli.MutuallyExclusive, Flags: []string{"--json", "--csv"}},
				},
				Positionals: []etcli.Positional{{Name: "url"}},
				Run:         etcli.Handle(func(ctx context.Context, a *fetchArgs) error { return nil }),
			},
			{
				Name:  "login",
				Flags: []etcli.Flag{{Long: "--token", Required: true}},
				Run:   etcli.Handle(func(ctx context.Context, a *loginArgs) error { return nil }),
			},
		},
	}

	for _, line := range []string{
		"fetch --retrys 2 u",
		"fetch u --retries",
		"fetch u --retries x",
		"login",
		"fetch",
		"fetch a b",
		"fetsh u",
		"--verbose",
		"fetch u --retries 1 --retries 2",
		"fetch u --json --csv",
	} {
		_, err := etcli.Parse(root, append([]string{"fetchy"}, strings.Fields(line)...))
		var perr *etcli.ParseError
		if errors.As(err, &perr) {
			fmt.Printf("%-28s %s\n", perr.Kind, perr)
		}
	}
	// Output:
	// unknown_flag                 unknown flag (got --retrys); did you mean --retries?
	// missing_value                flag missing value: --retries
	// invalid_value                invalid value: --retries (got x)
	// missing_required             required flag missing: --token
	// missing_required_positional  required positional missing: <url>
	// too_many_positionals         too many positional arguments (got b)
	// unknown_subcommand           unknown subcommand (got fetsh) [in: fetchy]; did you mean fetch?
	// missing_subcommand           missing subcommand [in: fetchy]
	// duplicate_flag               flag specified more than once: --retries
	// flag_group_violation         flag group violation: format (mutually_exclusive) [--json, --csv] [in: fetchy fetch]
}

func Example_errorsLine() {
	type exitArgs struct{}

	root := etcli.Cmd{
		Name: "fetchy",
		Cmds: []etcli.Cmd{{
			Name: "fetch",
			Run: etcli.Handle(func(ctx context.Context, a *exitArgs) error {
				return errors.New("connection refused")
			}),
		}},
	}

	// Parse returns a *ParseError; FormatError writes it as the runner does.
	_, err := etcli.Parse(root, []string{"fetchy", "fetsh"})
	var line bytes.Buffer
	etcli.FormatError(&line, err)
	fmt.Printf("%q\n", line.String())

	// Run writes to the two writers it is given and returns the exit code.
	for _, args := range [][]string{{"fetchy", "fetch"}, {"fetchy", "fetsh"}, {"fetchy", "--help"}} {
		var stdout, stderr bytes.Buffer
		code := etcli.Run(context.Background(), root, etcli.Options{
			Args: args, Stdout: &stdout, Stderr: &stderr,
		})
		fmt.Printf("%v: exit %d, stdout %d bytes, stderr %q\n", args[1:], code, stdout.Len(), stderr.String())
	}
	// Output:
	// "error: unknown subcommand (got fetsh) [in: fetchy]; did you mean fetch?\n"
	// [fetch]: exit 1, stdout 0 bytes, stderr "error: connection refused\n"
	// [fetsh]: exit 2, stdout 0 bytes, stderr "error: unknown subcommand (got fetsh) [in: fetchy]; did you mean fetch?\n"
	// [--help]: exit 0, stdout 64 bytes, stderr ""
}

var errNotFound = errors.New("no such item")

func Example_errorsExitCodes() {
	type fetchArgs struct {
		Name string
	}

	root := etcli.Cmd{
		Name: "stock",
		Cmds: []etcli.Cmd{{
			Name:        "remove",
			Positionals: []etcli.Positional{{Name: "name"}},
			Run: etcli.Handle(func(ctx context.Context, a *fetchArgs) error {
				if a.Name == "bolt" {
					return nil
				}
				if a.Name == "locked" {
					return errors.New("the item is locked")
				}
				return fmt.Errorf("remove %s: %w", a.Name, errNotFound)
			}),
		}},
	}

	opts := etcli.Options{
		ExitCodes: etcli.ExitCodes{ParseError: 64, HandlerError: 70},
		// The hook replaces the default "error: ..." line, so it writes its own.
		OnHandlerError: func(err error, stderr io.Writer) (int, bool) {
			fmt.Fprintf(stderr, "stock: %v\n", err)
			if errors.Is(err, errNotFound) {
				return 4, true
			}
			return 0, false // use ExitCodes.HandlerError
		},
	}
	for _, args := range [][]string{
		{"stock", "remove", "bolt"},
		{"stock", "remove", "nut"},
		{"stock", "remove", "locked"},
		{"stock", "remove"},
	} {
		var stderr bytes.Buffer
		opts.Args, opts.Stderr = args, &stderr
		code := etcli.Run(context.Background(), root, opts)
		fmt.Printf("%v: exit %d, stderr %q\n", args[1:], code, stderr.String())
	}
	// Output:
	// [remove bolt]: exit 0, stderr ""
	// [remove nut]: exit 4, stderr "stock: remove nut: no such item\n"
	// [remove locked]: exit 70, stderr "stock: the item is locked\n"
	// [remove]: exit 64, stderr "error: required positional missing: <name>\n"
}
