package etcli_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/locusipse/etcli-go"
)

type vArgs struct {
	Profile *string
	Global  *bool
	Verbose *bool
	Debug   int
	Out     *string
	Num     *int64
	Ratio   *float64
	Wait    *time.Duration
	Tags    []string
	Mode    *string
	Quiet   *bool
	First   *string
	Second  *string
	Tail    []string
}

// parseTree is the tree the parsing tests read command lines against.
var parseTree = etcli.Cmd{
	Name: "tool",
	Flags: []etcli.Flag{
		{Long: "--profile", Kind: etcli.String},
		{Long: "--global", Short: 'g', Kind: etcli.Bool},
	},
	Cmds: []etcli.Cmd{
		{
			Name:    "task",
			Aliases: []string{"t"},
			Cmds: []etcli.Cmd{
				{
					Name: "add",
					Flags: []etcli.Flag{
						{Long: "--verbose", Short: 'v', Kind: etcli.Bool},
						{Long: "--debug", Short: 'd', Kind: etcli.Bool, Count: true},
						{Long: "--out", Short: 'o', Aliases: []string{"--output"}, Kind: etcli.String},
						{Long: "--num", Short: 'n', Kind: etcli.Int},
						{Long: "--ratio", Kind: etcli.Float},
						{Long: "--wait", Kind: etcli.Duration},
						{Long: "--tags", Short: 't', List: true},
						{Long: "--mode", Kind: etcli.Choice, Choices: []string{"fast", "slow"}},
						{Long: "--quiet", Kind: etcli.Bool, Aliases: []string{"--hush"}},
					},
					Positionals: []etcli.Positional{{Name: "first", Optional: true}, {Name: "second", Optional: true}},
					Rest:        "tail",
					Run:         etcli.Handle(func(ctx context.Context, a *vArgs) error { return nil }),
				},
			},
		},
		{Name: "solo"},
		{Name: "plain", Positionals: []etcli.Positional{{Name: "n", Kind: etcli.Int, Optional: true}}},
		{
			Name: "hasboth",
			Cmds: []etcli.Cmd{{Name: "sub"}},
			Run: etcli.Handle(func(ctx context.Context, a *struct {
				Profile *string
				Global  *bool
			}) error {
				return nil
			}),
		},
	},
}

func fields(line string) []string { return append([]string{"tool"}, strings.Fields(line)...) }

func parseV(t *testing.T, line string) *vArgs {
	t.Helper()
	res, err := etcli.Parse(parseTree, fields("task add "+line))
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return res.Args.(*vArgs)
}

func TestParseTreeIsValid(t *testing.T) {
	if err := etcli.Check(parseTree); err != nil {
		t.Fatal(err)
	}
}

func TestResolution(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		path []string
		help bool
	}{
		{"names", fields("task add"), []string{"task", "add"}, false},
		{"alias gives canonical name", fields("t add"), []string{"task", "add"}, false},
		{"command after a flag", fields("--global task add"), []string{"task", "add"}, false},
		{"command after a positional", fields("foo task add"), []string{"task", "add"}, false},
		{"flag value is not a command", fields("--profile task task add"), []string{"task", "add"}, false},
		{"help for a group", fields("task"), []string{"task"}, true},
		{"help for the root", fields(""), nil, true},
		{"help flag", fields("task add --help"), []string{"task", "add"}, true},
		{"-h wins over errors", fields("task add -h --bogus"), []string{"task", "add"}, true},
		{"help in a flag value", fields("--profile --help task add"), []string{"task", "add"}, true},
		{"help through an alias", fields("t add -h"), []string{"task", "add"}, true},
		{"empty arguments are skipped", []string{"tool", "", "task", "", "add"}, []string{"task", "add"}, false},
		{"leaf with children and a handler matches itself", fields("hasboth"), []string{"hasboth"}, false},
		{"a child name always selects the child", fields("hasboth sub"), []string{"hasboth", "sub"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := etcli.Parse(parseTree, tc.argv)
			if err != nil {
				t.Fatal(err)
			}
			if res.Help != tc.help || !(len(res.Path) == 0 && len(tc.path) == 0 || reflect.DeepEqual(res.Path, tc.path)) {
				t.Errorf("got path %v help %v, want %v %v", res.Path, res.Help, tc.path, tc.help)
			}
		})
	}
}

