package etcli_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/locusipse/etcli-go"
)

type runArgs struct {
	Profile *string
	Global  *bool
	Name    *string
	Mode    *string
	Count   *int64
	Verbose *bool
	Dry     *bool
	Dir     *string
	Ledger  *string
	Tag     []string
	Level   int
	Old     *string
	Older   *bool
	Target  *string
}

// runCalls records what handlers saw.
type runCalls struct {
	args  *runArgs
	err   error
	calls int
}

func runTree(c *runCalls) etcli.Cmd {
	handler := etcli.Handle(func(ctx context.Context, a *runArgs) error {
		c.calls++
		c.args = a
		return c.err
	})
	return etcli.Cmd{
		Name: "tool",
		Flags: []etcli.Flag{
			{Long: "--profile", Env: "TOOL_PROFILE"},
			{Long: "--global", Short: 'g', Kind: etcli.Bool, Env: "TOOL_GLOBAL"},
		},
		Cmds: []etcli.Cmd{
			{
				Name:    "go",
				Aliases: []string{"g2"},
				Flags: []etcli.Flag{
					{Long: "--name", Short: 'n', Env: "TOOL_NAME"},
					{Long: "--mode", Kind: etcli.Choice, Choices: []string{"fast", "slow"}, Env: "TOOL_MODE"},
					{Long: "--count", Kind: etcli.Int, Env: "TOOL_COUNT"},
					{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Env: "TOOL_VERBOSE"},
					{Long: "--dry", Kind: etcli.Bool},
					{Long: "--dir", Env: "TOOL_DIR"},
					{Long: "--ledger", Env: "TOOL_LEDGER"},
					{Long: "--tag", List: true, Env: "TOOL_TAG"},
					{Long: "--level", Short: 'l', Kind: etcli.Bool, Count: true, Env: "TOOL_LEVEL"},
					{Long: "--old", Deprecated: &etcli.Deprecation{Message: "gone", Replacement: "--name"}},
					{Long: "--older", Kind: etcli.Bool, Deprecated: &etcli.Deprecation{Message: "also gone"}},
				},
				FlagGroups: []etcli.FlagGroup{
					{Name: "where", Mode: etcli.RequiredExactlyOne, Flags: []string{"--dir", "--ledger"}},
				},
				Positionals: []etcli.Positional{{Name: "target", Optional: true}},
				Run:         handler,
			},
			{Name: "old", Deprecated: &etcli.Deprecation{Replacement: "go"}, Run: handler},
			{Name: "nohandler", Desc: "No handler"},
			{
				Name: "grp",
				Desc: "A group",
				Cmds: []etcli.Cmd{{Name: "leaf", Flags: []etcli.Flag{{Long: "--zone", Env: "TOOL_ZONE", Required: true}}}},
			},
		},
	}
}

func envOf(m map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) { v, ok := m[name]; return v, ok }
}

type runResult struct {
	code           int
	stdout, stderr string
}

func doRun(root etcli.Cmd, opts etcli.Options, args ...string) runResult {
	var out, errb bytes.Buffer
	opts.Args = append([]string{"tool"}, args...)
	opts.Stdout, opts.Stderr = &out, &errb
	code := etcli.Run(context.Background(), root, opts)
	return runResult{code, out.String(), errb.String()}
}

func TestRunTreeIsValid(t *testing.T) {
	if err := etcli.Check(runTree(&runCalls{})); err != nil {
		t.Fatal(err)
	}
}

