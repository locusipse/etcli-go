# Completions

`WriteCompletion` writes a completion script for bash, zsh or fish from a
command tree. The script completes command names and aliases, the flags of the
command being typed (with those it inherits), the values of `Choice` flags and
file names for `Path` flags and `Path` positionals. zsh and fish show each
command's and flag's `Desc` beside it; bash has no place for descriptions.
Hidden commands and flags are left out; deprecated ones are offered, as help
shows them.

A value is completed in each way it can be typed: after the flag
(`--format <Tab>`), attached (`--format=<Tab>`, `-f<Tab>`), and in bash after
the three words it splits `--format=j` into. After a lone `--` nothing is a
flag or a command any more: only the positionals complete.

A `Completion` hint on a flag or positional goes to the [schema](schema.md),
not to the scripts: they ignore it.

The script depends on the tree alone. It never runs the program, so values a
program knows only at run time, such as host names, are not completed.

## The built-in

Set `Options.Completion` and `Run` adds a command `completion <bash|zsh|fish>`
to the root, which writes the script to `Stdout`. It is off by default. Being
a command of the tree, it shows in help, its own script completes it and
offers the three shells after it, and a missing or unknown shell is a parse
error with etcli-zig's line. The caller's tree is not changed. A root that
already has a command or alias called `completion` keeps it and nothing is
added. The word is a command only where the parser looks for one, so a
positional that reads `completion` on another command stays a positional.

<!-- from examples/completions_test.go -->
```go
etcli.Run(context.Background(), root, etcli.Options{
	Args:       []string{"mirror", "completion", "powershell"},
	Stderr:     os.Stdout,
	Completion: true,
})
```

<!-- output of examples/completions_test.go -->
```text
error: invalid value (expected bash, zsh or fish): <shell> (got powershell)
```

## Writing the script yourself

<!-- from examples/completions_test.go -->
```go
var script bytes.Buffer
if err := etcli.WriteCompletion(&script, root, etcli.Bash); err != nil {
	fmt.Println(err)
	return
}
```

`WriteCompletion` does not modify the tree, is safe to call from several
goroutines, and returns an error only for an invalid `Shell` or a failed write.
It does not call `Check`, and it does not need to: every name and choice is
quoted for the shell and compared as text, never expanded, so a choice such as
`$(cmd)` is offered as written and never run. Use `ParseShell` to turn a name
into a `Shell`.

## Installing the scripts

Each shell looks for completion scripts in its own places. Start a new shell
afterwards.

**bash**: with the bash-completion package, put the script where it loads
completions on demand, named after the command, or source it from
`~/.bashrc`:

```sh
mkdir -p ~/.local/share/bash-completion/completions
mirror completion bash > ~/.local/share/bash-completion/completions/mirror
# or, in ~/.bashrc:
source <(mirror completion bash)
```

**zsh**: put `_mirror` in a directory on `$fpath`, before `compinit` runs in
`~/.zshrc`:

```sh
mkdir -p ~/.zsh/completions
mirror completion zsh > ~/.zsh/completions/_mirror
# in ~/.zshrc, before compinit:
fpath=(~/.zsh/completions $fpath)
```

Or, in `~/.zshrc` after `compinit`: `source <(mirror completion zsh)`.

**fish**: save it in fish's completions folder, or load it for one session:

```sh
mirror completion fish > ~/.config/fish/completions/mirror.fish
mirror completion fish | source
```

A package installs them into the system-wide equivalents
(`share/bash-completion/completions`, `share/zsh/site-functions`,
`share/fish/vendor_completions.d`).

## What the shells do with files

A `Path` flag and a `Path` positional complete file names. In bash a folder
gets its slash and no space after it, so Tab can step into it, and a name with
a space stays one word. Installing the script does not take file completion
away from a command whose positionals are paths, as it would if every value
were left to the script. A `String` flag or positional offers nothing, as in
etcli-zig.

## Differences from etcli-zig

These scripts are written by etcli-go. They are not etcli-zig's, and the two
differ on purpose in these ways:

| etcli-zig | etcli-go |
|---|---|
| Aliases of commands are not offered, and a command typed by an alias is not followed. | Aliases are offered and followed. |
| A `.path` positional offers nothing, and a `files` hint on a positional offers nothing. | A `Path` positional completes file names, one slot at a time. |
| `bash` has no `-o default` or `compopt`: a path flag does not enter folders. | `compopt -o filenames` runs before file names are offered. |
| The walk of the line is a variable called `path`, which empties `$PATH` in zsh. | The variable is `node`. |
| `--` is not special. | `--` ends the flags and commands. |
| A hint says what a value offers: fixed values, files, directories, dynamic. Positionals take fixed values. | The tree's `Completion` hints are recorded by `WriteSchema` and not used by the scripts. A `Choice` flag completes its choices, a `Path` flag or positional completes files, and the `completion` built-in's shell argument completes `bash zsh fish`. There is no directories-only completion and no fixed values on a positional of your own. |
| `cli.Completion.dynamic` runs the program on Tab. | Not supported: the scripts never run the program. |
| `scriptWithOptions` can include hidden entries. | `WriteCompletion` takes no options: hidden entries are never offered. |
| A `completion` command the program writes itself. | `Options.Completion`, a built-in command, since Go has no compile-time generation. `WriteCompletion` and `ParseShell` serve a program that writes its own. |
| Fish: `commandline -opc`, and the walk runs once for each completion line. | Fish: `commandline -xpc`, with `-opc` as the fallback for older fish, and the walk runs once per command line. |

## What is tested

The scripts are run in the real shells when they are installed: bash and zsh
complete the command lines of `completion_behaviour_test.go`, fish those it
lists, and the scripts are pinned in `testdata/completion/`. zsh's own
`compadd`, `_describe` and `_files` are replaced by small functions in that
run. `completion_zsh_test.go` runs the real ones behind a pty, and is skipped
where zsh cannot open one.
