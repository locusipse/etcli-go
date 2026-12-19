package etcli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/locusipse/etcli-go"
)

// The tests in this file compare etcli-go's output byte for byte with what
// etcli-zig wrote for the same trees; testdata/etcli-zig/SOURCE says which
// commit and how.

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "etcli-zig", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// readFrames splits help.frames into its pages by name.
func readFrames(t *testing.T) map[string]string {
	t.Helper()
	data := readTestdata(t, "help.frames")
	frames := map[string]string{}
	for len(data) > 0 {
		nl := bytes.IndexByte(data, '\n')
		header := string(data[:nl])
		if !strings.HasPrefix(header, "@@@ ") {
			t.Fatalf("help.frames: bad frame header %q", header)
		}
		sp := strings.LastIndexByte(header, ' ')
		n, err := strconv.Atoi(header[sp+1:])
		if err != nil {
			t.Fatal(err)
		}
		body := data[nl+1 : nl+1+n]
		if data[nl+1+n] != '\n' {
			t.Fatalf("help.frames: frame %q is not followed by a newline", header)
		}
		frames[header[4:sp]] = string(body)
		data = data[nl+1+n+1:]
	}
	return frames
}

// readLines reads "<name><TAB><text>" lines into a map.
func readLines(t *testing.T, name string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(readTestdata(t, name)), "\n"), "\n") {
		key, value, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("%s: line without a tab: %q", name, line)
		}
		out[key] = value
	}
	return out
}

var helpVariants = []struct {
	name string
	opts etcli.HelpOptions
}{
	{"plain", etcli.HelpOptions{}},
	{"color", etcli.HelpOptions{Color: true}},
	{"w40", etcli.HelpOptions{Width: 40}},
	{"w48", etcli.HelpOptions{Width: 48}},
	{"w49", etcli.HelpOptions{Width: 49}},
	{"hidden", etcli.HelpOptions{IncludeHidden: true}},
	{"nodep", etcli.HelpOptions{ExcludeDeprecated: true}},
	{"color-w40-hidden", etcli.HelpOptions{Color: true, Width: 40, IncludeHidden: true}},
	{"hidden-nodep", etcli.HelpOptions{IncludeHidden: true, ExcludeDeprecated: true}},
}

// TestSnapshotsPlain compares the plain help of etcli-zig's snapshot trees
// with its snapshot files, copied unchanged.
func TestSnapshotsPlain(t *testing.T) {
	cases := []struct {
		file string
		root etcli.Cmd
		path []string
	}{
		{"tool.txt", snapshotTree, nil},
		{"inherited-parent.txt", inheritedTree, []string{"group"}},
		{"inherited-leaf.txt", inheritedTree, []string{"group", "run"}},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "etcli-zig", "help", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			var got bytes.Buffer
			if err := etcli.WriteHelp(&got, tc.root, tc.path, etcli.HelpOptions{}); err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want) {
				t.Errorf("help differs from etcli-zig's snapshot\n--- got\n%s\n--- want\n%s", got.String(), want)
			}
		})
	}
}

// TestHelpAgreement compares every page of the three trees, in each variant
// (plain, coloured, compact, hidden and deprecated entries shown or left
// out), with etcli-zig's.
func TestHelpAgreement(t *testing.T) {
	frames := readFrames(t)
	trees := []struct {
		name  string
		root  etcli.Cmd
		paths [][]string
	}{
		{"tool", snapshotTree, [][]string{nil, {"run"}}},
		{"inherited", inheritedTree, [][]string{nil, {"group"}, {"group", "run"}}},
		{"feat", featureTree, [][]string{
			nil, {"alpha"}, {"beta"}, {"gamma"}, {"delta"}, {"delta", "dx"}, {"delta", "dy"}, {"delta", "dz"},
			{"epsilon"}, {"epsilon", "inner"},
		}},
	}
	used := 0
	for _, tree := range trees {
		for _, path := range tree.paths {
			for _, v := range helpVariants {
				label := strings.Join(append([]string{tree.name}, append(path, v.name)...), " ")
				t.Run(label, func(t *testing.T) {
					want, ok := frames[label]
					if !ok {
						t.Fatalf("no frame %q in help.frames", label)
					}
					var got bytes.Buffer
					if err := etcli.WriteHelp(&got, tree.root, path, v.opts); err != nil {
						t.Fatal(err)
					}
					if got.String() != want {
						t.Errorf("help differs from etcli-zig's\n--- got\n%q\n--- want\n%q", got.String(), want)
					}
				})
				used++
			}
		}
	}
	if used != len(frames) {
		t.Errorf("help.frames has %d frames, the test compared %d", len(frames), used)
	}
}

// TestSnapshotSchema compares the schema of etcli-zig's snapshot tree with
// its snapshot file, copied unchanged: one line, no trailing newline.
func TestSnapshotSchema(t *testing.T) {
	want := readTestdata(t, "schema/tool.schema.json")
	var got bytes.Buffer
	if err := etcli.WriteSchema(&got, snapshotTree, etcli.SchemaOptions{}); err != nil {
		t.Fatal(err)
	}
	if got.String() != string(want) {
		t.Errorf("schema differs from etcli-zig's snapshot\n--- got\n%s\n--- want\n%s", got.String(), want)
	}
}

