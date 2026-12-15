package examples_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A Go block in a document names the example it is copied from in the line
// before it: <!-- from examples/<file>.go -->. A text block that shows what
// an example prints names it the same way: <!-- output of examples/<file>.go
// -->. The paths are from the repository root.
var (
	goSnippet     = regexp.MustCompile("(?m)^<!-- from (examples/[a-z_/]+\\.go) -->\n```go\n((?s:.*?))```$")
	outputSnippet = regexp.MustCompile("(?m)^<!-- output of (examples/[a-z_/]+\\.go) -->\n```text\n((?s:.*?))```$")
	goBlock       = regexp.MustCompile("(?m)^```go$")
)

// TestSnippets checks that every Go block in the README and docs/ names the
// example it is copied from and still appears in it, and that every output
// block still appears in the output that example checks.
func TestSnippets(t *testing.T) {
	docs := []string{"../README.md"}
	err := filepath.WalkDir("../docs", func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".md") {
			docs = append(docs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, doc := range docs {
		text, err := os.ReadFile(doc)
		if err != nil {
			t.Fatal(err)
		}
		blocks := goSnippet.FindAllStringSubmatch(string(text), -1)
		if want := len(goBlock.FindAllString(string(text), -1)); len(blocks) != want {
			t.Errorf("%s: %d Go blocks, %d of them name their example", doc, want, len(blocks))
		}
		for _, b := range blocks {
			found++
			src, err := os.ReadFile(filepath.Join("..", b[1]))
			if err != nil {
				t.Errorf("%s: %v", doc, err)
				continue
			}
			if !containsCode(string(src), b[2]) {
				t.Errorf("%s: a snippet is not in %s:\n%s", doc, b[1], b[2])
			}
		}
		for _, b := range outputSnippet.FindAllStringSubmatch(string(text), -1) {
			found++
			src, err := os.ReadFile(filepath.Join("..", b[1]))
			if err != nil {
				t.Errorf("%s: %v", doc, err)
				continue
			}
			if !containsLines(exampleOutput(string(src)), b[2]) {
				t.Errorf("%s: an output block is not in the output of %s:\n%s", doc, b[1], b[2])
			}
		}
	}
	if found == 0 {
		t.Error("no snippets found")
	}
}

// containsCode reports whether the lines of snippet appear in src as
// consecutive lines, at any depth of indentation, with the same indentation
// relative to each other. A snippet taken from inside a function is shown
// without the function's indentation.
func containsCode(src, snippet string) bool {
	want := splitIndented(strings.TrimRight(snippet, "\n"))
	have := splitIndented(src)
	for start := 0; start+len(want) <= len(have); start++ {
		shift, ok := 0, true
		set := false
		for i, w := range want {
			h := have[start+i]
			if w.text != h.text {
				ok = false
				break
			}
			if w.text == "" {
				continue
			}
			if !set {
				shift, set = h.depth-w.depth, true
			} else if h.depth-w.depth != shift {
				ok = false
				break
			}
		}
		if ok && set {
			return true
		}
	}
	return false
}

type codeLine struct {
	depth int    // leading tabs
	text  string // the line without them
}

func splitIndented(text string) []codeLine {
	var out []codeLine
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimLeft(l, "\t")
		out = append(out, codeLine{depth: len(l) - len(t), text: strings.TrimRight(t, " ")})
	}
	return out
}

// exampleOutput returns the expected output of the examples in a Go source:
// each line of an "// Output:" comment, without its comment marker.
func exampleOutput(src string) string {
	var out []string
	in := false
	for _, l := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(l)
		switch {
		case trimmed == "// Output:":
			in = true
		case in && strings.HasPrefix(trimmed, "//"):
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(trimmed, "//"), " "))
		default:
			in = false
		}
	}
	return strings.Join(out, "\n")
}

// containsLines reports whether the lines of block appear in output as
// consecutive lines.
func containsLines(output, block string) bool {
	return strings.Contains("\n"+output+"\n", "\n"+strings.TrimRight(block, "\n")+"\n")
}

func TestContainsCode(t *testing.T) {
	src := "func f() {\n\tif x {\n\t\ta()\n\t\tb()\n\t}\n}\n"
	for _, tc := range []struct {
		snippet string
		want    bool
	}{
		{"if x {\n\ta()\n\tb()\n}\n", true},
		{"a()\nb()\n", true},
		{"if x {\n\ta()\n}\n", false},
		{"if x {\n\ta()\nb()\n}\n", false},
		{"a()\n\tb()\n", false},
		{"b()\na()\n", false},
	} {
		if got := containsCode(src, tc.snippet); got != tc.want {
			t.Errorf("containsCode(%q) = %t, want %t", tc.snippet, got, tc.want)
		}
	}
}

func TestContainsLines(t *testing.T) {
	output := "$ tool a\none\ntwo\n$ tool b"
	if !containsLines(output, "one\ntwo\n") || containsLines(output, "one\n$ tool b\n") || containsLines(output, "on\n") {
		t.Error("containsLines does not match whole consecutive lines")
	}
}