func TestRunExitCodes(t *testing.T) {
	t.Run("success is 0", func(t *testing.T) {
		c := &runCalls{}
		if r := doRun(runTree(c), etcli.Options{}, "go", "--dir", "d"); r.code != 0 || r.stderr != "" || c.calls != 1 {
			t.Errorf("%+v calls=%d", r, c.calls)
		}
	})
	t.Run("a parse error is 2, on stderr only", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{}, "go", "--bogus")
		if r.code != 2 || r.stdout != "" || r.stderr != "error: unknown flag (got --bogus)\n" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("a handler error is 1 and error: text", func(t *testing.T) {
		c := &runCalls{err: errors.New("it broke")}
		r := doRun(runTree(c), etcli.Options{}, "go", "--dir", "d")
		if r.code != 1 || r.stderr != "error: it broke\n" || r.stdout != "" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("help is 0 on stdout", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{}, "grp")
		if r.code != 0 || !strings.HasPrefix(r.stdout, "grp\n") || r.stderr != "" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("a leaf without a handler writes its help", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{}, "nohandler")
		if r.code != 0 || !strings.HasPrefix(r.stdout, "nohandler\n\n  No handler\n") {
			t.Errorf("%+v", r)
		}
	})
	t.Run("changed codes", func(t *testing.T) {
		opts := etcli.Options{ExitCodes: etcli.ExitCodes{Success: 10, ParseError: 64, HandlerError: 70}}
		if r := doRun(runTree(&runCalls{}), opts, "go", "--dir", "d"); r.code != 10 {
			t.Errorf("success: %d", r.code)
		}
		if r := doRun(runTree(&runCalls{}), opts, "--bogus"); r.code != 64 {
			t.Errorf("parse error: %d", r.code)
		}
		if r := doRun(runTree(&runCalls{err: io.EOF}), opts, "go", "--dir", "d"); r.code != 70 {
			t.Errorf("handler error: %d", r.code)
		}
		if r := doRun(runTree(&runCalls{}), opts, "--version"); r.code != 64 {
			t.Errorf("without a version --version is parsed normally: %d", r.code)
		}
		opts.Version = "1.0"
		if r := doRun(runTree(&runCalls{}), opts, "--version"); r.code != 10 {
			t.Errorf("version: %d", r.code)
		}
		if r := doRun(runTree(&runCalls{}), opts, "grp"); r.code != 10 {
			t.Errorf("help: %d", r.code)
		}
	})
	t.Run("a hook sets the code and the text", func(t *testing.T) {
		c := &runCalls{err: errors.New("denied")}
		opts := etcli.Options{OnHandlerError: func(err error, w io.Writer) (int, bool) {
			io.WriteString(w, "custom: "+err.Error()+"\n")
			return 77, true
		}}
		r := doRun(runTree(c), opts, "go", "--dir", "d")
		if r.code != 77 || r.stderr != "custom: denied\n" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("a hook that gives no code leaves the default", func(t *testing.T) {
		c := &runCalls{err: errors.New("denied")}
		opts := etcli.Options{OnHandlerError: func(err error, w io.Writer) (int, bool) { return 0, false }}
		r := doRun(runTree(c), opts, "go", "--dir", "d")
		if r.code != 1 || r.stderr != "" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("a hook is not called without an error", func(t *testing.T) {
		called := false
		opts := etcli.Options{OnHandlerError: func(error, io.Writer) (int, bool) { called = true; return 5, true }}
		doRun(runTree(&runCalls{}), opts, "go", "--dir", "d")
		if called {
			t.Error("hook called")
		}
	})
}

func TestRunBuiltins(t *testing.T) {
	opts := etcli.Options{Version: "tool 1.2.3"}
	for _, arg := range []string{"--version", "version"} {
		if r := doRun(runTree(&runCalls{}), opts, arg); r.code != 0 || r.stdout != "tool 1.2.3\n" || r.stderr != "" {
			t.Errorf("%s: %+v", arg, r)
		}
	}
	for _, arg := range []string{"--about", "about"} {
		if r := doRun(runTree(&runCalls{}), opts, arg); r.stdout != "tool tool 1.2.3\n" {
			t.Errorf("%s with a version only: %+v", arg, r)
		}
	}
	opts.About = "About the tool."
	if r := doRun(runTree(&runCalls{}), opts, "--about"); r.stdout != "About the tool.\n" || r.code != 0 {
		t.Errorf("about: %+v", r)
	}
	t.Run("only as the sole argument", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), opts, "-g", "--version")
		if r.code != 2 || r.stdout != "" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("without text the token is parsed normally", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{}, "--version")
		if r.code != 2 || r.stderr != "error: missing subcommand [in: tool]\n" {
			t.Errorf("--version: %+v", r)
		}
		if r := doRun(runTree(&runCalls{}), etcli.Options{}, "about"); r.stderr != "error: unknown subcommand (got about) [in: tool]\n" {
			t.Errorf("about: %+v", r)
		}
	})
	t.Run("a command of the tree is not shadowed", func(t *testing.T) {
		tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "version", Desc: "d"}, {Name: "about", Aliases: []string{"x"}}}}
		r := doRun(tree, etcli.Options{Version: "9", About: "a"}, "version")
		if !strings.HasPrefix(r.stdout, "version\n") {
			t.Errorf("version command: %+v", r)
		}
		if r := doRun(tree, etcli.Options{Version: "9", About: "a"}, "about"); !strings.HasPrefix(r.stdout, "about\n") {
			t.Errorf("about command: %+v", r)
		}
		if r := doRun(tree, etcli.Options{Version: "9"}, "--version"); r.stdout != "9\n" {
			t.Errorf("--version still works: %+v", r)
		}
	})
	t.Run("a bare __complete is not special", func(t *testing.T) {
		if r := doRun(runTree(&runCalls{}), etcli.Options{}, "__complete", "--x"); r.code != 2 {
			t.Errorf("%+v", r)
		}
	})
}

