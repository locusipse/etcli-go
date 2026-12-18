package etcli_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/locusipse/etcli-go"
)

// The built-in's error lines are etcli-zig's: the same as a validator on a
// string positional gives there.
func TestRunCompletionErrorLines(t *testing.T) {
	on := etcli.Options{Completion: true}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"completion", "tcsh"}, "error: invalid value (expected bash, zsh or fish): <shell> (got tcsh)\n"},
		{[]string{"completion"}, "error: required positional missing: <shell>\n"},
		{[]string{"completion", "bash", "extra"}, "error: too many positional arguments (got extra)\n"},
	} {
		r := doRun(runTree(&runCalls{}), on, c.args...)
		if r.code != 2 || r.stdout != "" || r.stderr != c.want {
			t.Errorf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}

// The built-in is a command of the tree, so help lists it and its own script
// completes it and its argument.
func TestRunCompletionIsInHelpAndScript(t *testing.T) {
	r := doRun(runTree(&runCalls{}), etcli.Options{Completion: true}, "--help")
	if !strings.Contains(r.stdout, "completion") || !strings.Contains(r.stdout, "Print the shell completion script") {
		t.Errorf("help does not list it:\n%s", r.stdout)
	}
	if r := doRun(runTree(&runCalls{}), etcli.Options{}, "--help"); strings.Contains(r.stdout, "completion") {
		t.Errorf("help lists it while it is off:\n%s", r.stdout)
	}
	if h := doRun(runTree(&runCalls{}), etcli.Options{Completion: true}, "completion", "--help"); !strings.Contains(h.stdout, "<shell>") {
		t.Errorf("no help of its own:\n%s", h.stdout)
	}

	for _, s := range completionShells {
		script := doRun(runTree(&runCalls{}), etcli.Options{Completion: true}, "completion", s.ext).stdout
		if !strings.Contains(script, "completion") {
			t.Errorf("%s: its own script does not know completion", s.ext)
		}
	}
}

func TestRunCompletionScriptCompletesItself(t *testing.T) {
	for _, tc := range completionShells {
		if tc.shell == etcli.Fish {
			continue // fish is not installed everywhere; the bash and zsh runs say the same
		}
		t.Run(tc.ext, func(t *testing.T) {
			script := doRun(runTree(&runCalls{}), etcli.Options{Completion: true}, "completion", tc.ext).stdout
			dir := t.TempDir()
			out := completeIn(t, tc.shell, script, dir, completionCase{line: "tool completion "})
			got, _ := sortedLines(out)
			if strings.Join(got, " ") != "bash fish zsh" {
				t.Errorf("after completion: %q", got)
			}
			out = completeIn(t, tc.shell, script, dir, completionCase{line: "tool "})
			got, _ = sortedLines(out)
			if !contains(got, "completion") {
				t.Errorf("the command is not offered: %q", got)
			}
		})
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// The caller's tree is not changed by Run.
func TestRunCompletionLeavesTheTreeAlone(t *testing.T) {
	root := runTree(&runCalls{})
	before := len(root.Cmds)
	doRun(root, etcli.Options{Completion: true}, "completion", "bash")
	if len(root.Cmds) != before {
		t.Errorf("%d commands, was %d", len(root.Cmds), before)
	}
	for _, c := range root.Cmds {
		if c.Name == "completion" {
			t.Error("the built-in was added to the caller's tree")
		}
	}
}

// A positional that spells completion is a positional, on a command that
// takes one, and a root's own completion command or alias is kept.
func TestRunCompletionDoesNotStealWords(t *testing.T) {
	var got []string
	say := etcli.Cmd{
		Name:        "say",
		Positionals: []etcli.Positional{{Name: "word"}},
		Run: etcli.Handle(func(_ context.Context, a *struct{ Word string }) error {
			got = append(got, a.Word)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{say}}
	opts := etcli.Options{Completion: true}
	for _, args := range [][]string{{"say", "completion"}, {"--help"}} {
		doRun(root, opts, args...)
	}
	if !reflect.DeepEqual(got, []string{"completion"}) {
		t.Errorf("say got %q", got)
	}

	aliased := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "gen", Aliases: []string{"completion"}, Run: etcli.Handle(func(context.Context, *struct{}) error {
		got = append(got, "alias")
		return nil
	})}}}
	doRun(aliased, opts, "completion")
	if got[len(got)-1] != "alias" {
		t.Errorf("an alias named completion lost to the built-in: %q", got)
	}
}
