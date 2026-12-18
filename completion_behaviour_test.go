package etcli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/locusipse/etcli-go"
)

// A completion case says what is offered after a command line. The last word
// is the one being completed; a line ending in a space completes an empty
// word. words, when set, replaces the line, for the cases that need the exact
// words a shell hands over (bash splits --flag=value at the =).
type completionCase struct {
	line  string
	words []string
	// want is what bash and fish offer: file names are listed as compgen
	// does, folders without a slash.
	want []string
	// zsh is what the stubbed zsh offers when it differs from want; zsh's
	// compadd filters on its own and the stub does not, so a case about a
	// partial word has no zsh answer. Files are the single word FILES.
	zsh      []string
	noZsh    bool
	noFish   bool
	bashOnly bool
	// compopt: bash must have asked for -o filenames.
	compopt bool
}

var (
	cmdsOfTool = []string{"cp", "legacy", "r", "remote", "run"}
	rootFiles  = []string{"afile", "d"}
	dirFiles   = []string{"d/f1", "d/sub", "d/x y"}
	formats    = []string{"json", "text", "yaml"}
)

func filesCase(line string, want []string) completionCase {
	return completionCase{line: line, want: want, zsh: []string{"FILES"}, noFish: true, compopt: true}
}

var completionCases = []completionCase{
	{line: "tool ", want: cmdsOfTool},
	{line: "tool re", want: []string{"remote"}, noZsh: true},
	{line: "tool remote ", want: []string{"add", "remove", "rm"}},
	{line: "tool run --format ", want: formats},
	{line: "tool run -f ", want: formats},
	{line: "tool run --format j", want: []string{"json"}, noZsh: true},
	// A flag's value is skipped, even when it spells a command.
	{line: "tool --profile remote ", want: cmdsOfTool},
	{line: "tool --verbose remote ", want: []string{"add", "remove", "rm"}},
	// An alias reaches the same command.
	{line: "tool r --", want: []string{"--config", "--debug", "--format", "--help", "--name", "--old", "--profile", "--tag", "--target-name", "--verbose"}, noZsh: true, noFish: true},
	{line: "tool r --format ", want: formats},
	{line: "tool remote add --url ", want: nil},
	// Hidden entries are never offered.
	{line: "tool int", want: nil, noZsh: true},
	{line: "tool run --hid", want: nil, noZsh: true},
	{line: "tool --sec", want: nil, noZsh: true},

	// A Path positional completes file names, and so does a Path flag.
	filesCase("tool run ", rootFiles),
	filesCase("tool run a", []string{"afile"}),
	filesCase("tool cp ", rootFiles),
	filesCase("tool run --config ", rootFiles),
	filesCase("tool run --config a", []string{"afile"}),
	// Only the Path slot completes files: cp's second positional is a string.
	{line: "tool cp afile ", want: nil},
	{line: "tool cp afile x ", want: nil},
	{line: "tool run afile ", want: nil},
	// The value of a flag is not a positional.
	filesCase("tool run --name x ", rootFiles),
	filesCase("tool run --name --format ", rootFiles),
	// Folders are entered, and a name with a space stays one word.
	{line: "tool run d/", want: dirFiles, noZsh: true, noFish: true, compopt: true},
	{line: "tool run --config d/", want: dirFiles, noZsh: true, noFish: true, compopt: true},

	// After -- nothing is a flag or a command.
	{line: "tool run -- ", want: rootFiles, zsh: []string{"FILES"}, noFish: true, compopt: true},
	{line: "tool run -- -", want: nil, noZsh: true, compopt: true},
	{line: "tool run -- --", want: nil, noZsh: true, compopt: true},
	{line: "tool -- ", want: nil},
	{line: "tool -- re", want: nil, noZsh: true},
	{line: "tool -- remote ", want: nil},
	{line: "tool remote -- ", want: nil},

	// --flag=VALUE and -fVALUE, in one word (zsh, and bash without = as a
	// word break) ...
	{words: []string{"tool", "run", "--format=j"}, want: []string{"--format=json"}, zsh: formats, noFish: true},
	{words: []string{"tool", "run", "--format="}, want: []string{"--format=json", "--format=text", "--format=yaml"}, zsh: formats, noFish: true},
	{words: []string{"tool", "run", "-fj"}, want: []string{"-fjson"}, zsh: formats, noFish: true},
	{words: []string{"tool", "run", "--config=d/"}, want: []string{"--config=d/f1", "--config=d/sub", "--config=d/x y"}, zsh: []string{"FILES"}, noFish: true, compopt: true},
	// ... and as bash really hands it over, three words.
	{words: []string{"tool", "run", "--format", "=", "j"}, want: []string{"json"}, bashOnly: true},
	{words: []string{"tool", "run", "--format", "="}, want: formats, bashOnly: true},
	{words: []string{"tool", "run", "--config", "=", "d/"}, want: dirFiles, bashOnly: true, compopt: true},
	// A value with nothing to offer is not read as a command.
	{words: []string{"tool", "run", "--name="}, want: nil, noFish: true},
	{words: []string{"tool", "run", "--name=remote"}, want: nil, noZsh: true, noFish: true},
	{words: []string{"tool", "--profile=remote", ""}, want: cmdsOfTool, noFish: true},
	{words: []string{"tool", "--profile", "=", "remote", ""}, want: cmdsOfTool, bashOnly: true},
	{words: []string{"tool", "run", "--name", "=", "remote", ""}, want: rootFiles, bashOnly: true, compopt: true},
}

