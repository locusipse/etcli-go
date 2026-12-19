package etcli_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/locusipse/etcli-go"
)

func schemaOf(t testing.TB, root etcli.Cmd, opts etcli.SchemaOptions) string {
	t.Helper()
	var b bytes.Buffer
	if err := etcli.WriteSchema(&b, root, opts); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// decoded is the schema parsed back, for tests that look at its shape.
type decoded struct {
	Root     string           `json:"root"`
	Commands []map[string]any `json:"commands"`
	Tree     map[string]any   `json:"commandTree"`
}

func decodeSchema(t testing.TB, root etcli.Cmd, opts etcli.SchemaOptions) decoded {
	t.Helper()
	var d decoded
	if err := json.Unmarshal([]byte(schemaOf(t, root, opts)), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func commandPaths(d decoded) []string {
	var out []string
	for _, c := range d.Commands {
		out = append(out, c["command"].(string))
	}
	return out
}

func flagLongs(c map[string]any) []string {
	var out []string
	for _, f := range c["flags"].([]any) {
		m := f.(map[string]any)
		out = append(out, m["long"].(string)+":"+m["source"].(string))
	}
	return out
}

func groupNames(c map[string]any) []string {
	var out []string
	for _, g := range c["flagGroups"].([]any) {
		out = append(out, g.(map[string]any)["name"].(string))
	}
	return out
}

func command(t testing.TB, d decoded, name string) map[string]any {
	t.Helper()
	for _, c := range d.Commands {
		if c["command"] == name {
			return c
		}
	}
	t.Fatalf("no command %q in %v", name, commandPaths(d))
	return nil
}

func TestSchemaVisibility(t *testing.T) {
	root := etcli.Cmd{
		Name: "t", Hidden: true, Deprecated: &etcli.Deprecation{Message: "m"},
		Cmds: []etcli.Cmd{
			{Name: "a", Cmds: []etcli.Cmd{{Name: "a1"}}},
			{Name: "h", Hidden: true, Cmds: []etcli.Cmd{{Name: "h1"}}},
			{Name: "d", Deprecated: &etcli.Deprecation{Message: "m"}, Cmds: []etcli.Cmd{{Name: "d1"}}},
		},
	}
	eq := func(name string, opts etcli.SchemaOptions, want ...string) {
		t.Helper()
		d := decodeSchema(t, root, opts)
		if got := commandPaths(d); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: commands %v, want %v", name, got, want)
		}
	}
	eq("default", etcli.SchemaOptions{}, "t", "t a", "t a a1", "t d", "t d d1")
	eq("hidden", etcli.SchemaOptions{IncludeHidden: true}, "t", "t a", "t a a1", "t h", "t h h1", "t d", "t d d1")
	eq("nodep", etcli.SchemaOptions{ExcludeDeprecated: true}, "t", "t a", "t a a1")
	d := decodeSchema(t, root, etcli.SchemaOptions{ExcludeDeprecated: true})
	if got := d.Commands[0]["subcommands"]; !reflect.DeepEqual(got, []any{"a"}) {
		t.Errorf("subcommands %v, want [a]", got)
	}
	if d.Commands[0]["hidden"] != true || d.Commands[0]["deprecated"] == nil {
		t.Errorf("the root keeps its own hidden and deprecated fields: %v", d.Commands[0])
	}
}

func TestSchemaFlagGroups(t *testing.T) {
	root := etcli.Cmd{
		Name:  "t",
		Flags: []etcli.Flag{{Long: "--g", Kind: etcli.Bool}},
		Cmds: []etcli.Cmd{{
			Name: "c",
			Flags: []etcli.Flag{
				{Long: "--l"}, {Long: "--hid", Hidden: true}, {Long: "--dep", Deprecated: &etcli.Deprecation{Message: "m"}},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "plain", Flags: []string{"--l", "--g"}},
				{Name: "hidden", Flags: []string{"--l", "--hid"}},
				{Name: "deprecated", Flags: []string{"--dep"}},
				{Name: "unknown", Flags: []string{"--nope"}},
				{Name: "empty"},
			},
		}},
	}
	groups := func(opts etcli.SchemaOptions) []string {
		return groupNames(command(t, decodeSchema(t, root, opts), "t c"))
	}
	for _, tc := range []struct {
		name string
		opts etcli.SchemaOptions
		want []string
	}{
		{"default", etcli.SchemaOptions{}, []string{"plain", "deprecated"}},
		{"hidden", etcli.SchemaOptions{IncludeHidden: true}, []string{"plain", "hidden", "deprecated"}},
		{"nodep", etcli.SchemaOptions{ExcludeDeprecated: true}, []string{"plain"}},
		{"noinherited", etcli.SchemaOptions{ExcludeInheritedFlags: true}, []string{"deprecated"}},
	} {
		if got := groups(tc.opts); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: groups %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestSchemaFlagVisibility pins which flags are listed: hidden and deprecated
// ones, local and inherited, follow IncludeHidden and ExcludeDeprecated.
func TestSchemaFlagVisibility(t *testing.T) {
	root := etcli.Cmd{
		Name: "t",
		Flags: []etcli.Flag{
			{Long: "--g"},
			{Long: "--gh", Hidden: true},
			{Long: "--gd", Deprecated: &etcli.Deprecation{Message: "m"}},
		},
		Cmds: []etcli.Cmd{{
			Name: "c",
			Flags: []etcli.Flag{
				{Long: "--l"},
				{Long: "--lh", Hidden: true},
				{Long: "--ld", Deprecated: &etcli.Deprecation{Message: "m"}},
			},
		}},
	}
	for _, tc := range []struct {
		name string
		opts etcli.SchemaOptions
		cmd  string
		want []string
	}{
		{"default", etcli.SchemaOptions{}, "t c", []string{"--g:inherited", "--gd:inherited", "--l:local", "--ld:local"}},
		{"hidden", etcli.SchemaOptions{IncludeHidden: true}, "t c",
			[]string{"--g:inherited", "--gh:inherited", "--gd:inherited", "--l:local", "--lh:local", "--ld:local"}},
		{"nodep", etcli.SchemaOptions{ExcludeDeprecated: true}, "t c", []string{"--g:inherited", "--l:local"}},
		{"hidden nodep", etcli.SchemaOptions{IncludeHidden: true, ExcludeDeprecated: true}, "t c",
			[]string{"--g:inherited", "--gh:inherited", "--l:local", "--lh:local"}},
		{"root default", etcli.SchemaOptions{}, "t", []string{"--g:local", "--gd:local"}},
		{"root hidden", etcli.SchemaOptions{IncludeHidden: true}, "t", []string{"--g:local", "--gh:local", "--gd:local"}},
		{"root nodep", etcli.SchemaOptions{ExcludeDeprecated: true}, "t", []string{"--g:local"}},
		{"noinherited", etcli.SchemaOptions{ExcludeInheritedFlags: true}, "t c", []string{"--l:local", "--ld:local"}},
	} {
		got := flagLongs(command(t, decodeSchema(t, root, tc.opts), tc.cmd))
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: flags of %q %v, want %v", tc.name, tc.cmd, got, tc.want)
		}
	}
}

func TestSchemaInheritedOrder(t *testing.T) {
	root := etcli.Cmd{
		Name: "t", Flags: []etcli.Flag{{Long: "--r"}},
		Cmds: []etcli.Cmd{{
			Name: "p", Flags: []etcli.Flag{{Long: "--p"}},
			Cmds: []etcli.Cmd{{Name: "l", Flags: []etcli.Flag{{Long: "--l"}}}},
		}},
	}
	got := flagLongs(command(t, decodeSchema(t, root, etcli.SchemaOptions{}), "t p l"))
	if want := []string{"--r:inherited", "--p:inherited", "--l:local"}; !reflect.DeepEqual(got, want) {
		t.Errorf("flags %v, want %v", got, want)
	}
	got = flagLongs(command(t, decodeSchema(t, root, etcli.SchemaOptions{ExcludeInheritedFlags: true}), "t p l"))
	if want := []string{"--l:local"}; !reflect.DeepEqual(got, want) {
		t.Errorf("flags %v, want %v", got, want)
	}
}

func TestSchemaDocsOption(t *testing.T) {
	root := etcli.Cmd{
		Name: "t", Desc: "brief", LongDesc: "lengthy",
		Flags:       []etcli.Flag{{Long: "--f", Desc: "flag"}},
		Positionals: []etcli.Positional{{Name: "p", Desc: "pos"}},
		FlagGroups:  []etcli.FlagGroup{{Name: "g", Flags: []string{"--f"}, Desc: "group"}},
		Doc:         etcli.Doc{Homepage: "h"},
	}
	full := schemaOf(t, root, etcli.SchemaOptions{})
	for _, want := range []string{`"summary":"brief"`, `"description":"lengthy"`, `"description":"flag"`, `"description":"pos"`, `"description":"group"`, `"docs":`} {
		if !strings.Contains(full, want) {
			t.Errorf("missing %s in %s", want, full)
		}
	}
	bare := schemaOf(t, root, etcli.SchemaOptions{ExcludeDocs: true})
	for _, gone := range []string{"brief", "lengthy", "flag\"", "pos\"", "group\"", `"docs"`, `"h"`} {
		if strings.Contains(bare, gone) {
			t.Errorf("%s still in %s", gone, bare)
		}
	}
	if !strings.Contains(bare, `"summary":"","description":""`) {
		t.Errorf("descriptions are not empty: %s", bare)
	}
	root.LongDesc = ""
	if s := schemaOf(t, root, etcli.SchemaOptions{}); !strings.Contains(s, `"summary":"brief","description":"brief"`) {
		t.Errorf("description should fall back to Desc: %s", s)
	}
}

func TestSchemaEnv(t *testing.T) {
	root := etcli.Cmd{Name: "t", Flags: []etcli.Flag{{Long: "--a", Env: "T_A"}, {Long: "--b"}}}
	s := schemaOf(t, root, etcli.SchemaOptions{})
	if !strings.Contains(s, `"env":"T_A","envBehavior":"cli-run-fallback"}`) || !strings.Contains(s, `"env":null}`) {
		t.Errorf("env: %s", s)
	}
	if strings.Count(s, "envBehavior") != 1 {
		t.Errorf("envBehavior should be written only for --a: %s", s)
	}
	s = schemaOf(t, root, etcli.SchemaOptions{ExcludeEnv: true})
	if strings.Contains(s, `"env"`) || strings.Contains(s, "envBehavior") || strings.Contains(s, "T_A") {
		t.Errorf("ExcludeEnv left env in: %s", s)
	}
}

func TestSchemaCommandTree(t *testing.T) {
	root := etcli.Cmd{Name: "t", Cmds: []etcli.Cmd{
		{Name: "a", Cmds: []etcli.Cmd{{Name: "a1"}, {Name: "ah", Hidden: true}}},
		{Name: "h", Hidden: true},
	}}
	if s := schemaOf(t, root, etcli.SchemaOptions{}); strings.Contains(s, "commandTree") {
		t.Error("commandTree written by default")
	}
	d := decodeSchema(t, root, etcli.SchemaOptions{IncludeCommandTree: true})
	if d.Tree == nil || d.Tree["name"] != "t" {
		t.Fatalf("no tree: %v", d.Tree)
	}
	kids := d.Tree["children"].([]any)
	if len(kids) != 1 || kids[0].(map[string]any)["name"] != "a" {
		t.Fatalf("children %v", kids)
	}
	grand := kids[0].(map[string]any)["children"].([]any)
	if len(grand) != 1 || grand[0].(map[string]any)["command"] != "t a a1" {
		t.Errorf("grandchildren %v", grand)
	}
	s := schemaOf(t, root, etcli.SchemaOptions{IncludeCommandTree: true})
	if !strings.HasPrefix(s, `{"schemaVersion":1,"layout":"flat"`) {
		t.Errorf("header: %s", s)
	}
	if !strings.Contains(schemaOf(t, root, etcli.SchemaOptions{IncludeCommandTree: true, IncludeHidden: true}), `"name":"ah"`) {
		t.Error("IncludeHidden should reach the tree")
	}
}

func TestSchemaValues(t *testing.T) {
	root := etcli.Cmd{
		Name: "t",
		Flags: []etcli.Flag{
			{Long: "--bool", Kind: etcli.Bool, Default: true},
			{Long: "--str", Default: "s"},
			{Long: "--int", Kind: etcli.Int, Default: int64(-4)},
			{Long: "--flt", Kind: etcli.Float, Default: 2.0},
			{Long: "--big", Kind: etcli.Float, Default: 1e21},
			{Long: "--small", Kind: etcli.Float, Default: 1e-7},
			{Long: "--inf", Kind: etcli.Float, Default: posInf()},
			{Long: "--dur", Kind: etcli.Duration, Default: 1500 * time.Millisecond},
			{Long: "--path", Kind: etcli.Path, Default: "/x"},
			{Long: "--ch", Kind: etcli.Choice, Choices: []string{"a"}, Default: "a"},
			{Long: "--none", Kind: etcli.Int},
			{Long: "--x", Required: true},
			{Long: "--short", Short: 'q', Kind: etcli.Bool},
			{Long: "--named", ValueName: "NAME"},
			{Long: "--dep", Deprecated: &etcli.Deprecation{Message: "m"}},
			{Long: "--rep", Deprecated: &etcli.Deprecation{Replacement: "--x"}},
		},
		Cmds: []etcli.Cmd{{Name: "go", Aliases: []string{"g"}, Positionals: []etcli.Positional{{Name: "o", Optional: true}}}},
	}
	d := decodeSchema(t, root, etcli.SchemaOptions{})
	by := map[string]map[string]any{}
	for _, f := range d.Commands[0]["flags"].([]any) {
		m := f.(map[string]any)
		by[m["long"].(string)] = m
	}
	check := func(flag, key string, want any) {
		t.Helper()
		if got := by[flag][key]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s = %#v, want %#v", flag, key, got, want)
		}
	}
	check("--bool", "default", true)
	check("--str", "default", "s")
	check("--int", "default", float64(-4))
	check("--flt", "default", float64(2))
	check("--dur", "default", float64(1500000000))
	check("--path", "default", "/x")
	check("--ch", "default", "a")
	check("--none", "default", nil)
	check("--x", "required", true)
	check("--none", "required", false)
	check("--inf", "default", nil)
	check("--short", "short", "q")
	check("--str", "short", nil)
	check("--dep", "deprecated", map[string]any{"message": "m", "replacement": nil})
	check("--rep", "deprecated", map[string]any{"message": "", "replacement": "--x"})
	for flag, want := range map[string]string{
		"--bool": "", "--str": "VALUE", "--int": "N", "--flt": "X", "--dur": "DURATION", "--path": "PATH", "--ch": "", "--named": "NAME",
	} {
		check(flag, "valueName", want)
	}
	s := schemaOf(t, root, etcli.SchemaOptions{})
	// These pin Go's own strconv 'f' format, not etcli-zig's: only 1.5 is
	// compared with etcli-zig's output (the snapshot).
	for _, want := range []string{`"default":2,`, `"default":1000000000000000000000,`, `"default":0.0000001,`, `"default":1500000000,`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
	g := command(t, d, "t go")
	if !reflect.DeepEqual(g["path"], []any{"go"}) || g["command"] != "t go" || !reflect.DeepEqual(g["aliases"], []any{"g"}) {
		t.Errorf("path/command/aliases: %v", g)
	}
	if p := g["positionals"].([]any)[0].(map[string]any); p["required"] != false || p["kind"] != "string" {
		t.Errorf("positional: %v", p)
	}
}

func posInf() float64 {
	var zero float64
	return 1 / zero
}

func TestSchemaCompletionKinds(t *testing.T) {
	root := etcli.Cmd{Name: "t",
		Flags: []etcli.Flag{
			{Long: "--n"},
			{Long: "--v", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"a", "b"}}},
			{Long: "--f", Completion: etcli.Completion{Kind: etcli.CompleteFiles}},
			{Long: "--d", Completion: etcli.Completion{Kind: etcli.CompleteDirectories}},
			{Long: "--y", Completion: etcli.Completion{Kind: etcli.CompleteDynamic}},
		},
		Positionals: []etcli.Positional{{Name: "p", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"x"}}}},
	}
	s := schemaOf(t, root, etcli.SchemaOptions{})
	for _, want := range []string{
		`"completion":{"kind":"none","values":[]}`,
		`"completion":{"kind":"values","values":["a","b"]}`,
		`"completion":{"kind":"files","values":[]}`,
		`"completion":{"kind":"directories","values":[]}`,
		`"completion":{"kind":"dynamic","values":[]}`,
		`"default":null,"description":"","completion":{"kind":"values","values":["x"]}}]`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in %s", want, s)
		}
	}
	if got := etcli.CompletionKind(9).String(); got != "unknown" {
		t.Errorf("String() = %q", got)
	}
}