// TestRunEnvironment covers the environment fallback: which flags are filled,
// when a flag counts as present, how values are parsed, group partners and
// bare groups.
func TestRunEnvironment(t *testing.T) {
	env := func(kv ...string) etcli.Options {
		m := map[string]string{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return etcli.Options{LookupEnv: envOf(m)}
	}
	t.Run("fills an absent flag; argv wins", func(t *testing.T) {
		c := &runCalls{}
		r := doRun(runTree(c), env("TOOL_NAME", "from-env", "TOOL_PROFILE", "p-env", "TOOL_DIR", "d"), "go", "--profile", "p-argv")
		if r.code != 0 {
			t.Fatalf("%+v", r)
		}
		if *c.args.Name != "from-env" || *c.args.Profile != "p-argv" {
			t.Errorf("Name=%v Profile=%v", *c.args.Name, *c.args.Profile)
		}
	})
	t.Run("a flag of an ancestor is filled too", func(t *testing.T) {
		c := &runCalls{}
		doRun(runTree(c), env("TOOL_PROFILE", "p", "TOOL_GLOBAL", "true", "TOOL_DIR", "d"), "go")
		if c.args == nil || *c.args.Profile != "p" || !*c.args.Global {
			t.Errorf("%+v", c.args)
		}
	})
	t.Run("every spelling in argv counts as present", func(t *testing.T) {
		for _, argv := range [][]string{
			{"go", "--name", "a"}, {"go", "--name=a"}, {"go", "-n", "a"}, {"go", "-na"},
		} {
			c := &runCalls{}
			doRun(runTree(c), env("TOOL_NAME", "env", "TOOL_DIR", "d"), argv...)
			if c.args == nil || *c.args.Name != "a" {
				t.Errorf("%v: Name = %v", argv, c.args)
			}
		}
	})
	t.Run("the value of another flag does not count as presence", func(t *testing.T) {
		c := &runCalls{}
		doRun(runTree(c), env("TOOL_NAME", "env", "TOOL_DIR", "d"), "go", "--profile", "--name")
		if c.args == nil || *c.args.Name != "env" || *c.args.Profile != "--name" {
			t.Errorf("%+v", c.args)
		}
	})
	t.Run("bool, count and list values", func(t *testing.T) {
		c := &runCalls{}
		r := doRun(runTree(c), env("TOOL_VERBOSE", "false", "TOOL_TAG", "a,b", "TOOL_LEVEL", "whatever", "TOOL_DIR", "d"), "go")
		if r.code != 0 {
			t.Fatalf("%+v", r)
		}
		if *c.args.Verbose || len(c.args.Tag) != 1 || c.args.Tag[0] != "a,b" || c.args.Level != 1 {
			t.Errorf("Verbose=%v Tag=%v Level=%d", *c.args.Verbose, c.args.Tag, c.args.Level)
		}
	})
	t.Run("a bool must be true or false", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), env("TOOL_VERBOSE", "yes", "TOOL_DIR", "d"), "go")
		if r.code != 2 || r.stderr != "error: invalid value: --verbose (got yes)\n" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("a value goes through the parser", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), env("TOOL_MODE", "medium", "TOOL_DIR", "d"), "go")
		if r.code != 2 || !strings.Contains(r.stderr, "invalid value: --mode (got medium)") {
			t.Errorf("%+v", r)
		}
		r = doRun(runTree(&runCalls{}), env("TOOL_COUNT", "x", "TOOL_DIR", "d"), "go")
		if r.code != 2 || !strings.Contains(r.stderr, "invalid value: --count (got x)") {
			t.Errorf("%+v", r)
		}
	})
	t.Run("an env value satisfies a required flag", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), env("TOOL_ZONE", "z"), "grp", "leaf")
		if r.code != 0 {
			t.Errorf("%+v", r)
		}
		r = doRun(runTree(&runCalls{}), etcli.Options{}, "grp", "leaf")
		if r.stderr != "error: required flag missing: --zone\n" {
			t.Errorf("without the environment: %+v", r)
		}
	})
	t.Run("a group partner in argv wins over the environment", func(t *testing.T) {
		c := &runCalls{}
		r := doRun(runTree(c), env("TOOL_LEDGER", "L"), "go", "--dir", "D")
		if r.code != 0 || c.args.Ledger != nil || *c.args.Dir != "D" {
			t.Errorf("%+v ledger=%v", r, c.args)
		}
		c = &runCalls{}
		r = doRun(runTree(c), env("TOOL_LEDGER", "L"), "go")
		if r.code != 0 || *c.args.Ledger != "L" {
			t.Errorf("without the partner: %+v", r)
		}
		r = doRun(runTree(&runCalls{}), env("TOOL_LEDGER", "L", "TOOL_DIR", "D"), "go")
		if r.code != 2 || !strings.Contains(r.stderr, "flag group violation: where (required_exactly_one) [--dir, --ledger]") {
			t.Errorf("both from the environment: %+v", r)
		}
	})
	t.Run("a bare group shows its help", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), env("TOOL_ZONE", "z", "TOOL_PROFILE", "p"), "grp")
		if r.code != 0 || !strings.HasPrefix(r.stdout, "grp\n") {
			t.Errorf("%+v", r)
		}
		r = doRun(runTree(&runCalls{}), env("TOOL_PROFILE", "p"))
		if r.code != 0 || !strings.HasPrefix(r.stdout, "tool\n") {
			t.Errorf("bare root: %+v", r)
		}
	})
	t.Run("no lookup, no environment", func(t *testing.T) {
		c := &runCalls{}
		doRun(runTree(c), etcli.Options{}, "go", "--dir", "d")
		if c.args.Name != nil {
			t.Error("the environment was read")
		}
	})
}