func TestNoCommandsAfterDoubleDash(t *testing.T) {
	_, err := etcli.Parse(parseTree, fields("solo -- task"))
	var pe *etcli.ParseError
	if !errors.As(err, &pe) || pe.Kind != etcli.TooManyPositionals || pe.Arg != "task" {
		t.Errorf("got %v", err)
	}
	res, err := etcli.Parse(parseTree, fields("task add -- --help -h"))
	if err != nil || res.Help {
		t.Fatalf("got %+v, %v", res, err)
	}
	if a := res.Args.(*vArgs); len(a.Tail) != 0 || *a.First != "--help" || *a.Second != "-h" {
		t.Errorf("args %+v", a)
	}
}

func TestFlagForms(t *testing.T) {
	str := func(s *string) string {
		if s == nil {
			return "<nil>"
		}
		return *s
	}
	t.Run("separate value takes any token", func(t *testing.T) {
		if got := str(parseV(t, "--out --verbose").Out); got != "--verbose" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("inline value", func(t *testing.T) {
		if got := str(parseV(t, "--out=x=y").Out); got != "x=y" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("inline empty value", func(t *testing.T) {
		if got := str(parseV(t, "--out=").Out); got != "" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("empty separate value is kept", func(t *testing.T) {
		res, err := etcli.Parse(parseTree, []string{"tool", "task", "add", "--out", ""})
		if err != nil || str(res.Args.(*vArgs).Out) != "" || res.Args.(*vArgs).Out == nil {
			t.Errorf("got %+v, %v", res, err)
		}
	})
	t.Run("alias", func(t *testing.T) {
		if got := str(parseV(t, "--output=a").Out); got != "a" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("short with value", func(t *testing.T) {
		if got := str(parseV(t, "-o x").Out); got != "x" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("short with attached value", func(t *testing.T) {
		if got := str(parseV(t, "-ovalue").Out); got != "value" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("short equals keeps the equals", func(t *testing.T) {
		if got := str(parseV(t, "-o=json").Out); got != "=json" {
			t.Errorf("Out = %q", got)
		}
	})
	t.Run("bool forms", func(t *testing.T) {
		for line, want := range map[string]bool{
			"--verbose": true, "--verbose=true": true, "--verbose=false": false,
			"--no-verbose": false, "-v": true, "--hush": true, "--no-hush": false, "--no-quiet": false,
		} {
			a := parseV(t, line)
			got := a.Verbose
			if strings.Contains(line, "hush") || strings.Contains(line, "quiet") {
				got = a.Quiet
			}
			if got == nil || *got != want {
				t.Errorf("%s: got %v, want %v", line, got, want)
			}
		}
	})
	t.Run("counts", func(t *testing.T) {
		for line, want := range map[string]int{
			"": 0, "-d": 1, "-ddd": 3, "-d -d -d": 3, "--debug --debug": 2, "-d --debug -d": 3,
			"--debug=false": 1, // a count flag counts any value, as in etcli-zig
		} {
			if got := parseV(t, line).Debug; got != want {
				t.Errorf("%q: Debug = %d, want %d", line, got, want)
			}
		}
	})
	t.Run("bundle of bools and counts", func(t *testing.T) {
		a := parseV(t, "-vdd")
		if a.Verbose == nil || !*a.Verbose || a.Debug != 2 {
			t.Errorf("%+v", a)
		}
	})
	t.Run("lists", func(t *testing.T) {
		a := parseV(t, "--tags a --tags=b -tc -t d")
		if !reflect.DeepEqual(a.Tags, []string{"a", "b", "c", "d"}) {
			t.Errorf("Tags = %v", a.Tags)
		}
	})
	t.Run("values", func(t *testing.T) {
		a := parseV(t, "--num -12 --ratio 1e3 --wait 90 --mode slow")
		if *a.Num != -12 || *a.Ratio != 1000 || *a.Wait != 90*time.Second || *a.Mode != "slow" {
			t.Errorf("%+v", a)
		}
	})
	t.Run("a single dash is a positional", func(t *testing.T) {
		if a := parseV(t, "-"); *a.First != "-" {
			t.Errorf("First = %v", a.First)
		}
	})
}

func TestPositionals(t *testing.T) {
	a := parseV(t, "x --verbose y z w -- -q")
	if *a.First != "x" || *a.Second != "y" || !reflect.DeepEqual(a.Tail, []string{"z", "w", "-q"}) {
		t.Errorf("%+v", a)
	}
	t.Run("negative integers are positionals for an int", func(t *testing.T) {
		res, err := etcli.Parse(parseTree, fields("plain -5"))
		if err != nil || res.Help {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("not for a string", func(t *testing.T) {
		if _, err := etcli.Parse(parseTree, fields("task add -5")); err == nil {
			t.Error("-5 was accepted for a string positional")
		}
	})
	t.Run("other negative numbers need --", func(t *testing.T) {
		if _, err := etcli.Parse(parseTree, fields("plain -1.5")); err == nil {
			t.Error("-1.5 was accepted")
		}
	})
	t.Run("empty positional is skipped", func(t *testing.T) {
		res, err := etcli.Parse(parseTree, []string{"tool", "task", "add", "", "a"})
		if err != nil || *res.Args.(*vArgs).First != "a" {
			t.Errorf("got %+v, %v", res, err)
		}
	})
}

func perr(t *testing.T, root etcli.Cmd, argv []string) *etcli.ParseError {
	t.Helper()
	_, err := etcli.Parse(root, argv)
	var pe *etcli.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("%v: got %v, want a *ParseError", argv, err)
	}
	return pe
}

// orderTree has a required flag, a group and a required positional, to show
// the order the checks run in.
var orderTree = etcli.Cmd{
	Name: "tool",
	Cmds: []etcli.Cmd{{
		Name: "go",
		Flags: []etcli.Flag{
			{Long: "--must", Required: true},
			{Long: "--a", Kind: etcli.Bool},
			{Long: "--b", Kind: etcli.Bool},
		},
		FlagGroups: []etcli.FlagGroup{{Name: "ab", Mode: etcli.RequiredOne, Flags: []string{"--a", "--b"}}},
		Positionals: []etcli.Positional{
			{Name: "p"},
		},
	}},
}

func TestOrderOfChecks(t *testing.T) {
	cases := []struct {
		name string
		argv string
		want etcli.ErrorKind
	}{
		{"token errors come first", "go --bogus", etcli.UnknownFlag},
		{"required flag before group", "go", etcli.MissingRequired},
		{"group before required positional", "go --must m", etcli.FlagGroupViolation},
		{"required positional last", "go --must m --a", etcli.MissingRequiredPositional},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if pe := perr(t, orderTree, fields(tc.argv)); pe.Kind != tc.want {
				t.Errorf("got %v, want %v", pe, tc.want)
			}
		})
	}
	if _, err := etcli.Parse(orderTree, fields("go --must m --b p")); err != nil {
		t.Error(err)
	}
}

func TestFlagGroups(t *testing.T) {
	tree := etcli.Cmd{Name: "tool", Flags: []etcli.Flag{{Long: "--root", Kind: etcli.Bool}}, FlagGroups: []etcli.FlagGroup{
		{Name: "root-group", Mode: etcli.RequiredOne, Flags: []string{"--root"}},
	}, Cmds: []etcli.Cmd{{
		Name: "go",
		Flags: []etcli.Flag{
			{Long: "--x", Short: 'x', Kind: etcli.Bool, Aliases: []string{"--ex"}, Default: false},
			{Long: "--y", Kind: etcli.String},
		},
		FlagGroups: []etcli.FlagGroup{{Name: "xy", Mode: etcli.MutuallyExclusive, Flags: []string{"--x", "--y"}}},
	}}}
	t.Run("every spelling counts as present", func(t *testing.T) {
		for _, x := range []string{"--x", "--ex", "-x", "--x=false", "--no-x", "-xx"} {
			argv := []string{"tool", "go", x, "--y", "v"}
			if x == "-xx" {
				continue // a duplicate, not a group case
			}
			pe := perr(t, tree, argv)
			if pe.Kind != etcli.FlagGroupViolation || !reflect.DeepEqual(pe.GroupFlags, []string{"--x", "--y"}) {
				t.Errorf("%s: got %v", x, pe)
			}
		}
	})
	t.Run("a default is not presence", func(t *testing.T) {
		if _, err := etcli.Parse(tree, fields("go --y v")); err != nil {
			t.Error(err)
		}
	})
	t.Run("the error names the path and the group", func(t *testing.T) {
		pe := perr(t, tree, fields("go --x --y v"))
		if pe.CmdPath != "tool go" || pe.Group != "xy" || pe.GroupMode != etcli.MutuallyExclusive {
			t.Errorf("%+v", pe)
		}
	})
	t.Run("groups of the root are not enforced", func(t *testing.T) {
		if _, err := etcli.Parse(tree, fields("go")); err != nil {
			t.Errorf("%v", err)
		}
	})
	t.Run("members that appeared, or all when none did", func(t *testing.T) {
		g := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
			Name:       "go",
			Flags:      []etcli.Flag{{Long: "--a", Kind: etcli.Bool}, {Long: "--b", Kind: etcli.Bool}, {Long: "--c", Kind: etcli.Bool}},
			FlagGroups: []etcli.FlagGroup{{Name: "one", Mode: etcli.RequiredExactlyOne, Flags: []string{"--a", "--b", "--c"}}},
		}}}
		if pe := perr(t, g, fields("go")); !reflect.DeepEqual(pe.GroupFlags, []string{"--a", "--b", "--c"}) {
			t.Errorf("%v", pe)
		}
		if pe := perr(t, g, fields("go --c --a")); !reflect.DeepEqual(pe.GroupFlags, []string{"--a", "--c"}) {
			t.Errorf("%v", pe)
		}
	})
}

func TestErrorsByKind(t *testing.T) {
	cases := []struct {
		line string
		kind etcli.ErrorKind
		want string
	}{
		{"task add --bogus", etcli.UnknownFlag, "unknown flag (got --bogus)"},
		{"task add --ot", etcli.UnknownFlag, "unknown flag (got --ot); did you mean --out?"},
		{"task add --outt=1", etcli.UnknownFlag, "unknown flag (got --outt=1); did you mean --out?"},
		{"task add -z", etcli.UnknownFlag, "unknown flag (got -z); did you mean -g?"},
		{"task add -vz", etcli.UnknownFlag, "unknown flag (got -vz); did you mean -v?"},
		{"task add -vo", etcli.UnknownFlag, "unknown flag (got -vo); did you mean -v?"},
		{"task add --no-debug", etcli.UnknownFlag, "unknown flag (got --no-debug)"},
		{"task add --out", etcli.MissingValue, "flag missing value: --out"},
		{"task add -o", etcli.MissingValue, "flag missing value: --out"},
		{"task add --num x", etcli.InvalidValue, "invalid value: --num (got x)"},
		{"task add --num 1.5", etcli.InvalidValue, "invalid value: --num (got 1.5)"},
		{"task add --num 9223372036854775808", etcli.InvalidValue, "invalid value: --num (got 9223372036854775808)"},
		{"task add --ratio x", etcli.InvalidValue, "invalid value: --ratio (got x)"},
		{"task add --wait 1h30m", etcli.InvalidValue, "invalid value: --wait (got 1h30m)"},
		{"task add --mode fats", etcli.InvalidValue, "invalid value: --mode (got fats); did you mean fast?"},
		{"task add --mode zzz", etcli.InvalidValue, "invalid value: --mode (got zzz)"},
		{"task add --verbose=2", etcli.InvalidValue, "invalid value: --verbose (got 2)"},
		{"task add --out a --out b", etcli.DuplicateFlag, "flag specified more than once: --out"},
		{"task add -o a --output b", etcli.DuplicateFlag, "flag specified more than once: --out"},
		{"task add -v -v", etcli.DuplicateFlag, "flag specified more than once: --verbose"},
		{"task add --verbose --no-verbose", etcli.DuplicateFlag, "flag specified more than once: --verbose"},
		{"task", etcli.MissingSubcommand, "missing subcommand [in: task]"},
		{"plain 1 2", etcli.TooManyPositionals, "too many positional arguments (got 2)"},
		{"plain x", etcli.InvalidValue, "invalid value: <n> (got x)"},
		{"tsak", etcli.UnknownSubcommand, "unknown subcommand (got tsak) [in: tool]; did you mean task?"},
	}
	for _, tc := range cases {
		t.Run(tc.line, func(t *testing.T) {
			argv := fields(tc.line)
			if tc.line == "task" || tc.line == "tsak" {
				argv = fields(map[string]string{"task": "task -g", "tsak": "tsak"}[tc.line])
			}
			pe := perr(t, parseTree, argv)
			if pe.Kind != tc.kind || pe.Error() != tc.want {
				t.Errorf("got %v (%v), want %v: %s", pe.Error(), pe.Kind, tc.kind, tc.want)
			}
		})
	}
}

func TestSubcommandErrors(t *testing.T) {
	if pe := perr(t, parseTree, nil); pe.Kind != etcli.UnknownSubcommand || pe.CmdPath != "tool" || pe.Arg != "" {
		t.Errorf("empty argv: %+v", pe)
	}
	if pe := perr(t, parseTree, fields("task nope")); pe.Error() != "unknown subcommand (got nope) [in: task]" {
		t.Errorf("%v", pe)
	}
	if pe := perr(t, parseTree, fields("-g")); pe.Kind != etcli.MissingSubcommand || pe.CmdPath != "tool" {
		t.Errorf("flags only: %+v", pe)
	}
	if pe := perr(t, parseTree, fields("--profile p")); pe.Kind != etcli.MissingSubcommand {
		t.Errorf("flag and its value only: %+v", pe)
	}
}

func TestValidatorsRunBeforeConversion(t *testing.T) {
	var seen []string
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
		Name: "go",
		Flags: []etcli.Flag{{Long: "--n", Kind: etcli.Int, Validator: func(s string) string {
			seen = append(seen, s)
			if s == "bad" {
				return "not good"
			}
			return ""
		}}},
		Positionals: []etcli.Positional{{Name: "p", Kind: etcli.Int, Validator: func(s string) string {
			if s == "7" {
				return "seven"
			}
			return ""
		}}},
	}}}
	if pe := perr(t, tree, fields("go --n bad 1")); pe.Error() != "invalid value (not good): --n (got bad)" {
		t.Errorf("%v", pe)
	}
	if pe := perr(t, tree, fields("go --n 1 7")); pe.Error() != "invalid value (seven): <p> (got 7)" {
		t.Errorf("%v", pe)
	}
	if pe := perr(t, tree, fields("go --n x 1")); pe.Message != "" || pe.Kind != etcli.InvalidValue {
		t.Errorf("an accepting validator must not set a message: %+v", pe)
	}
	if !reflect.DeepEqual(seen, []string{"bad", "1", "x"}) {
		t.Errorf("validator saw %v", seen)
	}
}

func TestUnknownFlagsAndExtras(t *testing.T) {
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{
		{Name: "loose", AllowUnknownFlags: true, Positionals: []etcli.Positional{{Name: "w", Optional: true}}},
		{Name: "extra", AllowExtraPositionals: true},
		{Name: "strict"},
	}}
	if _, err := etcli.Parse(tree, fields("loose --zzz val")); err != nil {
		t.Errorf("unknown flag and its value: %v", err)
	}
	if pe := perr(t, struct{ etcli.Cmd }{etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "loose", AllowUnknownFlags: true, Positionals: []etcli.Positional{{Name: "w"}}}}}}.Cmd, fields("loose --zzz word")); pe.Kind != etcli.MissingRequiredPositional {
		t.Errorf("unknown flag swallows the next word: %v", pe)
	}
	if _, err := etcli.Parse(tree, fields("extra a b c")); err != nil {
		t.Error(err)
	}
	if pe := perr(t, tree, fields("strict a")); pe.Kind != etcli.TooManyPositionals {
		t.Error(pe)
	}
}

func TestDeprecatedFlagsSeen(t *testing.T) {
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
		Name: "go",
		Flags: []etcli.Flag{
			{Long: "--old", Short: 'o', Aliases: []string{"--ancient"}, Deprecated: &etcli.Deprecation{Message: "m"}},
			{Long: "--older", Kind: etcli.Bool, Deprecated: &etcli.Deprecation{Replacement: "--x"}},
			{Long: "--new"},
		},
	}}}
	res, err := etcli.Parse(tree, fields("go --older --ancient 1 --new 2"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res.DeprecatedFlags, []string{"--older", "--old"}) {
		t.Errorf("DeprecatedFlags = %v", res.DeprecatedFlags)
	}
	res, _ = etcli.Parse(tree, fields("go --new 2"))
	if len(res.DeprecatedFlags) != 0 {
		t.Errorf("DeprecatedFlags = %v", res.DeprecatedFlags)
	}
}