func TestSchemaEscaping(t *testing.T) {
	cases := []struct{ in, want string }{
		{"\"", `\"`}, {"\\", `\\`}, {"\n", `\n`}, {"\r", `\r`}, {"\t", `\t`}, {"\b", `\b`}, {"\f", `\f`},
		{"\a", `\u0007`}, {"\v", `\u000b`}, {"\x1f", `\u001f`}, {"\x00", `\u0000`}, {"\x1b", `\u001b`},
		{"/", "/"}, {"<>&", "<>&"}, {"\x7f", "\x7f"}, {" ", " "}, {"é", "é"}, {"\xff", "\xff"},
	}
	for _, tc := range cases {
		s := schemaOf(t, etcli.Cmd{Name: "t", Desc: tc.in}, etcli.SchemaOptions{})
		if want := `"summary":"` + tc.want + `"`; !strings.Contains(s, want) {
			t.Errorf("%q: want %s in %s", tc.in, want, s)
		}
	}
}

func TestSchemaIsJSON(t *testing.T) {
	trees := map[string]etcli.Cmd{
		"snapshot": snapshotTree, "inherited": inheritedTree, "feature": featureTree, "env": envTree, "errors": errorsTree,
	}
	for name, root := range trees {
		for _, opts := range []etcli.SchemaOptions{
			{}, {IncludeHidden: true, IncludeCommandTree: true}, {ExcludeDeprecated: true, ExcludeDocs: true, ExcludeEnv: true},
		} {
			s := schemaOf(t, root, opts)
			if !json.Valid([]byte(s)) {
				t.Errorf("%s %+v: not JSON: %s", name, opts, s)
			}
			if strings.Contains(s, "\n") || strings.HasSuffix(s, " ") {
				t.Errorf("%s: not one compact line", name)
			}
		}
	}
}