func TestRunDeprecationWarnings(t *testing.T) {
	r := doRun(runTree(&runCalls{}), etcli.Options{}, "old")
	if r.stderr != "warning: 'old' is deprecated; use go\n" || r.code != 0 {
		t.Errorf("command: %+v", r)
	}
	r = doRun(runTree(&runCalls{}), etcli.Options{}, "go", "--dir", "d", "--older", "--old", "x")
	want := "warning: '--old' is deprecated; use --name; gone\nwarning: '--older' is deprecated; also gone\n"
	if r.stderr != want {
		t.Errorf("flags, in declaration order:\n got %q\nwant %q", r.stderr, want)
	}
	r = doRun(runTree(&runCalls{}), etcli.Options{}, "go", "--dir", "d")
	if r.stderr != "" {
		t.Errorf("none used: %q", r.stderr)
	}
	t.Run("a parse error warns of nothing", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{}, "go", "--old", "x", "--bogus")
		if strings.Contains(r.stderr, "warning") {
			t.Errorf("%q", r.stderr)
		}
	})
	t.Run("the canonical name is used for an alias", func(t *testing.T) {
		tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
			Name:  "go",
			Flags: []etcli.Flag{{Long: "--a", Aliases: []string{"--b"}, Deprecated: &etcli.Deprecation{Message: "m"}}},
		}}}
		if r := doRun(tree, etcli.Options{}, "go", "--b", "v"); r.stderr != "warning: '--a' is deprecated; m\n" {
			t.Errorf("%q", r.stderr)
		}
	})
	t.Run("a deprecated ancestor warns of nothing", func(t *testing.T) {
		tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
			Name:       "grp",
			Deprecated: &etcli.Deprecation{Message: "m"},
			Cmds:       []etcli.Cmd{{Name: "leaf"}},
		}}}
		if r := doRun(tree, etcli.Options{}, "grp", "leaf"); r.stderr != "" {
			t.Errorf("%q", r.stderr)
		}
	})
	t.Run("Parse and Dispatch stay quiet", func(t *testing.T) {
		var out bytes.Buffer
		if err := etcli.Dispatch(context.Background(), runTree(&runCalls{}), []string{"tool", "old"}, &out); err != nil || out.Len() != 0 {
			t.Errorf("%v %q", err, out.String())
		}
	})
}