func TestHiddenAndDeprecatedCommandsStillRun(t *testing.T) {
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{
		{Name: "secret", Hidden: true},
		{Name: "old", Deprecated: &etcli.Deprecation{Message: "gone"}},
	}}
	for _, name := range []string{"secret", "old"} {
		if res, err := etcli.Parse(tree, fields(name)); err != nil || res.Help || res.Path[0] != name {
			t.Errorf("%s: %+v %v", name, res, err)
		}
	}
}

func TestRootIsNeverMatched(t *testing.T) {
	root := etcli.Cmd{Name: "tool", Run: etcli.Handle(func(ctx context.Context, a *struct{}) error { return nil })}
	if pe := perr(t, root, fields("")); pe.Kind != etcli.UnknownSubcommand || pe.CmdPath != "tool" {
		t.Errorf("%+v", pe)
	}
	if pe := perr(t, root, fields("x")); pe.Kind != etcli.UnknownSubcommand || pe.Arg != "x" {
		t.Errorf("%+v", pe)
	}
}

func TestNoPrefixOrCaseMatching(t *testing.T) {
	for _, line := range []string{"ta add", "TASK add", "task add --verb", "task add --VERBOSE"} {
		if _, err := etcli.Parse(parseTree, fields(line)); err == nil {
			t.Errorf("%q was accepted", line)
		}
	}
}