func TestSchemaWriteError(t *testing.T) {
	if err := etcli.WriteSchema(failWriter{}, snapshotTree, etcli.SchemaOptions{}); err == nil || err.Error() != "closed" {
		t.Errorf("err = %v, want the writer's error", err)
	}
}

func TestSchemaLeavesTheTreeAlone(t *testing.T) {
	// Compare with a freshly built tree: a copy of the root would share its
	// slices and so change with them.
	tree := newFeatureTree()
	opts := etcli.SchemaOptions{IncludeHidden: true, IncludeCommandTree: true}
	snapshot := schemaOf(t, tree, opts)
	if !reflect.DeepEqual(tree, newFeatureTree()) {
		t.Error("WriteSchema changed the tree")
	}
	if again := schemaOf(t, tree, opts); again != snapshot {
		t.Error("two calls differ")
	}
}

func TestConcurrentSchema(t *testing.T) {
	want := schemaOf(t, snapshotTree, etcli.SchemaOptions{IncludeCommandTree: true})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var b bytes.Buffer
			if err := etcli.WriteSchema(&b, snapshotTree, etcli.SchemaOptions{IncludeCommandTree: true}); err != nil || b.String() != want {
				t.Error("concurrent WriteSchema differs")
			}
		}()
	}
	wg.Wait()
}

