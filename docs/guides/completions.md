# Completions

`WriteCompletion` writes a completion script for bash, zsh or fish from a
command tree. The script completes command names and aliases, the flags of the
command being typed (with those it inherits), the values of `Choice` flags and
file names for `Path` flags. Hidden commands and flags are left out; deprecated
ones are offered, as help shows them.

The script depends on the tree alone. It never runs the program, so values a
program knows only at run time, such as host names, are not completed.

## The built-in

Set `Options.Completion` and `Run` answers `<program> completion <bash|zsh|fish>`
by writing the script to `Stdout`. It is off by default, and a root that has a
command called `completion` keeps it.

<!-- from examples/completions_test.go -->
```go
etcli.Run(context.Background(), root, etcli.Options{
	Args:       []string{"mirror", "completion", "powershell"},
	Stderr:     os.Stdout,
	Completion: true,
})
```

An unknown shell, or a missing one, is a usage error: a line on `Stderr` and
`ExitCodes.ParseError`.

<!-- output of examples/completions_test.go -->
```text
error: unknown shell (got powershell); use bash, zsh or fish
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
Use `ParseShell` to turn a name into a `Shell`.

## Loading a script

```sh
source <(mirror completion bash)      # bash, in ~/.bashrc
source <(mirror completion zsh)       # zsh, in ~/.zshrc after compinit
mirror completion fish | source       # fish, or save it in ~/.config/fish/completions/mirror.fish
```

These scripts are written by etcli-go. They are not etcli-zig's, and the two
may differ.

etcli-zig's dynamic completion, `cli.Completion.dynamic`, is not supported.
There the script asks the program for the values of a flag. Here the scripts
never run the program and offer only the values declared in the tree: a
flag's `Choices`, or file names for a path flag.