func TestRunColor(t *testing.T) {
	const bold = "\x1b[1m"
	cases := []struct {
		name  string
		opts  etcli.Options
		color bool
	}{
		{"auto without a terminal", etcli.Options{}, false},
		{"auto on a terminal", etcli.Options{StdoutTTY: true}, true},
		{"auto on a terminal with NO_COLOR", etcli.Options{StdoutTTY: true, LookupEnv: envOf(map[string]string{"NO_COLOR": "1"})}, false},
		{"NO_COLOR empty still disables", etcli.Options{StdoutTTY: true, LookupEnv: envOf(map[string]string{"NO_COLOR": ""})}, false},
		{"NO_COLOR unseen without a lookup", etcli.Options{StdoutTTY: true}, true},
		{"NO_COLOR unset", etcli.Options{StdoutTTY: true, LookupEnv: envOf(nil)}, true},
		{"always", etcli.Options{Color: etcli.Always}, true},
		{"always overrides NO_COLOR", etcli.Options{Color: etcli.Always, LookupEnv: envOf(map[string]string{"NO_COLOR": "1"})}, true},
		{"never on a terminal", etcli.Options{Color: etcli.Never, StdoutTTY: true}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, args := range [][]string{{}, {"grp"}, {"go", "-h"}, {"nohandler"}} {
				r := doRun(runTree(&runCalls{}), tc.opts, args...)
				if got := strings.Contains(r.stdout, bold); got != tc.color || r.code != 0 {
					t.Errorf("%v: coloured=%v code=%d, want coloured=%v", args, got, r.code, tc.color)
				}
			}
		})
	}
	t.Run("errors and warnings are never coloured", func(t *testing.T) {
		r := doRun(runTree(&runCalls{}), etcli.Options{Color: etcli.Always}, "go", "--old", "x", "--bogus")
		if strings.Contains(r.stderr, "\x1b[") {
			t.Errorf("%q", r.stderr)
		}
		r = doRun(runTree(&runCalls{}), etcli.Options{Color: etcli.Always}, "old")
		if strings.Contains(r.stderr, "\x1b[") {
			t.Errorf("%q", r.stderr)
		}
	})
	t.Run("Dispatch never colours", func(t *testing.T) {
		var out bytes.Buffer
		_ = etcli.Dispatch(context.Background(), runTree(&runCalls{}), []string{"tool", "grp"}, &out)
		if strings.Contains(out.String(), "\x1b[") || !strings.HasPrefix(out.String(), "grp\n") {
			t.Errorf("%q", out.String())
		}
	})
}