func TestHelpIgnoresDocAndCompletion(t *testing.T) {
	plain := snapshotTree
	plain.Cmds = []etcli.Cmd{snapshotTree.Cmds[0]}
	plain.Cmds[0].Doc = etcli.Doc{}
	plain.Cmds[0].Flags = append([]etcli.Flag(nil), plain.Cmds[0].Flags...)
	for i := range plain.Cmds[0].Flags {
		plain.Cmds[0].Flags[i].Completion = etcli.Completion{}
	}
	for _, path := range [][]string{nil, {"run"}} {
		if a, b := helpOf(snapshotTree, path, etcli.HelpOptions{}), helpOf(plain, path, etcli.HelpOptions{}); a != b {
			t.Errorf("help of %v changes with Doc and Completion", path)
		}
	}
}

func TestCompletionIgnoresHints(t *testing.T) {
	hinted := completionTree
	hinted.Cmds = append([]etcli.Cmd(nil), completionTree.Cmds...)
	run := hinted.Cmds[0]
	run.Doc = etcli.Doc{Notes: []string{"n"}}
	run.Flags = append([]etcli.Flag(nil), run.Flags...)
	run.Flags[0].Completion = etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"x", "y"}}
	run.Flags[1].Completion = etcli.Completion{Kind: etcli.CompleteDirectories}
	run.Flags[2].Completion = etcli.Completion{Kind: etcli.CompleteDynamic}
	run.Positionals = []etcli.Positional{{Name: "file", Kind: etcli.Path, Optional: true, Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"q"}}}}
	hinted.Cmds[0] = run
	for _, sh := range completionShells {
		if scriptOf(t, hinted, sh.shell) != scriptOf(t, completionTree, sh.shell) {
			t.Errorf("%s: the script changes with the hints", sh.ext)
		}
	}
}
