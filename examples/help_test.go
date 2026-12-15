package examples_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	etcli "github.com/locusipse/etcli-go"
)

type syncArgs struct {
	Remote  string
	Dir     *string
	Mode    string
	Timeout time.Duration
	Debug   *bool
	Old     *bool
	Source  string
}

// helpTree is the tree the help guide prints.
func helpTree() etcli.Cmd {
	return etcli.Cmd{
		Name: "mirror",
		Desc: "Keep two directories the same",
		Cmds: []etcli.Cmd{
			{
				Name: "sync",
				Desc: "Copy changes to a remote",
				LongDesc: "Copy what changed in a directory to a remote.\n" +
					"Nothing is deleted on the remote.",
				Flags: []etcli.Flag{
					{Long: "--remote", Required: true, Env: "MIRROR_REMOTE", Desc: "Where to copy to"},
					{Long: "--dir", Short: 'd', Kind: etcli.Path, Desc: "Directory to copy from"},
					{Long: "--mode", Kind: etcli.Choice, Choices: []string{"fast", "safe"}, Default: "safe", Desc: "How careful to be"},
					{Long: "--timeout", Kind: etcli.Duration, Default: 90 * time.Second, Desc: "Give up after this long"},
					{Long: "--debug", Kind: etcli.Bool, Hidden: true, Desc: "Print internals"},
					{Long: "--old", Kind: etcli.Bool, Deprecated: &etcli.Deprecation{Replacement: "--mode"}, Desc: "The previous mode"},
				},
				Positionals: []etcli.Positional{{Name: "source", Desc: "What to copy"}},
				Run:         etcli.Handle(func(ctx context.Context, a *syncArgs) error { return nil }),
			},
		},
	}
}

func Example_help() {
	root := helpTree()
	run(root, "--help")
	run(root, "sync", "-h")
	// Output:
	// $ mirror --help
	// mirror
	//
	//   Keep two directories the same
	//
	// USAGE:
	//   mirror <command>
	//
	// COMMANDS:
	//   sync            Copy changes to a remote
	// $ mirror sync -h
	// sync
	//
	// Copy what changed in a directory to a remote.
	// Nothing is deleted on the remote.
	//
	// USAGE:
	//   sync [flags] <source>
	//
	// FLAGS:
	//   --remote              (string) required — Where to copy to
	//   --dir, -d             (path) — Directory to copy from
	//   --mode                (fast|safe) default="safe" — How careful to be
	//   --timeout             (duration) default=90s — Give up after this long
	//   --old                 (bool) — The previous mode (deprecated; use --mode)
	//
	// ENVIRONMENT:
	//   MIRROR_REMOTE         Run fallback for --remote; Parse/Dispatch env-unaware
	//
	// POSITIONAL ARGUMENTS:
	//   <source>        (string) — What to copy
}

func Example_helpOptions() {
	root := helpTree()
	path := []string{"sync"}

	fmt.Println("--- IncludeHidden, ExcludeDeprecated")
	etcli.WriteHelp(os.Stdout, root, path, etcli.HelpOptions{IncludeHidden: true, ExcludeDeprecated: true})
	fmt.Println("--- Width 40")
	etcli.WriteHelp(os.Stdout, root, path, etcli.HelpOptions{Width: 40})

	var colored bytes.Buffer
	etcli.WriteHelp(&colored, root, nil, etcli.HelpOptions{Color: true})
	fmt.Printf("--- Color\n%q\n", colored.String())
	// Output:
	// --- IncludeHidden, ExcludeDeprecated
	// sync
	//
	// Copy what changed in a directory to a remote.
	// Nothing is deleted on the remote.
	//
	// USAGE:
	//   sync [flags] <source>
	//
	// FLAGS:
	//   --remote              (string) required — Where to copy to
	//   --dir, -d             (path) — Directory to copy from
	//   --mode                (fast|safe) default="safe" — How careful to be
	//   --timeout             (duration) default=90s — Give up after this long
	//   --debug               (bool) — Print internals
	//
	// ENVIRONMENT:
	//   MIRROR_REMOTE         Run fallback for --remote; Parse/Dispatch env-unaware
	//
	// POSITIONAL ARGUMENTS:
	//   <source>        (string) — What to copy
	// --- Width 40
	// sync
	//
	// Copy what changed in a directory to a remote.
	// Nothing is deleted on the remote.
	//
	// USAGE:
	//   sync [flags] <source>
	//
	// FLAGS:
	//   --remote        (string) required
	//       Where to copy to
	//   --dir, -d       (path)
	//       Directory to copy from
	//   --mode          (fast|safe) default="safe"
	//       How careful to be
	//   --timeout       (duration) default=90s
	//       Give up after this long
	//   --old           (bool)
	//       The previous mode (deprecated; use --mode)
	//
	// ENVIRONMENT:
	//   MIRROR_REMOTE   Run fallback for --remote; Parse/Dispatch env-unaware
	//
	// POSITIONAL ARGUMENTS:
	//   <source>  (string) — What to copy
	// --- Color
	// "mirror\n\n  Keep two directories the same\n\n\x1b[1mUSAGE:\x1b[0m\n  mirror <command>\n\n\x1b[1mCOMMANDS:\x1b[0m\n  \x1b[36msync\x1b[0m            Copy changes to a remote\n"
}

func Example_helpVersion() {
	root := helpTree()
	opts := etcli.Options{
		Args:    []string{"mirror", "--version"},
		Stdout:  os.Stdout,
		Version: "mirror 1.4.0",
		About:   "mirror 1.4.0, a directory mirror",
	}
	etcli.Run(context.Background(), root, opts)
	opts.Args = []string{"mirror", "--about"}
	etcli.Run(context.Background(), root, opts)

	// Colour is for a terminal: StdoutTTY says Stdout is one, and NO_COLOR
	// in the environment turns it off.
	opts = etcli.Options{Args: []string{"mirror", "--help"}, StdoutTTY: true}
	for _, noColor := range []bool{false, true} {
		var out bytes.Buffer
		opts.Stdout = &out
		opts.LookupEnv = func(name string) (string, bool) { return "1", noColor && name == "NO_COLOR" }
		etcli.Run(context.Background(), root, opts)
		fmt.Printf("NO_COLOR set %-5t: colour %t\n", noColor, bytes.Contains(out.Bytes(), []byte("\x1b[")))
	}
	// Output:
	// mirror 1.4.0
	// mirror 1.4.0, a directory mirror
	// NO_COLOR set false: colour true
	// NO_COLOR set true : colour false
}
