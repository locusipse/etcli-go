package etcli_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/locusipse/etcli-go"
)

type checkRunArgs struct {
	Verbose *bool
	Name    *string
	Target  string
}

// checkBase is a valid tree: a root with one flag, a command with a handler
// that matches its struct, and a command x without a handler, which the
// tests below change to break one rule at a time.
func checkBase() etcli.Cmd {
	return etcli.Cmd{
		Name:  "tool",
		Flags: []etcli.Flag{{Long: "--verbose", Short: 'v', Kind: etcli.Bool}},
		Cmds: []etcli.Cmd{
			{
				Name:        "run",
				Aliases:     []string{"r"},
				Flags:       []etcli.Flag{{Long: "--name"}},
				Positionals: []etcli.Positional{{Name: "target"}},
				Run:         etcli.Handle(func(ctx context.Context, a *checkRunArgs) error { return nil }),
			},
			{Name: "x"},
		},
	}
}

func defects(t *testing.T, root etcli.Cmd) []string {
	t.Helper()
	err := etcli.Check(root)
	if err == nil {
		return nil
	}
	var ce *etcli.CheckError
	if !errors.As(err, &ce) {
		t.Fatalf("Check returned %T, want *CheckError", err)
	}
	if got := strings.Split(err.Error(), "\n"); len(got) != len(ce.Defects) {
		t.Fatalf("message has %d lines for %d defects", len(got), len(ce.Defects))
	}
	return ce.Defects
}

func TestCheckAcceptsValidTree(t *testing.T) {
	if err := etcli.Check(checkBase()); err != nil {
		t.Fatal(err)
	}
}

// TestCheckAcceptsDocAndCompletion checks that a full Doc and every valid
// completion hint pass.
func TestCheckAcceptsDocAndCompletion(t *testing.T) {
	root := checkBase()
	x := &root.Cmds[1]
	x.Flags = []etcli.Flag{
		{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a", "b-c", "d/e@f+g,h=i%j.k_l"}}},
		{Long: "--b", Completion: etcli.Completion{Kind: etcli.CompleteFiles}},
		{Long: "--c", Completion: etcli.Completion{Kind: etcli.CompleteDirectories}},
		{Long: "--d", Completion: etcli.Completion{Kind: etcli.CompleteDynamic}},
	}
	x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"one"}}}}
	x.Doc = etcli.Doc{
		Examples:     []etcli.DocExample{{Command: "tool x"}, {Command: "tool x --a a"}, {Title: "T", Command: "c", Desc: "d"}},
		ExitStatuses: []etcli.ExitStatus{{Code: 0, Desc: "ok"}, {Code: 255, Desc: "max"}},
		SeeAlso:      []string{"a(1)"}, Notes: []string{"n"}, Files: []string{"f"}, Bugs: []string{"b"}, Authors: []string{"a"},
		Homepage: "h", License: "l", Copyright: "c", Version: "v", SourceURL: "s",
	}
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
}