func TestRunIgnoresWriteErrors(t *testing.T) {
	broken := failWriter{}
	code := etcli.Run(context.Background(), runTree(&runCalls{}), etcli.Options{
		Args: []string{"tool", "--bogus"}, Stdout: broken, Stderr: broken,
	})
	if code != 2 {
		t.Errorf("code %d", code)
	}
	code = etcli.Run(context.Background(), runTree(&runCalls{}), etcli.Options{
		Args: []string{"tool", "grp"}, Stdout: broken, Stderr: broken,
	})
	if code != 0 {
		t.Errorf("code %d", code)
	}
	if code := etcli.Run(context.Background(), runTree(&runCalls{}), etcli.Options{Args: []string{"tool", "grp"}}); code != 0 {
		t.Errorf("nil writers: %d", code)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestDispatch(t *testing.T) {
	c := &runCalls{err: errors.New("from the handler")}
	var out bytes.Buffer
	if err := etcli.Dispatch(context.Background(), runTree(c), []string{"tool", "go", "--dir", "d"}, &out); err != c.err {
		t.Errorf("handler error not returned unchanged: %v", err)
	}
	out.Reset()
	err := etcli.Dispatch(context.Background(), runTree(c), []string{"tool", "go", "--bogus"}, &out)
	var pe *etcli.ParseError
	if !errors.As(err, &pe) || out.String() != "error: unknown flag (got --bogus)\n" {
		t.Errorf("%v %q", err, out.String())
	}
	out.Reset()
	if err := etcli.Dispatch(context.Background(), runTree(c), []string{"tool", "go", "-h"}, &out); err != nil || !strings.HasPrefix(out.String(), "go\n") {
		t.Errorf("%v %q", err, out.String())
	}
	out.Reset()
	if err := etcli.Dispatch(context.Background(), runTree(c), []string{"tool", "nohandler"}, &out); err != nil || !strings.HasPrefix(out.String(), "nohandler\n") {
		t.Errorf("%v %q", err, out.String())
	}
	t.Run("does not read the environment", func(t *testing.T) {
		c := &runCalls{}
		_ = etcli.Dispatch(context.Background(), runTree(c), []string{"tool", "go", "--dir", "d"}, &out)
		if c.args.Name != nil {
			t.Error("environment read")
		}
	})
}

// TestMain also serves as the program of TestMainExits.
func TestMain(m *testing.M) {
	if os.Getenv("ETCLI_GO_TEST_MAIN") == "1" {
		root := etcli.Cmd{Name: "prog", Cmds: []etcli.Cmd{
			{Name: "ok", Run: etcli.Handle(func(ctx context.Context, a *struct{}) error { return nil })},
			{Name: "fail", Run: etcli.Handle(func(ctx context.Context, a *struct{}) error { return errors.New("boom") })},
			{Name: "env", Flags: []etcli.Flag{{Long: "--who", Env: "PROG_WHO", Required: true}},
				Run: etcli.Handle(func(ctx context.Context, a *struct{ Who string }) error {
					os.Stdout.WriteString("who=" + a.Who + "\n")
					return nil
				})},
		}}
		etcli.Main(root, etcli.Options{Version: "prog 0.1"})
		return
	}
	os.Exit(m.Run())
}

// TestMainExits runs this test binary as a program that calls Main.
func TestMainExits(t *testing.T) {
	run := func(env []string, args ...string) (string, string, int) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), append([]string{"ETCLI_GO_TEST_MAIN=1"}, env...)...)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		code := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return out.String(), errb.String(), code
	}
	if out, _, code := run(nil, "ok"); code != 0 || out != "" {
		t.Errorf("ok: %d %q", code, out)
	}
	if _, errs, code := run(nil, "fail"); code != 1 || errs != "error: boom\n" {
		t.Errorf("fail: %d %q", code, errs)
	}
	if _, errs, code := run(nil, "nope"); code != 2 || !strings.HasPrefix(errs, "error: unknown subcommand (got nope)") {
		t.Errorf("nope: %d %q", code, errs)
	}
	if out, _, code := run(nil, "--version"); code != 0 || out != "prog 0.1\n" {
		t.Errorf("version: %d %q", code, out)
	}
	if out, _, code := run([]string{"PROG_WHO=me"}, "env"); code != 0 || out != "who=me\n" {
		t.Errorf("environment: %d %q", code, out)
	}
	if out, _, _ := run(nil, "ok", "-h"); strings.Contains(out, "\x1b[") {
		t.Errorf("a pipe is not a terminal: %q", out)
	}
}

func TestRunCompletionBuiltIn(t *testing.T) {
	on := etcli.Options{Completion: true}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		r := doRun(runTree(&runCalls{}), on, "completion", shell)
		if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, "tool") {
			t.Errorf("%s: %+v", shell, r)
		}
	}
	for _, args := range [][]string{{"completion"}, {"completion", "powershell"}, {"completion", "bash", "extra"}} {
		r := doRun(runTree(&runCalls{}), on, args...)
		if r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, "error: ") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	custom := etcli.Options{Completion: true, ExitCodes: etcli.ExitCodes{ParseError: 64, Success: 3}}
	if r := doRun(runTree(&runCalls{}), custom, "completion", "nope"); r.code != 64 {
		t.Errorf("parse error code %d", r.code)
	}
	if r := doRun(runTree(&runCalls{}), custom, "completion", "bash"); r.code != 3 {
		t.Errorf("success code %d", r.code)
	}
}

func TestRunCompletionIsOptIn(t *testing.T) {
	if r := doRun(runTree(&runCalls{}), etcli.Options{}, "completion", "bash"); r.code != 2 || r.stdout != "" {
		t.Errorf("%+v", r)
	}
}

func TestRunCompletionUserCommandWins(t *testing.T) {
	c := &runCalls{}
	root := runTree(c)
	root.Cmds = append(root.Cmds, etcli.Cmd{Name: "completion", Run: etcli.Handle(func(context.Context, *runArgs) error {
		c.calls++
		return nil
	})})
	r := doRun(root, etcli.Options{Completion: true}, "completion")
	if r.code != 0 || c.calls != 1 || r.stdout != "" {
		t.Errorf("%+v, %d calls", r, c.calls)
	}
}