var schemaVariants = []struct {
	name string
	opts etcli.SchemaOptions
}{
	{"default", etcli.SchemaOptions{}},
	{"hidden", etcli.SchemaOptions{IncludeHidden: true}},
	{"nodep", etcli.SchemaOptions{ExcludeDeprecated: true}},
	{"hidden-nodep", etcli.SchemaOptions{IncludeHidden: true, ExcludeDeprecated: true}},
	{"noinherited", etcli.SchemaOptions{ExcludeInheritedFlags: true}},
	{"nodocs", etcli.SchemaOptions{ExcludeDocs: true}},
	{"noenv", etcli.SchemaOptions{ExcludeEnv: true}},
	{"tree", etcli.SchemaOptions{IncludeCommandTree: true}},
	{"tree-hidden", etcli.SchemaOptions{IncludeCommandTree: true, IncludeHidden: true}},
	{"bare", etcli.SchemaOptions{
		IncludeCommandTree: true, ExcludeDeprecated: true, ExcludeDocs: true, ExcludeEnv: true, ExcludeInheritedFlags: true,
	}},
}

// TestSchemaAgreement compares the schema of the feature, inherited and
// environment trees, under each set of options, with etcli-zig's
// cli.schema.json for the same trees (schema.txt, written by the generator).
// The snapshot tree is compared by TestSnapshotSchema.
func TestSchemaAgreement(t *testing.T) {
	if _, err := os.Stat(filepath.Join("testdata", "etcli-zig", "schema.txt")); os.IsNotExist(err) {
		t.Skip("testdata/etcli-zig/schema.txt is not generated yet; see testdata/etcli-zig/SOURCE")
	}
	want := readLines(t, "schema.txt")
	trees := []struct {
		name string
		root etcli.Cmd
	}{
		{"feat", featureTree}, {"inherited", inheritedTree}, {"envt", envTree},
	}
	used := 0
	for _, tree := range trees {
		for _, v := range schemaVariants {
			label := tree.name + " " + v.name
			used++
			t.Run(label, func(t *testing.T) {
				w, ok := want[label]
				if !ok {
					t.Fatalf("no case %q in schema.txt", label)
				}
				if got := schemaOf(t, tree.root, v.opts); got != w {
					t.Errorf("schema differs from etcli-zig's\n--- got\n%s\n--- want\n%s", got, w)
				}
			})
		}
	}
	if len(want) != used {
		t.Errorf("schema.txt has %d cases, the test has %d", len(want), used)
	}
}

// outcome renders what Parse made of argv as the generator does: the error
// line without its newline, "help <path>" or "ok <tag>".
func outcome(root etcli.Cmd, argv []string) string {
	res, err := etcli.Parse(root, argv)
	if err != nil {
		var b bytes.Buffer
		_ = etcli.FormatError(&b, err)
		return strings.TrimSuffix(b.String(), "\n")
	}
	if res.Help {
		return strings.TrimRight("help "+strings.Join(res.Path, " "), " ")
	}
	return "ok " + strings.ReplaceAll(strings.Join(res.Path, "_"), "-", "_")
}

// TestErrorAgreement compares the error line or outcome Parse gives for each
// argv with the one etcli-zig gives for the same tree: three examples of its
// error line format and a case of every error kind etcli-go produces.
func TestErrorAgreement(t *testing.T) {
	want := readLines(t, "errors.txt")
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			w, ok := want[tc.name]
			if !ok {
				t.Fatalf("no case %q in errors.txt", tc.name)
			}
			if got := outcome(errorsTree, tc.argv); got != w {
				t.Errorf("got  %s\nwant %s", got, w)
			}
		})
	}
	if len(want) != len(errorCases) {
		t.Errorf("errors.txt has %d cases, the test has %d", len(want), len(errorCases))
	}
}

// TestErrorKindsCovered checks that the agreement cases reach every error
// kind but the one etcli-go has no limit for.
func TestErrorKindsCovered(t *testing.T) {
	seen := map[etcli.ErrorKind]bool{}
	for _, tc := range errorCases {
		if _, err := etcli.Parse(errorsTree, tc.argv); err != nil {
			seen[err.(*etcli.ParseError).Kind] = true
		}
	}
	for k := etcli.UnknownFlag; k <= etcli.FlagGroupViolation; k++ {
		if k == etcli.UnexpectedArgument {
			continue // etcli-zig's fixed limits only; etcli-go has none
		}
		if !seen[k] {
			t.Errorf("no agreement case reaches %s", k)
		}
	}
}

// TestEnvAgreement compares the argv WithEnv returns for each case with the
// one etcli-zig's withEnv returns.
func TestEnvAgreement(t *testing.T) {
	want := readLines(t, "env.txt")
	for _, tc := range envCases {
		t.Run(tc.name, func(t *testing.T) {
			w, ok := want[tc.name]
			if !ok {
				t.Fatalf("no case %q in env.txt", tc.name)
			}
			var b strings.Builder
			for _, tok := range etcli.WithEnv(envTree, tc.argv, envLookup) {
				b.WriteString("[" + tok + "]")
			}
			if b.String() != w {
				t.Errorf("got  %s\nwant %s", b.String(), w)
			}
		})
	}
	if len(want) != len(envCases) {
		t.Errorf("env.txt has %d cases, the test has %d", len(want), len(envCases))
	}
}

// TestAgreementTreesAreValid runs Check over the trees the agreement tests
// use.
func TestAgreementTreesAreValid(t *testing.T) {
	for name, root := range map[string]etcli.Cmd{
		"snapshot": snapshotTree, "inherited": inheritedTree, "feature": featureTree,
		"errors": errorsTree, "env": envTree,
	} {
		if err := etcli.Check(root); err != nil {
			t.Errorf("%s tree: %v", name, err)
		}
	}
}