// TestCheckRules has one case per rule of etcli-zig's validate that Check
// takes over (an empty value name cannot arise, see below) and per rule Check
// adds.
func TestCheckRules(t *testing.T) {
	cases := []struct {
		rule   string
		change func(root, x *etcli.Cmd)
		want   string
	}{
		{"VAL-1 command name", func(r, x *etcli.Cmd) { x.Name = "-bad" }, "check: tool -bad: invalid command name"},
		{"VAL-1 empty command name", func(r, x *etcli.Cmd) { x.Name = "" }, "invalid command name"},
		{"VAL-1 trailing hyphen", func(r, x *etcli.Cmd) { x.Name = "bad-" }, "invalid command name"},
		{"VAL-1 character", func(r, x *etcli.Cmd) { x.Name = "ba_d" }, "invalid command name"},
		{"VAL-1 root name", func(r, x *etcli.Cmd) { r.Name = "to ol" }, "check: to ol: invalid command name"},
		{"VAL-2 alias syntax", func(r, x *etcli.Cmd) { x.Aliases = []string{"bad_alias"} }, "invalid command alias"},
		{"VAL-3 alias is the name", func(r, x *etcli.Cmd) { x.Aliases = []string{"x"} }, "duplicates the command name"},
		{"VAL-4 alias twice", func(r, x *etcli.Cmd) { x.Aliases = []string{"a", "a"} }, "duplicate command alias"},
		{"VAL-5 sibling names", func(r, x *etcli.Cmd) { r.Cmds = append(r.Cmds, etcli.Cmd{Name: "x"}) }, `duplicate sub-command name or alias "x" under "tool"`},
		{"VAL-5 sibling alias", func(r, x *etcli.Cmd) { r.Cmds[0].Aliases = []string{"x"} }, "duplicate sub-command"},
		{"VAL-5 alias and alias", func(r, x *etcli.Cmd) { x.Aliases = []string{"r"} }, "duplicate sub-command"},
		{"VAL-6 command deprecation", func(r, x *etcli.Cmd) { x.Deprecated = &etcli.Deprecation{} }, "deprecated command"},
		{"VAL-6 flag deprecation", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--f", Deprecated: &etcli.Deprecation{}}}
		}, "deprecated flag"},
		{"VAL-7 duplicate long", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a"}, {Long: "--a"}} }, `duplicate flag long name or alias "--a"`},
		{"VAL-7 inherited", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--verbose"}} }, `duplicate flag long name or alias "--verbose"`},
		{"VAL-7 alias", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"--verbose"}}} }, "duplicate flag long name"},
		{"VAL-8 negation", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--no-verbose"}} }, "implicit negation"},
		{"VAL-8 negation of an alias", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--f", Kind: etcli.Bool, Aliases: []string{"--g"}}, {Long: "--no-g"}}
		}, "implicit negation"},
		{"VAL-8 hidden counts", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--no-verbose", Hidden: true}} }, "implicit negation"},
		{"VAL-9 short", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Short: 'v'}} }, `duplicate flag short "-v"`},
		{"VAL-10 long without dashes", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "name"}} }, `invalid long flag "name"`},
		{"VAL-10 long name syntax", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a_b"}} }, "invalid long flag"},
		{"VAL-10 bare dashes", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--"}} }, "invalid long flag"},
		{"VAL-11 alias syntax", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"-b"}}} }, "invalid alias"},
		{"VAL-12 alias is the name", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"--a"}}} }, "duplicates the flag name"},
		{"VAL-13 alias twice", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"--b", "--b"}}} }, `duplicate alias "--b"`},
		{"VAL-14 help", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--help"}} }, "reserved by the parser"},
		{"VAL-15 help alias", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"--help"}}} }, "reserved by the parser"},
		{"VAL-16 short h", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Short: 'h'}} }, "-h of flag"},
		{"VAL-17 short character", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Short: '!'}} }, "invalid short form"},
		{"VAL-17 short not ASCII", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Short: 'é'}} }, "invalid short form"},
		{"VAL-18 choice without choices", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice}} }, "must declare Choices"},
		{"VAL-19 choice with value name", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice, Choices: []string{"a"}, ValueName: "V"}}
		}, "cannot set ValueName"},
		{"VAL-20 empty choice", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice, Choices: []string{"a", ""}}}
		}, "empty choice"},
		{"VAL-20 unsafe choice", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice, Choices: []string{"a b"}}}
		}, "unsafe character"},
		{"VAL-20 repeated choice", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice, Choices: []string{"a", "a"}}}
		}, "duplicate choice"},
		{"VAL-21 default not a choice", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Choice, Choices: []string{"a"}, Default: "b"}}
		}, "not one of its choices"},
		{"VAL-22 choices on a string", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Choices: []string{"a"}}} }, "declares Choices"},
		{"VAL-23 count not bool", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Count: true, Kind: etcli.Int}} }, "must have kind Bool"},
		{"VAL-24 count and list", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Count: true, List: true, Kind: etcli.Bool}}
		}, "both Count and List"},
		{"VAL-25 count required", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Count: true, Kind: etcli.Bool, Required: true}}
		}, "cannot be Required"},
		{"VAL-25 count default", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Count: true, Kind: etcli.Bool, Default: true}}
		}, "cannot have a Default"},
		{"VAL-25 count value name", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Count: true, Kind: etcli.Bool, ValueName: "N"}}
		}, "cannot set ValueName"},
		{"VAL-26 list kind", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", List: true, Kind: etcli.Int}} }, "must have kind String, Path or Choice"},
		{"VAL-26 list default", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", List: true, Default: "x"}} }, "list flag \"--a\" cannot have a Default"},
		{"VAL-27 bool value name", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Bool, ValueName: "V"}} }, "bool flag"},
		{"VAL-29 flag default type", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Int, Default: "1"}} }, "default of type string but kind int"},
		{"VAL-29 int is not int64", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Int, Default: 1}} }, "default of type int but kind int"},
		{"VAL-29 duration default is a Duration", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Duration, Default: int64(5)}} }, "kind duration"},
		{"VAL-29 negative duration", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Duration, Default: -time.Second}}
		}, "negative duration"},
		{"VAL-29 positional default type", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Kind: etcli.Int, Optional: true, Default: "1"}}
		}, "positional \"p\" has a default of type string"},
		{"VAL-30 flag required with default", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Required: true, Default: "x"}}
		}, "Required and has a Default"},
		{"VAL-30 positional required with default", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Default: "x"}}
		}, "required and has a default"},
		{"VAL-31 required after optional", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "a", Optional: true}, {Name: "b"}}
		}, `required positional "b" follows an optional`},
		{"VAL-32 positional name", func(r, x *etcli.Cmd) { x.Positionals = []etcli.Positional{{Name: "bad name"}} }, "invalid positional name"},
		{"VAL-33 positional choice", func(r, x *etcli.Cmd) { x.Positionals = []etcli.Positional{{Name: "p", Kind: etcli.Choice}} }, "cannot use kind Choice"},
		{"VAL-34 rest name", func(r, x *etcli.Cmd) { x.Rest = "bad-name" }, "invalid Rest name"},
		{"VAL-35 flag and positional", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--target-id"}}
			x.Positionals = []etcli.Positional{{Name: "target-id"}}
		}, `generated field "TargetId" collides`},
		{"VAL-35 positional and positional", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "a-b"}, {Name: "a_b"}}
		}, "collides"},
		{"VAL-35 flag and flag by case", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--Foo"}, {Long: "--foo"}} }, `generated field "Foo" collides`},
		{"VAL-35 flag and rest", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--rest"}}
			x.Rest = "rest"
		}, "collides"},
		{"VAL-35 positional and rest", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "rest"}}
			x.Rest = "rest"
		}, "collides"},
		{"VAL-37 group name", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "bad name", Flags: []string{"--a"}}}
		}, "invalid flag group name"},
		{"VAL-37 duplicate group", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a"}}, {Name: "g", Flags: []string{"--a"}}}
		}, "duplicate flag group name"},
		{"VAL-38 empty group", func(r, x *etcli.Cmd) { x.FlagGroups = []etcli.FlagGroup{{Name: "g"}} }, "at least one flag"},
		{"VAL-39 unknown member", func(r, x *etcli.Cmd) { x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--nope"}}} }, "unknown flag"},
		{"VAL-39 member of another command", func(r, x *etcli.Cmd) { x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--name"}}} }, "unknown flag"},
		{"VAL-40 member by alias", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Aliases: []string{"--b"}}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--b"}}}
		}, `use the canonical long flag "--a"`},
		{"VAL-40 member by short", func(r, x *etcli.Cmd) { x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"-v"}}} }, `use the canonical long flag "--verbose"`},
		{"VAL-41 member twice", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a", "--a"}}}
		}, "duplicate member"},
		{"VAL-42 hidden and visible", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}, {Long: "--b", Hidden: true}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a", "--b"}}}
		}, "mixes hidden flag"},
		{"VAL-42 hidden then visible", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Hidden: true}, {Long: "--b"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a", "--b"}}}
		}, "mixes visible flag"},
		{"VAL-42 deprecated and current", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}, {Long: "--b", Deprecated: &etcli.Deprecation{Message: "m"}}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a", "--b"}}}
		}, "mixes deprecated flag"},
		{"VAL-42 current after deprecated", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Deprecated: &etcli.Deprecation{Message: "m"}}, {Long: "--b"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Flags: []string{"--a", "--b"}}}
		}, "mixes current flag"},
		{"VAL-43 exclusive with two required", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Required: true}, {Long: "--b", Required: true}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Mode: etcli.MutuallyExclusive, Flags: []string{"--a", "--b"}}}
		}, "incompatible mode mutually_exclusive"},
		{"VAL-43 exactly one with two required", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Required: true}, {Long: "--b", Required: true}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Mode: etcli.RequiredExactlyOne, Flags: []string{"--a", "--b"}}}
		}, "incompatible mode required_exactly_one"},
		{"unknown kind", func(r, x *etcli.Cmd) { x.Flags = []etcli.Flag{{Long: "--a", Kind: etcli.Kind(99)}} }, "unknown kind 99"},
		{"unknown group mode", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a"}}
			x.FlagGroups = []etcli.FlagGroup{{Name: "g", Mode: etcli.GroupMode(9), Flags: []string{"--a"}}}
		}, "unknown mode 9"},
		{"flag completion unknown kind", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: 9}}}
		}, `flag "--a" has an unknown completion kind 9`},
		{"flag completion none with values", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Values: []string{"a"}}}}
		}, `flag "--a" has completion Values but kind none`},
		{"flag completion values empty", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteValues}}}
		}, `flag "--a" has completion kind values with no Values`},
		{"flag completion empty value", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a", ""}}}}
		}, `flag "--a" has an empty completion value`},
		{"flag completion unsafe value", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a b"}}}}
		}, `completion value "a b" of flag "--a" has an unsafe character; use letters, digits and - _ . / @ % + , =`},
		{"flag completion duplicate value", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a", "b", "a"}}}}
		}, `flag "--a" has the duplicate completion value "a"`},
		{"flag completion files with values", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteFiles, Values: []string{"a"}}}}
		}, `flag "--a" has completion kind files, which takes no Values`},
		{"flag completion directories with values", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteDirectories, Values: []string{"a"}}}}
		}, `flag "--a" has completion kind directories, which takes no Values`},
		{"flag completion dynamic with values", func(r, x *etcli.Cmd) {
			x.Flags = []etcli.Flag{{Long: "--a", Completion: etcli.Completion{Kind: etcli.CompleteDynamic, Values: []string{"a"}}}}
		}, `flag "--a" has completion kind dynamic, which takes no Values`},
		{"positional completion unknown kind", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: -1}}}
		}, `positional "p" has an unknown completion kind -1`},
		{"positional completion none with values", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Values: []string{"a"}}}}
		}, `positional "p" has completion Values but kind none`},
		{"positional completion values empty", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues}}}
		}, `positional "p" has completion kind values with no Values`},
		{"positional completion empty value", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{""}}}}
		}, `positional "p" has an empty completion value`},
		{"positional completion unsafe value", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"$x"}}}}
		}, `completion value "$x" of positional "p" has an unsafe character; use letters, digits and - _ . / @ % + , =`},
		{"positional completion duplicate value", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a", "a"}}}}
		}, `positional "p" has the duplicate completion value "a"`},
		{"positional completion files with values", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteFiles, Values: []string{"a"}}}}
		}, `positional "p" has completion kind files, which takes no Values`},
		{"positional completion directories with values", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteDirectories, Values: []string{"a"}}}}
		}, `positional "p" has completion kind directories, which takes no Values`},
		{"positional completion dynamic with values", func(r, x *etcli.Cmd) {
			x.Positionals = []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteDynamic, Values: []string{"a"}}}}
		}, `positional "p" has completion kind dynamic, which takes no Values`},
		{"doc example without a command", func(r, x *etcli.Cmd) {
			x.Doc.Examples = []etcli.DocExample{{Command: "tool x"}, {Title: "t"}}
		}, "check: tool x: doc example 2 has an empty Command"},
		{"doc example title twice", func(r, x *etcli.Cmd) {
			x.Doc.Examples = []etcli.DocExample{{Title: "t", Command: "a"}, {Title: "t", Command: "b"}}
		}, `duplicate doc example title "t"`},
		{"doc exit status without a Desc", func(r, x *etcli.Cmd) {
			x.Doc.ExitStatuses = []etcli.ExitStatus{{Code: 2}}
		}, "doc exit status 2 has an empty Desc"},
		{"doc exit status twice", func(r, x *etcli.Cmd) {
			x.Doc.ExitStatuses = []etcli.ExitStatus{{Code: 1, Desc: "a"}, {Code: 1, Desc: "b"}}
		}, "duplicate doc exit status 1"},
		{"doc exit status above 255", func(r, x *etcli.Cmd) {
			x.Doc.ExitStatuses = []etcli.ExitStatus{{Code: 256, Desc: "a"}}
		}, "doc exit status 256 is outside 0-255"},
		{"doc exit status below 0", func(r, x *etcli.Cmd) {
			x.Doc.ExitStatuses = []etcli.ExitStatus{{Code: -1, Desc: "a"}}
		}, "doc exit status -1 is outside 0-255"},
		{"doc empty note", func(r, x *etcli.Cmd) { x.Doc.Notes = []string{"a", ""} }, "empty doc note"},
		{"doc empty see-also", func(r, x *etcli.Cmd) { x.Doc.SeeAlso = []string{""} }, "empty doc see-also entry"},
		{"doc empty file", func(r, x *etcli.Cmd) { x.Doc.Files = []string{""} }, "empty doc file entry"},
		{"doc empty bug", func(r, x *etcli.Cmd) { x.Doc.Bugs = []string{""} }, "empty doc bug entry"},
		{"doc empty author", func(r, x *etcli.Cmd) { x.Doc.Authors = []string{""} }, "empty doc author entry"},
		{"VAL-3 same path after aliases", func(r, x *etcli.Cmd) { r.Cmds = append(r.Cmds, etcli.Cmd{Name: "other", Aliases: []string{"x"}}) }, "same as that of"},
	}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			root := checkBase()
			tc.change(&root, &root.Cmds[1])
			got := defects(t, root)
			for _, d := range got {
				if !strings.HasPrefix(d, "check: ") {
					t.Errorf("defect without the check: prefix: %q", d)
				}
			}
			if !anyContains(got, tc.want) {
				t.Errorf("no defect contains %q; got:\n%s", tc.want, strings.Join(got, "\n"))
			}
		})
	}
}