// posixHarness sources the script, then completes the words after it. The
// stubs print what the real functions would be given; compopt is a function so
// that it can say it was called outside completion.
var posixHarness = map[etcli.Shell]string{
	etcli.Bash: `f=$1; shift; source "$f"
compopt() { echo "@compopt $*"; }
COMP_WORDS=("$@"); COMP_CWORD=$(($# - 1)); _tool
printf '%s\n' "${COMPREPLY[@]}"`,
	// _files runs an external command, which fails if PATH was emptied.
	etcli.Zsh: `f=$1; shift
compdef() { :; }
compset() { return 0; }
compadd() { shift; printf '%s\n' "$@"; }
_files() { command ls >/dev/null && echo FILES; }
_describe() { local e; for e in "${(@P)4}"; do printf '%s\t%s\n' "${e%%:*}" "${e#*:}"; done; }
source "$f"; words=("$@"); CURRENT=$#; _tool`,
}

func completionWords(line string) []string {
	words := strings.Fields(line)
	if strings.HasSuffix(line, " ") {
		words = append(words, "")
	}
	return words
}

// sortedLines returns what a shell offered, without descriptions, and the
// harness's own @ lines apart.
func sortedLines(out []byte) (offered, notes []string) {
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.SplitN(l, "\t", 2)[0]
		switch {
		case strings.HasPrefix(l, "@"):
			notes = append(notes, l)
		case strings.TrimSpace(l) != "":
			offered = append(offered, strings.TrimSpace(l))
		}
	}
	sort.Strings(offered)
	return offered, notes
}

// completionFixture makes a folder with the files the cases list.
func completionFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range []string{"afile", "d/f1", "d/x y"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "d", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// completeIn runs one completion in a real shell and returns the raw output.
func completeIn(t *testing.T, s etcli.Shell, script, dir string, c completionCase) []byte {
	t.Helper()
	sh, err := exec.LookPath(s.String())
	if err != nil {
		t.Skipf("%s is not installed", s)
	}
	file := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	words := c.words
	if words == nil {
		words = completionWords(c.line)
	}
	var cmd *exec.Cmd
	if s == etcli.Fish {
		cmd = exec.Command(sh, "-c", `source $argv[1]; complete -C $argv[2]`, "_", file, strings.Join(words, " "))
	} else {
		cmd = exec.Command(sh, append([]string{"-c", posixHarness[s], "_", file}, words...)...)
	}
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", words, err, out)
	}
	return out
}

