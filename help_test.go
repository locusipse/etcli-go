package etcli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/locusipse/etcli-go"
)

func helpOf(root etcli.Cmd, path []string, opts etcli.HelpOptions) string {
	var b bytes.Buffer
	_ = etcli.WriteHelp(&b, root, path, opts)
	return b.String()
}

// TestHelpEnvironmentLine covers SPEC-HELP-1's one difference from etcli-zig:
// the ENVIRONMENT line names Run, Parse and Dispatch.
func TestHelpEnvironmentLine(t *testing.T) {
	root := runTree(&runCalls{})
	got := helpOf(root, []string{"go"}, etcli.HelpOptions{})
	want := "\nENVIRONMENT:\n" +
		"  TOOL_PROFILE          Run fallback for --profile; Parse/Dispatch env-unaware\n" +
		"  TOOL_GLOBAL           Run fallback for --global; Parse/Dispatch env-unaware\n" +
		"  TOOL_NAME             Run fallback for --name; Parse/Dispatch env-unaware\n"
	if !strings.Contains(got, want) {
		t.Errorf("missing in\n%s", got)
	}
	if strings.Contains(got, "cli.run") || strings.Contains(got, "parse/dispatch") {
		t.Error("the help names etcli-zig's runner")
	}
	compact := helpOf(root, []string{"go"}, etcli.HelpOptions{Width: 40})
	if !strings.Contains(compact, "  TOOL_NAME       Run fallback for --name;") {
		t.Errorf("compact environment line:\n%s", compact)
	}
	hidden := etcli.Cmd{Name: "tool", Flags: []etcli.Flag{{Long: "--h", Hidden: true, Env: "H"}}, Cmds: []etcli.Cmd{{Name: "a"}}}
	if strings.Contains(helpOf(hidden, nil, etcli.HelpOptions{}), "ENVIRONMENT") {
		t.Error("a hidden flag's environment variable is shown")
	}
	if !strings.Contains(helpOf(hidden, nil, etcli.HelpOptions{IncludeHidden: true}), "ENVIRONMENT") {
		t.Error("IncludeHidden does not show it")
	}
}

func TestHelpPaths(t *testing.T) {
	root := runTree(&runCalls{})
	if got := helpOf(root, []string{"nope"}, etcli.HelpOptions{}); got != helpOf(root, nil, etcli.HelpOptions{}) {
		t.Error("an unknown path does not write the root's page")
	}
	if got := helpOf(root, []string{"grp", "leaf"}, etcli.HelpOptions{}); !strings.HasPrefix(got, "grp leaf\n") {
		t.Errorf("%q", got)
	}
	if got := helpOf(root, []string{"g2"}, etcli.HelpOptions{}); got != helpOf(root, nil, etcli.HelpOptions{}) {
		t.Error("aliases are not accepted in a help path")
	}
}

func TestHelpWriteError(t *testing.T) {
	if err := etcli.WriteHelp(failWriter{}, runTree(&runCalls{}), nil, etcli.HelpOptions{}); err == nil {
		t.Error("the writer's error is lost")
	}
}

func TestHelpHidesWhatIsHidden(t *testing.T) {
	root := etcli.Cmd{Name: "tool", Flags: []etcli.Flag{{Long: "--secret", Hidden: true}}, Cmds: []etcli.Cmd{{Name: "leaf"}}}
	plain := helpOf(root, []string{"leaf"}, etcli.HelpOptions{})
	if strings.Contains(plain, "[flags]") || strings.Contains(plain, "FLAGS:") || strings.Contains(plain, "--secret") {
		t.Errorf("hidden flag shown:\n%s", plain)
	}
	if !strings.Contains(helpOf(root, []string{"leaf"}, etcli.HelpOptions{IncludeHidden: true}), "leaf [flags]") {
		t.Error("IncludeHidden")
	}
}

func TestHelpDoesNotShowItsOwnFlag(t *testing.T) {
	got := helpOf(runTree(&runCalls{}), nil, etcli.HelpOptions{})
	if strings.Contains(got, "--help") || strings.Contains(got, "ValueName") {
		t.Errorf("%s", got)
	}
}