func anyContains(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// TestCheckVal28 records that etcli-zig's rule against an empty value_name
// has no counterpart: an empty ValueName is the absent value.
func TestCheckVal28(t *testing.T) {
	root := checkBase()
	root.Cmds[1].Flags = []etcli.Flag{{Long: "--a", ValueName: ""}}
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
}

func TestCheckLinePath(t *testing.T) {
	root := checkBase()
	root.Cmds[1].Cmds = []etcli.Cmd{{Name: "inner", Flags: []etcli.Flag{{Long: "--bad_name"}}}}
	got := defects(t, root)
	if len(got) != 1 || !strings.HasPrefix(got[0], "check: tool x inner: invalid long flag") {
		t.Fatalf("got %q", got)
	}
}

func TestCheckReportsEveryDefectInWalkOrder(t *testing.T) {
	root := checkBase()
	root.Cmds[0].Run = etcli.Handler{}
	root.Flags = append(root.Flags, etcli.Flag{Long: "bad-root-flag"})
	root.Cmds[1].Flags = []etcli.Flag{{Long: "--a", Short: 'h'}, {Long: "--b", Aliases: []string{"--a"}}}
	root.Cmds[1].Cmds = []etcli.Cmd{{Name: "in valid"}}
	got := defects(t, root)
	want := []string{
		"check: tool: invalid long flag",
		"check: tool x: duplicate flag long name",
		"check: tool x: short form -h",
		"check: tool x in valid: invalid command name",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d defects, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("defect %d = %q, want prefix %q", i, got[i], want[i])
		}
	}
}

