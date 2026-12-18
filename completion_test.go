package etcli_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/locusipse/etcli-go"
)

// The scripts are written by etcli-go itself. They are not etcli-zig's output,
// so run `go test -run TestCompletionGolden -update` to rewrite them and
// review the diff.
var update = flag.Bool("update", false, "rewrite the files in testdata/completion")

var completionShells = []struct {
	shell etcli.Shell
	ext   string
}{{etcli.Bash, "bash"}, {etcli.Zsh, "zsh"}, {etcli.Fish, "fish"}}

func scriptOf(t testing.TB, root etcli.Cmd, s etcli.Shell) string {
	t.Helper()
	var b bytes.Buffer
	if err := etcli.WriteCompletion(&b, root, s); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCompletionGolden(t *testing.T) {
	dir := filepath.Join("testdata", "completion")
	for _, tc := range completionShells {
		t.Run(tc.ext, func(t *testing.T) {
			file := filepath.Join(dir, "tool."+tc.ext)
			got := scriptOf(t, completionTree, tc.shell)
			if *update {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("%s differs from the script:\n%s", file, got)
			}
		})
	}
	// A stale or stray file fails.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(completionShells) {
		t.Errorf("%d files in %s, want %d", len(entries), dir, len(completionShells))
	}
}

func TestShellNames(t *testing.T) {
	for _, tc := range completionShells {
		if tc.shell.String() != tc.ext {
			t.Errorf("String() = %q", tc.shell.String())
		}
		if s, ok := etcli.ParseShell(tc.ext); !ok || s != tc.shell {
			t.Errorf("ParseShell(%q) = %v, %t", tc.ext, s, ok)
		}
	}
	if _, ok := etcli.ParseShell("powershell"); ok {
		t.Error("an unknown shell parsed")
	}
	if got := etcli.Shell(42).String(); got != "unknown" {
		t.Errorf("String() = %q", got)
	}
}

func TestCompletionContent(t *testing.T) {
	for _, tc := range completionShells {
		t.Run(tc.ext, func(t *testing.T) {
			s := scriptOf(t, completionTree, tc.shell)
			for _, absent := range []string{"internal-only", "--inner", "hidden-flag", "secret-global"} {
				if strings.Contains(s, absent) {
					t.Errorf("hidden %q is offered", absent)
				}
			}
			// Whole words only: "old" must not be found inside "--old" or
			// "hold". fish writes a long flag without its dashes.
			dashes := "--"
			if tc.shell == etcli.Fish {
				dashes = ""
			}
			tokens := map[string]bool{}
			for _, tok := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" \t\n'\"|();/:", r) }) {
				tokens[tok] = true
			}
			for _, present := range []string{"remote", "remove", dashes + "target-name", "json", "legacy", dashes + "old", dashes + "help"} {
				if !tokens[present] {
					t.Errorf("%q is missing", present)
				}
			}
			for _, absent := range []string{"old", "target-name"} {
				if tc.shell != etcli.Fish && tokens[absent] {
					t.Errorf("%q is offered without its dashes", absent)
				}
			}
			if s != scriptOf(t, completionTree, tc.shell) {
				t.Error("two calls differ")
			}
		})
	}
}

func TestCompletionErrors(t *testing.T) {
	var b bytes.Buffer
	if err := etcli.WriteCompletion(&b, completionTree, etcli.Shell(42)); err == nil || b.Len() != 0 {
		t.Errorf("invalid shell: %v, %d bytes", err, b.Len())
	}
	for _, tc := range completionShells {
		if err := etcli.WriteCompletion(failWriter{}, completionTree, tc.shell); err == nil {
			t.Errorf("%s: the writer's error is lost", tc.ext)
		}
	}
}

func TestConcurrentCompletion(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, tc := range completionShells {
				scriptOf(t, completionTree, tc.shell)
			}
		}()
	}
	wg.Wait()
}

// The scripts must at least parse in a real shell, when one is installed.
func TestCompletionSyntax(t *testing.T) {
	checks := []struct {
		shell etcli.Shell
		argv  []string
	}{
		{etcli.Bash, []string{"bash", "-n"}},
		{etcli.Zsh, []string{"zsh", "-n"}},
		{etcli.Fish, []string{"fish", "--no-execute"}},
	}
	for _, c := range checks {
		t.Run(c.shell.String(), func(t *testing.T) {
			path, err := exec.LookPath(c.argv[0])
			if err != nil {
				t.Skipf("%s is not installed", c.argv[0])
			}
			file := filepath.Join(t.TempDir(), "script")
			if err := os.WriteFile(file, []byte(scriptOf(t, completionTree, c.shell)), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(path, append(c.argv[1:], file)...).CombinedOutput()
			if err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