// TestCompletionBehaviour runs the scripts in the real shells and checks what
// they offer. zsh's own completion functions are stubbed here; see
// TestCompletionZshInteractive for the real ones.
func TestCompletionBehaviour(t *testing.T) {
	for _, s := range []etcli.Shell{etcli.Bash, etcli.Zsh, etcli.Fish} {
		t.Run(s.String(), func(t *testing.T) {
			if _, err := exec.LookPath(s.String()); err != nil {
				t.Skipf("%s is not installed", s)
			}
			dir := completionFixture(t)
			script := scriptOf(t, completionTree, s)
			for _, c := range completionCases {
				want := c.want
				switch {
				case s != etcli.Bash && c.bashOnly, s == etcli.Zsh && c.noZsh, s == etcli.Fish && c.noFish:
					continue
				case s == etcli.Zsh && c.zsh != nil:
					want = c.zsh
				}
				got, notes := sortedLines(completeIn(t, s, script, dir, c))
				name := c.line
				if c.words != nil {
					name = strings.Join(c.words, "·")
				}
				if strings.Join(got, "\n") != strings.Join(want, "\n") {
					t.Errorf("%q offers %q, want %q", name, got, want)
				}
				if s == etcli.Bash && c.compopt != (len(notes) == 1 && notes[0] == "@compopt -o filenames") {
					t.Errorf("%q: compopt calls %q, want -o filenames: %t", name, notes, c.compopt)
				}
			}
		})
	}
}

// TestCompletionDescriptions: zsh and fish show Desc beside a word, with a
// colon in it intact.
func TestCompletionDescriptions(t *testing.T) {
	cases := []struct {
		shell etcli.Shell
		line  string
		want  []string
	}{
		{etcli.Zsh, "tool ", []string{"r\tRun a thing: now", "remote\tManage remotes", "run\tRun a thing: now"}},
		{etcli.Zsh, "tool run -", []string{"--format\tOutput format", "-f\tOutput format", "--help\tShow help", "-h\tShow help"}},
		{etcli.Fish, "tool ", []string{"r\tRun a thing: now", "remote\tManage remotes", "run\tRun a thing: now"}},
		{etcli.Fish, "tool run --", []string{"format\tOutput format", "help\tShow help"}},
	}
	for _, c := range cases {
		t.Run(c.shell.String()+" "+c.line, func(t *testing.T) {
			out := string(completeIn(t, c.shell, scriptOf(t, completionTree, c.shell), completionFixture(t), completionCase{line: c.line}))
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("%q: %q is missing from\n%s", c.line, w, out)
				}
			}
		})
	}
}

// TestCompletionNeverExpandsTheTree: the script is written for a tree nobody
// checked. A choice or a name that is shell syntax is offered as text and
// never run.
func TestCompletionNeverExpandsTheTree(t *testing.T) {
	evil := []string{"a b", "$(touch PWNED)", "`touch PWNED`", "it's", `"q"`, "x;touch PWNED"}
	root := etcli.Cmd{
		Name: "tool",
		Flags: []etcli.Flag{
			{Long: "--mode", Kind: etcli.Choice, Choices: evil},
		},
		Cmds: []etcli.Cmd{{Name: "$(touch PWNED)", Aliases: []string{"it's"}}},
	}
	want := append([]string(nil), evil...)
	sort.Strings(want)
	for _, s := range []etcli.Shell{etcli.Bash, etcli.Zsh} {
		t.Run(s.String(), func(t *testing.T) {
			dir := t.TempDir()
			out := completeIn(t, s, scriptOf(t, root, s), dir, completionCase{line: "tool --mode "})
			got, _ := sortedLines(out)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("offers %q, want %q", got, want)
			}
			out = completeIn(t, s, scriptOf(t, root, s), dir, completionCase{words: []string{"tool", ""}})
			got, _ = sortedLines(out)
			if strings.Join(got, "\n") != "$(touch PWNED)\nit's" {
				t.Errorf("commands: %q", got)
			}
			if _, err := os.Stat(filepath.Join(dir, "PWNED")); err == nil {
				t.Error("the tree's text was run")
			}
		})
	}
}