func TestCheckDoesNotRepeatInheritedDefects(t *testing.T) {
	root := checkBase()
	root.Cmds[0].Run = etcli.Handler{}
	root.Flags = []etcli.Flag{{Long: "--a"}, {Long: "--b", Aliases: []string{"--a"}}}
	root.Cmds[1].Cmds = []etcli.Cmd{{Name: "inner"}}
	if got := defects(t, root); len(got) != 1 {
		t.Fatalf("got %d defects, want 1:\n%s", len(got), strings.Join(got, "\n"))
	}
}

// handlerCase checks a command with a handler against one struct.
func handlerCase[T any](t *testing.T, flags []etcli.Flag, positionals []etcli.Positional, rest string) []string {
	t.Helper()
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
		Name:        "go",
		Flags:       flags,
		Positionals: positionals,
		Rest:        rest,
		Run:         etcli.Handle(func(ctx context.Context, a *T) error { return nil }),
	}}}
	return defects(t, root)
}

// TestCheckHandlerStruct covers the mismatches between a handler's struct and
// its command.
func TestCheckHandlerStruct(t *testing.T) {
	t.Run("matching struct", func(t *testing.T) {
		type args struct {
			DryRun *bool
			Count  int64
			Tags   []string
			Id     string
			Rest   []string
			Extra  int // not named by the tree: allowed
		}
		got := handlerCase[args](t,
			[]etcli.Flag{
				{Long: "--dry-run", Kind: etcli.Bool},
				{Long: "--count", Kind: etcli.Int, Default: int64(1)},
				{Long: "--tags", List: true},
			},
			[]etcli.Positional{{Name: "id"}}, "rest")
		if len(got) != 0 {
			t.Fatal(strings.Join(got, "\n"))
		}
	})
	t.Run("flag with no field", func(t *testing.T) {
		type args struct{}
		got := handlerCase[args](t, []etcli.Flag{{Long: "--dry-run", Kind: etcli.Bool}}, nil, "")
		if !anyContains(got, "flag --dry-run has no field; want DryRun of type *bool") {
			t.Fatal(got)
		}
	})
	t.Run("positional with no field", func(t *testing.T) {
		type args struct{}
		got := handlerCase[args](t, nil, []etcli.Positional{{Name: "task-id"}}, "")
		if !anyContains(got, "positional task-id has no field; want TaskId of type string") {
			t.Fatal(got)
		}
	})
	t.Run("rest with no field", func(t *testing.T) {
		type args struct{}
		got := handlerCase[args](t, nil, nil, "tail")
		if !anyContains(got, "has no field; want Tail of type []string") {
			t.Fatal(got)
		}
	})
	t.Run("wrong type", func(t *testing.T) {
		type args struct {
			Count string
			Name  string
		}
		got := handlerCase[args](t,
			[]etcli.Flag{{Long: "--count", Kind: etcli.Int, Default: int64(1)}, {Long: "--name"}}, nil, "")
		if !anyContains(got, "field Count has type string; flag --count wants int64") ||
			!anyContains(got, "field Name has type string; flag --name wants *string") {
			t.Fatal(got)
		}
	})
	t.Run("a default makes the type not a pointer", func(t *testing.T) {
		type args struct{ Name *string }
		got := handlerCase[args](t, []etcli.Flag{{Long: "--name", Default: "x"}}, nil, "")
		if !anyContains(got, "wants string") {
			t.Fatal(got)
		}
	})
	t.Run("tag that names nothing", func(t *testing.T) {
		type args struct {
			Dry *bool `etcli:"--nope"`
		}
		got := handlerCase[args](t, []etcli.Flag{{Long: "--dry", Kind: etcli.Bool}}, nil, "")
		if !anyContains(got, `field Dry: tag etcli:"--nope" names no flag or positional`) {
			t.Fatal(got)
		}
	})
	t.Run("a tag binds another name", func(t *testing.T) {
		type args struct {
			Other *bool  `etcli:"--dry"`
			Where string `etcli:"task-id"`
		}
		got := handlerCase[args](t, []etcli.Flag{{Long: "--dry", Kind: etcli.Bool}}, []etcli.Positional{{Name: "task-id"}}, "")
		if len(got) != 0 {
			t.Fatal(got)
		}
	})
	t.Run("two fields bound to one flag", func(t *testing.T) {
		type args struct {
			Dry   *bool
			Other *bool `etcli:"--dry"`
		}
		got := handlerCase[args](t, []etcli.Flag{{Long: "--dry", Kind: etcli.Bool}}, nil, "")
		if !anyContains(got, "fields Dry, Other are all bound to flag --dry") {
			t.Fatal(got)
		}
	})
	t.Run("a tagged field is not bound by its name", func(t *testing.T) {
		type args struct {
			Dry *bool `etcli:"--other"`
		}
		got := handlerCase[args](t,
			[]etcli.Flag{{Long: "--dry", Kind: etcli.Bool}, {Long: "--other", Kind: etcli.Bool}}, nil, "")
		if !anyContains(got, "flag --dry has no field") || anyContains(got, "flag --other has no field") {
			t.Fatal(got)
		}
	})
	t.Run("inherited flags need fields", func(t *testing.T) {
		type args struct{}
		root := etcli.Cmd{Name: "tool", Flags: []etcli.Flag{{Long: "--global", Kind: etcli.Bool}}, Cmds: []etcli.Cmd{{
			Name: "go",
			Run:  etcli.Handle(func(ctx context.Context, a *args) error { return nil }),
		}}}
		if got := defects(t, root); !anyContains(got, "check: tool go: handler: flag --global has no field") {
			t.Fatal(got)
		}
	})
	t.Run("not a struct", func(t *testing.T) {
		root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
			Name: "go",
			Run:  etcli.Handle(func(ctx context.Context, a *int) error { return nil }),
		}}}
		if got := defects(t, root); !anyContains(got, "is not a struct") {
			t.Fatal(got)
		}
	})
	t.Run("nil function", func(t *testing.T) {
		type args struct{}
		root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "go", Run: etcli.Handle[args](nil)}}}
		if got := defects(t, root); !anyContains(got, "handler function is nil") {
			t.Fatal(got)
		}
	})
	t.Run("unexported fields are ignored", func(t *testing.T) {
		type args struct{ hidden int }
		got := handlerCase[args](t, nil, nil, "")
		if len(got) != 0 {
			t.Fatal(got)
		}
		_ = args{}.hidden
	})
}