func TestSuggestions(t *testing.T) {
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{
		{Name: "status", Aliases: []string{"st"}},
		{Name: "stash"},
	}}
	cases := map[string]string{
		"statsu": "status", // two edits from status; stash is three away
		"stat":   "status", // the first of the nearest, status before stash
		"sta":    "st",     // st is one edit away
		"stasf":  "stash",
		"zzzzzz": "",
		"qqqq":   "",
	}
	for word, want := range cases {
		pe := perr(t, tree, fields(word))
		if pe.Suggestion != want {
			t.Errorf("%s: suggestion %q, want %q", word, pe.Suggestion, want)
		}
	}
}

func TestParseKeepsNoState(t *testing.T) {
	argv := fields("task add --tags a --tags b x")
	r1, _ := etcli.Parse(parseTree, argv)
	if _, err := etcli.Parse(parseTree, fields("task add --tags z")); err != nil {
		t.Fatal(err)
	}
	if got := r1.Args.(*vArgs).Tags; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("an earlier result changed: %v", got)
	}
}

func TestParseDoesNotChangeArgv(t *testing.T) {
	argv := fields("task add --out x y")
	before := append([]string(nil), argv...)
	_, _ = etcli.Parse(parseTree, argv)
	if !reflect.DeepEqual(argv, before) {
		t.Error("Parse changed argv")
	}
}

