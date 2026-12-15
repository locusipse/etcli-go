# Help

The library writes help for every command from the tree. This guide covers
what a page contains, how to shape it, the options of `WriteHelp`, colour, and
the built-in `--version` and `--about`.

The code is [examples/help_test.go](../../examples/help_test.go), a tool
called `mirror`. Its output is checked by `go test ./...`.

## Asking for help

`--help` and `-h` are reserved: they are accepted at every command and are
never flags of the program. A group named with nothing after it is a help
request too, and so is the root with no arguments. `Run` writes the page to
standard output with exit code 0; `Dispatch` writes it to its writer. A leaf
with no handler writes its help when it is matched.

A program that wants a page at another time calls `WriteHelp`.

<!-- from examples/help_test.go -->
```go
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
```

## A page

A page is made of these blocks, each present only when it has something to
show, in this order:

1. The command's path, then its description: `LongDesc`, printed as it is,
   or else `Desc`, indented.
2. `USAGE:`, the path followed by `[flags]` when the command has flags
   visible to it, `<command>` when it has commands, and each positional as
   `<name>`, or `[name]` when optional.
3. `COMMANDS:`, one line per command: its name and aliases, its `Desc`, and a
   deprecation note.
4. `FLAGS:`, the command's flags with those it inherits first: the long
   name, the short name and aliases, the kind or, for a choice, its choices
   (`(fast|safe)`), `(repeatable)` for a list or count, `required`, the
   default, the description and a deprecation note.
5. `FLAG GROUPS:`, then `ENVIRONMENT:`, one line for each flag with an `Env`.
6. `POSITIONAL ARGUMENTS:`, each with its kind, `optional`, its default and its
   description.

<!-- output of examples/help_test.go -->
```text
$ mirror --help
mirror

  Keep two directories the same

USAGE:
  mirror <command>

COMMANDS:
  sync            Copy changes to a remote
$ mirror sync -h
sync

Copy what changed in a directory to a remote.
Nothing is deleted on the remote.

USAGE:
  sync [flags] <source>

FLAGS:
  --remote              (string) required — Where to copy to
  --dir, -d             (path) — Directory to copy from
  --mode                (fast|safe) default="safe" — How careful to be
  --timeout             (duration) default=90s — Give up after this long
  --old                 (bool) — The previous mode (deprecated; use --mode)

ENVIRONMENT:
  MIRROR_REMOTE         Run fallback for --remote; Parse/Dispatch env-unaware

POSITIONAL ARGUMENTS:
  <source>        (string) — What to copy
```

The hidden `--debug` is not shown, and the deprecated `--old` is, with its
note. A default is written as the program would write it in a tree: a string
in quotes, a duration in the largest unit that divides it evenly.

## Options

`WriteHelp(w, root, path, opts)` writes the page of the command at `path`, a
list of canonical command names that is empty for the root; a path that names
no command writes the root's page. `HelpOptions` has four fields, and its
zero value leaves hidden commands and flags out, shows deprecated ones, uses
the wide layout and writes no colour:

| Field | Effect |
|---|---|
| `IncludeHidden` | shows hidden commands and flags |
| `ExcludeDeprecated` | leaves out deprecated commands and flags |
| `Width` | when it is more than 0 and at most 48, writes the compact layout: shorter label columns, and each description on its own line. Descriptions are never wrapped |
| `Color` | wraps section headers in bold and command and flag names in cyan |

<!-- from examples/help_test.go -->
```go
fmt.Println("--- IncludeHidden, ExcludeDeprecated")
etcli.WriteHelp(os.Stdout, root, path, etcli.HelpOptions{IncludeHidden: true, ExcludeDeprecated: true})
fmt.Println("--- Width 40")
etcli.WriteHelp(os.Stdout, root, path, etcli.HelpOptions{Width: 40})
```

The first page lists `--debug` and leaves out `--old`; the second is the
compact layout:

<!-- output of examples/help_test.go -->
```text
--- Width 40
sync

Copy what changed in a directory to a remote.
Nothing is deleted on the remote.

USAGE:
  sync [flags] <source>

FLAGS:
  --remote        (string) required
      Where to copy to
  --dir, -d       (path)
      Directory to copy from
  --mode          (fast|safe) default="safe"
      How careful to be
  --timeout       (duration) default=90s
      Give up after this long
  --old           (bool)
      The previous mode (deprecated; use --mode)

ENVIRONMENT:
  MIRROR_REMOTE   Run fallback for --remote; Parse/Dispatch env-unaware

POSITIONAL ARGUMENTS:
  <source>  (string) — What to copy
```

## Colour

`Run` colours the help it writes when `Options.Color` says so. `Auto`, the
zero value, colours when `Options.StdoutTTY` is true and the environment has
no `NO_COLOR`; `Always` and `Never` force the decision. `Main` sets
`StdoutTTY` from whether standard output is a terminal only when `Stdout` is
nil; a caller that passes its own `Stdout` keeps its own `StdoutTTY`.
`NO_COLOR` is read through `LookupEnv`. Error lines are never coloured.

<!-- from examples/help_test.go -->
```go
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
```

<!-- output of examples/help_test.go -->
```text
NO_COLOR set false: colour true
NO_COLOR set true : colour false
```

## Version and about

`Options.Version` and `Options.About` are the text of two built-ins. When
argv is the program name and exactly one word, `--version` (or `version`,
when the root has no command of that name) writes `Version` and returns the
success code; `--about` (or `about`) writes `About`, or, when `About` is
empty and there is a `Version`, `<root name> <version>`. `--version` is not
handled when `Version` is empty, and `--about` is not handled when both
`About` and `Version` are empty; the word then parses like any other.

<!-- output of examples/help_test.go -->
```text
mirror 1.4.0
mirror 1.4.0, a directory mirror
```

## Related

- [Commands and groups](commands-and-groups.md), for hidden and deprecated
  commands.
- [Errors and exit codes](errors-and-exit-codes.md), for the error line.