// TestRunPanicsWithCheckReport checks that Run panics with Check's error when
// the tree is not valid.
func TestRunPanicsWithCheckReport(t *testing.T) {
	root := checkBase()
	root.Cmds[0].Run = etcli.Handler{}
	root.Cmds[1].Flags = []etcli.Flag{{Long: "bad"}, {Long: "--ok", Short: '!'}}
	want := etcli.Check(root)
	if want == nil {
		t.Fatal("tree should be invalid")
	}
	defer func() {
		r := recover()
		err, ok := r.(error)
		if !ok {
			t.Fatalf("Run panicked with %v (%T), want an error", r, r)
		}
		if err.Error() != want.Error() {
			t.Errorf("panic report differs from Check's\n%s\nvs\n%s", err, want)
		}
		var ce *etcli.CheckError
		if !errors.As(err, &ce) || len(ce.Defects) != 2 {
			t.Errorf("panic value %v is not the 2-defect *CheckError", err)
		}
	}()
	etcli.Run(context.Background(), root, etcli.Options{Args: []string{"tool", "run", "t"}})
	t.Fatal("Run did not panic")
}

func TestParseAndDispatchDoNotCheck(t *testing.T) {
	root := checkBase()
	root.Cmds[1].Flags = []etcli.Flag{{Long: "bad"}}
	if _, err := etcli.Parse(root, []string{"tool", "x"}); err != nil {
		t.Errorf("Parse: %v", err)
	}
	if err := etcli.Dispatch(context.Background(), root, []string{"tool", "x"}, &strings.Builder{}); err != nil {
		t.Errorf("Dispatch: %v", err)
	}
}