// TestNoLimits records that, unlike etcli-zig, nothing caps tokens, list
// items, rest tokens or suggestion length.
func TestNoLimits(t *testing.T) {
	argv := fields("task add")
	for i := 0; i < 2000; i++ {
		argv = append(argv, "--tags", "t", "p")
	}
	res, err := etcli.Parse(parseTree, argv)
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Args.(*vArgs); len(a.Tags) != 2000 || len(a.Tail) != 1998 {
		t.Errorf("Tags %d Tail %d", len(a.Tags), len(a.Tail))
	}
	long := strings.Repeat("a", 300)
	tree := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: long}}}
	if pe := perr(t, tree, fields(long+"b")); pe.Suggestion != long {
		t.Error("a long candidate gets no suggestion")
	}
}

// TestConcurrentParse runs parses of one tree from many goroutines; it is
// meant for go test -race, since Parse keeps no state between calls.
func TestConcurrentParse(t *testing.T) {
	done := make(chan error)
	const workers = 16
	for w := 0; w < workers; w++ {
		go func() {
			var err error
			for i := 0; i < 200 && err == nil; i++ {
				res, perr := etcli.Parse(parseTree, fields("task add --tags a --tags b -dd x y z"))
				if perr != nil {
					err = perr
				} else if a := res.Args.(*vArgs); a.Debug != 2 || len(a.Tags) != 2 || len(a.Tail) != 1 {
					err = errors.New("wrong values")
				}
				var sb strings.Builder
				_ = etcli.WriteHelp(&sb, parseTree, []string{"task", "add"}, etcli.HelpOptions{})
				_ = etcli.WithEnv(parseTree, fields("task add"), func(string) (string, bool) { return "", false })
				_ = etcli.Check(parseTree)
				_ = etcli.Dispatch(context.Background(), parseTree, fields("task add x"), &sb)
				_ = etcli.Run(context.Background(), parseTree, etcli.Options{Args: fields("task add x")})
			}
			done <- err
		}()
	}
	for w := 0; w < workers; w++ {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}
