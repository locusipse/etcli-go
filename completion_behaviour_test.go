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

// completionCases say what is offered after a command line, where the last
// word is the one being completed. A line ending in a space completes an
// empty word.
var completionCases = []struct {
	line   string
	want   []string
	prefix bool // a partial word is filtered; zsh's compadd is stubbed and does not
	fish   bool // also checked in fish
}{
	{"tool ", []string{"legacy", "r", "remote", "run"}, false, true},
	{"tool re", []string{"remote"}, true, false},
	{"tool remote ", []string{"add", "remove", "rm"}, false, true},
	{"tool run --format ", []string{"json", "text", "yaml"}, false, true},
	{"tool run -f ", []string{"json", "text", "yaml"}, false, true},
	{"tool run --format j", []string{"json"}, true, false},
	// A flag's value is skipped, even when it spells a command.
	{"tool run --name remote ", nil, false, true},
	{"tool --verbose remote ", []string{"add", "remove", "rm"}, false, true},
	// An alias reaches the same command.
	{"tool r --", []string{"--config", "--debug", "--format", "--help", "--name", "--old", "--tag", "--target-name", "--verbose"}, true, false},
	{"tool r --format ", []string{"json", "text", "yaml"}, false, true},
	{"tool remote add --url ", nil, false, true},
}

// posixHarness sources the script, then completes the words after it.
var posixHarness = map[etcli.Shell]string{
	etcli.Bash: `f=$1; shift; source "$f"; COMP_WORDS=("$@"); COMP_CWORD=$(($# - 1)); _tool
printf '%s\n' "${COMPREPLY[@]}"`,
	// _files runs an external command, which fails if PATH was emptied.
	etcli.Zsh: `f=$1; shift
compdef() { :; }
compadd() { shift; printf '%s\n' "$@"; }
_files() { command ls >/dev/null && echo FILES; }
source "$f"; words=("$@"); CURRENT=$#; _tool`,
}

func completionWords(line string) []string {
	words := strings.Fields(line)
	if strings.HasSuffix(line, " ") {
		words = append(words, "")
	}
	return words
}

func sortedLines(out []byte) []string {
	var got []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(strings.SplitN(l, "\t", 2)[0]); l != "" {
			got = append(got, l)
		}
	}
	sort.Strings(got)
	return got
}

// TestCompletionBehaviour runs the scripts in the real shells and checks what
// they offer.
func TestCompletionBehaviour(t *testing.T) {
	for _, s := range []etcli.Shell{etcli.Bash, etcli.Zsh, etcli.Fish} {
		t.Run(s.String(), func(t *testing.T) {
			sh, err := exec.LookPath(s.String())
			if err != nil {
				t.Skipf("%s is not installed", s)
			}
			file := filepath.Join(t.TempDir(), "script")
			if err := os.WriteFile(file, []byte(scriptOf(t, completionTree, s)), 0o644); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "afile"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			run := func(line string) []string {
				var cmd *exec.Cmd
				if s == etcli.Fish {
					cmd = exec.Command(sh, "-c", `source $argv[1]; complete -C $argv[2]`, "_", file, line)
				} else {
					cmd = exec.Command(sh, append([]string{"-c", posixHarness[s], "_", file}, completionWords(line)...)...)
				}
				cmd.Dir = dir
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%q: %v\n%s", line, err, out)
				}
				return sortedLines(out)
			}
			for _, c := range completionCases {
				if (s == etcli.Zsh && c.prefix) || (s == etcli.Fish && !c.fish) {
					continue
				}
				if got := run(c.line); strings.Join(got, " ") != strings.Join(c.want, " ") {
					t.Errorf("%q offers %q, want %q", c.line, got, c.want)
				}
			}
			if s != etcli.Fish {
				// The value of a file flag is a path. Under zsh this runs
				// _files, which needs PATH.
				want := "afile"
				if s == etcli.Zsh {
					want = "FILES"
				}
				if got := run("tool run --config a"); len(got) != 1 || got[0] != want {
					t.Errorf("--config offers %q, want %q", got, want)
				}
			}
		})
	}
}
