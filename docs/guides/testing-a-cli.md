# Testing a CLI

Go cannot check a tree when the program compiles, so a program's tests do it.
This guide covers four tests: that the tree is valid (`Check`), that command
lines run as intended with their output and exit codes (`Run` with buffers),
that they parse to the values expected (`Parse`), and that help says what it
should (`WriteHelp`).

The code is [examples/testing_test.go](../../examples/testing_test.go), a
tool called `echo`. These are real tests; `go test ./...` runs them. The
`etcli` package does not import `testing`, and `Run` never calls `os.Exit`, so
nothing here needs a process.

## Build the tree in a function

A handler that prints to `os.Stdout` can only be tested by capturing the
process's output. Build the tree in a function that takes the writer the
handlers print to, and a test can read what they wrote:

<!-- from examples/testing_test.go -->
```go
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
```

A tree is plain data: nothing in it is global or generated, and `Parse`,
`Dispatch`, `Run` and `WriteHelp` never change it, so one tree is safe to use
from several goroutines and a test can build as many as it likes. `main`
calls `newEcho(os.Stdout)`.

## Check the tree

<!-- from examples/testing_test.go -->
```go
func TestEchoCheck(t *testing.T) {
	if err := etcli.Check(newEcho(io.Discard)); err != nil {
		t.Fatal(err)
	}
}
```

`Check` returns nil for a valid tree, or a `*etcli.CheckError` that reports
every defect, not the first, each as `check: <command path>: <defect>`, in
the order the tree is walked. A failing `Check` therefore prints the whole
report:

<!-- from examples/testing_test.go -->
```go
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
```

<!-- output of examples/testing_test.go -->
```text
check: tool greet: duplicate flag long name or alias "--times" (or inherited)
check: tool greet: flag "--times" has a default of type string but kind int
check: tool greet: choice flag "--format" must declare Choices
check: tool greet: generated field "Times" collides: flag --times and flag --times
```

`Check` also reports, for each handler, a struct that does not match its
command ([Handlers and typed arguments](handlers-and-typed-arguments.md)).
`Run` panics with the same report when it is given a tree that fails `Check`.

## Run command lines

`Run` takes its arguments and writers in `Options` and returns the exit code.
A table of command lines, each with its code, standard output and standard
error, tests the program as a user sees it:

<!-- from examples/testing_test.go -->
```go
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
```

`Args[0]` is the program name. The codes are the defaults: 0, 2 for a parse
error and 1 for a handler's error ([Errors and exit codes](errors-and-exit-codes.md)).
`Run` reads no environment unless `Options.LookupEnv` is set, so a test is not
affected by the machine's variables; a test of an environment fallback sets
`LookupEnv` to a function over a map.

## Parse command lines

`Parse` checks a command line against the tree without running anything. It
returns the matched command's path and a pointer to its filled struct, or the
`*ParseError`, so a test can assert on the values or on the kind of error
instead of on text:

<!-- from examples/testing_test.go -->
```go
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
```

## Check help

`WriteHelp` writes a page to any `io.Writer`. A test of the whole page is
brittle, since the layout belongs to the library; a test that a flag or a
description appears is not.

<!-- from examples/testing_test.go -->
```go
func TestEchoHelp(t *testing.T) {
	var help bytes.Buffer
	if err := etcli.WriteHelp(&help, newEcho(io.Discard), []string{"say"}, etcli.HelpOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help.String(), "--upper") {
		t.Errorf("the help of say does not list --upper:\n%s", help.String())
	}
}
```

## Related

- [Errors and exit codes](errors-and-exit-codes.md)
- [Organizing a CLI](organizing-a-cli.md), where each test builds its own app.
