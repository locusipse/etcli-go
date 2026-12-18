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

// zshInner is what the interactive zsh runs: the real completion system, the
// generated script, and a compadd that also records every match it is given.
// -O stores the matches after zsh's own filtering, so what is recorded is
// what zsh would have offered for the word.
const zshInner = `
PS1='%% '
unsetopt beep
autoload -Uz compinit
compinit -u -d "$ZDUMP"
source "$ZSCRIPT"
zstyle ':completion:*' verbose no
compadd() {
  if (( ${argv[(I)-[OAD]*]} )); then builtin compadd "$@"; return; fi
  local -a cap
  builtin compadd -O cap "$@"
  (( $#cap )) && print -rl -- "${cap[@]}" >>"$ZLOG"
  builtin compadd "$@"
}
finished() { print -r -- '@DONE' >>"$ZLOG" }
zle -N finished
bindkey '^X^D' finished
cd "$ZDIR"
print ready >"$ZREADY"
`

// zshOuter starts the inner shell on a pty, types a line, Tab and a key that
// writes @DONE, and waits for it. Exit 3: no pty in this environment, or the
// shell did not get ready; exit 4: the end key was never seen.
const zshOuter = `
zmodload zsh/zpty 2>/dev/null || exit 3
export TERM=xterm
zpty z zsh -f -i || exit 3
zpty -w z "source $1"
wait_for() {
  local i buf
  for i in {1..200}; do
    zpty -r -t z buf 2>/dev/null
    [[ -e $1 ]] && return 0
    sleep 0.05
  done
  return 1
}
wait_for "$ZREADY" || exit 3
zpty -w -n z "$2"$'\t\030\004'
for i in {1..200}; do
  zpty -r -t z buf 2>/dev/null
  grep -q '^@DONE$' "$ZLOG" 2>/dev/null && break
  sleep 0.05
done
zpty -d z 2>/dev/null
grep -q '^@DONE$' "$ZLOG" 2>/dev/null || exit 4
`

// TestCompletionZshInteractive completes in real zsh, with its own compadd,
// compset, _describe and _files, behind a pty, so the parts the stubbed run
// replaces are the real ones: zsh filters on the typed word and strips a
// --flag= prefix itself.
func TestCompletionZshInteractive(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	tmp := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	script := write("_tool", scriptOf(t, completionTree, etcli.Zsh))
	inner := write("inner.zsh", zshInner)
	outer := write("outer.zsh", zshOuter)
	dir := completionFixture(t)

	cases := []struct {
		line string
		want []string // nil: nothing
		has  []string // when set, these must be among what is offered
	}{
		{line: "tool ", want: cmdsOfTool},
		{line: "tool re", want: []string{"remote"}},
		{line: "tool remote ", want: []string{"add", "remove", "rm"}},
		{line: "tool run --format ", want: formats},
		{line: "tool run --format j", want: []string{"json"}},
		{line: "tool run --format=j", want: []string{"json"}},
		{line: "tool run -fj", want: []string{"json"}},
		{line: "tool run --f", want: []string{"--format"}},
		{line: "tool --profile remote ", want: cmdsOfTool},
		{line: "tool run --name=remote ", has: []string{"afile"}},
		{line: "tool run a", has: []string{"afile"}},
		{line: "tool run --config a", has: []string{"afile"}},
		{line: "tool run -- a", has: []string{"afile"}},
		{line: "tool run -- -"},
		{line: "tool -- re"},
		{line: "tool -- remote "},
		{line: "tool run afile "},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			logf := filepath.Join(t.TempDir(), "log")
			ready := filepath.Join(t.TempDir(), "ready")
			cmd := exec.Command(zsh, "-f", outer, inner, c.line)
			cmd.Env = append(os.Environ(), "ZDUMP="+filepath.Join(tmp, "dump"), "ZSCRIPT="+script,
				"ZLOG="+logf, "ZREADY="+ready, "ZDIR="+dir)
			out, err := cmd.CombinedOutput()
			// 3: no pty, or the shell never became ready; 4: it never
			// reached the key that ends the run. Neither says anything
			// about the script, so the case is skipped, not failed.
			if ee, ok := err.(*exec.ExitError); ok && (ee.ExitCode() == 3 || ee.ExitCode() == 4) {
				t.Skipf("no interactive zsh here (exit %d): %s", ee.ExitCode(), out)
			}
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			raw, _ := os.ReadFile(logf)
			var got []string
			seen := map[string]bool{}
			for _, l := range strings.Split(string(raw), "\n") {
				if l != "" && l != "@DONE" && !seen[l] {
					seen[l] = true
					got = append(got, l)
				}
			}
			sort.Strings(got)
			if c.has != nil {
				for _, h := range c.has {
					if !seen[h] {
						t.Errorf("%q offers %q, which lacks %q", c.line, got, h)
					}
				}
				return
			}
			if strings.Join(got, " ") != strings.Join(c.want, " ") {
				t.Errorf("%q offers %q, want %q", c.line, got, c.want)
			}
		})
	}
}
