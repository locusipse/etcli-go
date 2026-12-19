package etcli_test

import (
	"context"
	"strings"
	"time"

	"github.com/locusipse/etcli-go"
)

// The trees below mirror, by hand, the trees of the generator in
// testdata/etcli-zig/generator/main.zig. One difference: snapshotTree carries
// a Doc, which comes from etcli-zig's integration_tests/snapshot_tree.zig and
// which the generator's copy of that tree lacks, so the generator writes no
// schema for it (TestSnapshotSchema compares it with the copied snapshot).

// snapshotTree is etcli-zig's snapshot tree (its integration_tests/snapshot_tree.zig).
var snapshotTree = etcli.Cmd{
	Name: "tool",
	Desc: "Snapshot tool",
	Flags: []etcli.Flag{
		{Long: "--verbose", Short: 'v', Desc: "Verbose output", Kind: etcli.Bool, Default: false},
		{Long: "--debug", Short: 'd', Kind: etcli.Bool, Count: true, Desc: "Increase debug verbosity (repeatable)"},
		{Long: "--color", Kind: etcli.Choice, Choices: []string{"auto", "always", "never"}, Default: "auto", Desc: "When to colorize output"},
	},
	FlagGroups: []etcli.FlagGroup{
		{Name: "display", Mode: etcli.RequiredOne, Flags: []string{"--verbose", "--color"}, Desc: "Choose at least one display control."},
	},
	Cmds: []etcli.Cmd{
		{
			Name:    "run",
			Aliases: []string{"r"},
			Desc:    "Run target",
			Flags: []etcli.Flag{
				{Long: "--name", Aliases: []string{"--target-name"}, Kind: etcli.String, Desc: "Target name", ValueName: "NAME"},
				{Long: "--format", Short: 'f', Kind: etcli.Choice, Choices: []string{"json", "text", "yaml"}, Default: "text", Desc: "Output format"},
				{Long: "--rate", Kind: etcli.Float, Default: 1.5, Desc: "Sampling rate"},
				{Long: "--interval", Kind: etcli.Duration, Default: 600 * time.Second, Desc: "Poll interval"},
				{Long: "--config", Kind: etcli.Path, Desc: "Config file path"},
				{Long: "--tag", Kind: etcli.String, List: true, Desc: "Repeatable tag"},
				{Long: "--host", Kind: etcli.String, Completion: etcli.Completion{Kind: etcli.CompleteDynamic}, Desc: "Target host (dynamic)"},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "run-input", Mode: etcli.RequiredOne, Flags: []string{"--name", "--host"}, Desc: "Choose at least one target input."},
			},
			Positionals: []etcli.Positional{
				{Name: "target", Desc: "Target id", Kind: etcli.String},
				{Name: "label", Desc: "Optional label", Kind: etcli.String, Optional: true, Default: "none"},
			},
			Doc: etcli.Doc{
				Examples:     []etcli.DocExample{{Title: "Run", Command: "tool run --name demo alpha", Desc: "Runs alpha."}},
				ExitStatuses: []etcli.ExitStatus{{Code: 0, Desc: "Success."}},
				SeeAlso:      []string{"tool(1)"},
				Homepage:     "https://example.test/tool",
				License:      "MIT",
			},
		},
	},
}

// inheritedTree is etcli-zig's inherited-help snapshot tree.
var inheritedTree = etcli.Cmd{
	Name: "tool",
	Desc: "Inherited help snapshot tool",
	Flags: []etcli.Flag{
		{Long: "--global", Short: 'g', Kind: etcli.Bool, Default: false, Desc: "Global flag"},
	},
	Cmds: []etcli.Cmd{
		{
			Name: "group",
			Desc: "Parent command",
			Flags: []etcli.Flag{
				{Long: "--profile", Kind: etcli.String, Desc: "Profile name"},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "group-scope", Mode: etcli.RequiredOne, Flags: []string{"--global", "--profile"}, Desc: "Choose a global or profile scope."},
			},
			Cmds: []etcli.Cmd{
				{
					Name: "run",
					Desc: "Leaf command",
					Flags: []etcli.Flag{
						{Long: "--count", Short: 'c', Kind: etcli.Int, Default: int64(1), Desc: "Run count"},
					},
					FlagGroups: []etcli.FlagGroup{
						{Name: "leaf-scope", Mode: etcli.RequiredExactlyOne, Flags: []string{"--profile", "--count"}, Desc: "Choose exactly one leaf scope."},
					},
				},
			},
		},
	},
}

// featureTree has the help features the snapshots do not reach.
var featureTree = newFeatureTree()

// newFeatureTree builds featureTree afresh, for a test that compares a tree
// with an untouched one. The tree holds no function, so reflect.DeepEqual
// can compare two of them.
func newFeatureTree() etcli.Cmd {
	return etcli.Cmd{
		Name:     "feat",
		Desc:     "Feature tree",
		LongDesc: "  Long lead-in of the root.\n  Second line, indented.",
		Flags: []etcli.Flag{
			{Long: "--global", Short: 'g', Kind: etcli.Bool, Default: true, Desc: "Global flag"},
			{Long: "--level", Short: 'l', Kind: etcli.Bool, Count: true, Desc: "Level"},
			{Long: "--hidden-root", Kind: etcli.Bool, Hidden: true, Desc: "Hidden root flag"},
			{Long: "--old-root", Kind: etcli.String, Deprecated: &etcli.Deprecation{Message: "use the new one", Replacement: "--global"}, Desc: "Old root flag"},
		},
		Cmds: []etcli.Cmd{
			{
				Name:     "alpha",
				Aliases:  []string{"a", "al"},
				Desc:     "Alpha command",
				LongDesc: "Long alpha description.\n  Indented line.",
				Flags: []etcli.Flag{
					{Long: "--out", Short: 'o', Aliases: []string{"--output", "--dest"}, Kind: etcli.String, Desc: "Output file", Completion: etcli.Completion{Kind: etcli.CompleteFiles}},
					{Long: "--size", Kind: etcli.Int, Default: int64(-3), Desc: "Size"},
					{Long: "--ratio", Kind: etcli.Float, Default: 2.0, Desc: "Ratio"},
					{Long: "--limit", Kind: etcli.Float, Default: 0.125},
					{Long: "--timeout", Kind: etcli.Duration, Default: 90 * time.Second, Desc: "Timeout"},
					{Long: "--delay", Kind: etcli.Duration, Default: 1500 * time.Millisecond, Desc: "Delay"},
					{Long: "--zero", Kind: etcli.Duration, Default: time.Duration(0)},
					{Long: "--hour", Kind: etcli.Duration, Default: 2 * time.Hour},
					{Long: "--tiny", Kind: etcli.Duration, Default: 1234 * time.Nanosecond},
					{Long: "--mode", Kind: etcli.Choice, Choices: []string{"a", "b", "c"}, Default: "b", Desc: "Mode"},
					{Long: "--path", Kind: etcli.Path, Default: "/tmp/x", Desc: "Path"},
					{Long: "--label", Kind: etcli.String, Default: "hi", Desc: "Label", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"hi", "yo", "a-b_c.d/e@f%g+h,i=j"}}},
					{Long: "--names", Kind: etcli.String, List: true, Desc: "Names", Completion: etcli.Completion{Kind: etcli.CompleteDirectories}},
					{Long: "--on", Kind: etcli.Bool, Default: true, Desc: "On"},
					{Long: "--need", Kind: etcli.String, Required: true, Desc: "Needed"},
					{Long: "--maybe", Kind: etcli.Int},
					{Long: "--secret", Kind: etcli.String, Hidden: true, Desc: "Secret flag"},
					{Long: "--legacy", Kind: etcli.String, Deprecated: &etcli.Deprecation{Message: "old", Replacement: "--out"}, Desc: "Legacy flag"},
					{Long: "--gone", Kind: etcli.Bool, Deprecated: &etcli.Deprecation{Message: "removed soon"}},
					{Long: "--moved", Kind: etcli.Bool, Deprecated: &etcli.Deprecation{Replacement: "--on"}},
					{Long: "--a-very-long-flag-name-here", Short: 'x', Aliases: []string{"--also-long-alias"}, Kind: etcli.String, Desc: "Long label"},
				},
				FlagGroups: []etcli.FlagGroup{
					{Name: "g1", Mode: etcli.MutuallyExclusive, Flags: []string{"--out", "--label"}, Desc: "Pick one."},
					{Name: "g2", Mode: etcli.RequiredExactlyOne, Flags: []string{"--need", "--maybe"}},
					{Name: "g3", Mode: etcli.RequiredOne, Flags: []string{"--secret"}, Desc: "Hidden group."},
					{Name: "a-very-long-group-name", Mode: etcli.RequiredOne, Flags: []string{"--mode", "--path"}, Desc: "Long group."},
				},
				Positionals: []etcli.Positional{
					{Name: "src", Kind: etcli.Path, Desc: "Source", Completion: etcli.Completion{Kind: etcli.CompleteFiles}},
					{Name: "dst", Optional: true, Default: "out", Desc: "Destination", Completion: etcli.Completion{Kind: etcli.CompleteValues, Values: []string{"out", "err"}}},
					{Name: "n", Kind: etcli.Int, Optional: true, Default: int64(7), Completion: etcli.Completion{Kind: etcli.CompleteDirectories}},
					{Name: "t", Kind: etcli.Duration, Optional: true, Default: 2 * time.Hour, Desc: "Time"},
					{Name: "flag", Kind: etcli.Bool, Optional: true},
					{Name: "a-long-positional-name", Kind: etcli.Float, Optional: true, Desc: "Long"},
				},
				Rest: "rest",
				Doc: etcli.Doc{
					Examples: []etcli.DocExample{
						{Command: "feat alpha in"},
						{Title: "Titled", Command: "feat alpha --out x in", Desc: "Writes to x."},
					},
					ExitStatuses: []etcli.ExitStatus{{Code: 0, Desc: "Success."}, {Code: 3, Desc: "Partial failure."}},
					SeeAlso:      []string{"feat(1)", "other(7)"},
					Notes:        []string{"First note.", "Second \"quoted\" note."},
					Files:        []string{"/etc/feat.conf", "~/.featrc"},
					Bugs:         []string{"None known."},
					Authors:      []string{"A. Author", "B. Author"},
					Homepage:     "https://example.test/feat",
					License:      "MIT",
					Copyright:    "Copyright (c) 2026 Example",
					Version:      "1.2.3",
					SourceURL:    "https://example.test/feat/src",
				},
			},
			{Name: "beta", Hidden: true, Desc: "Hidden command"},
			{Name: "gamma", Deprecated: &etcli.Deprecation{Message: "legacy", Replacement: "alpha"}, Desc: "Deprecated command"},
			{
				Name:  "delta",
				Desc:  "Group command",
				Flags: []etcli.Flag{{Long: "--dflag", Kind: etcli.String, Desc: "Group flag"}},
				Cmds: []etcli.Cmd{
					{Name: "dx", Desc: "Leaf x", Flags: []etcli.Flag{{Long: "--xflag", Kind: etcli.Int, Desc: "X flag"}}, Positionals: []etcli.Positional{{Name: "item"}}},
					{Name: "dy", Deprecated: &etcli.Deprecation{Message: "gone"}, Desc: "Deprecated leaf"},
					{Name: "dz", Hidden: true, Desc: "Hidden leaf", Aliases: []string{"zz"}},
				},
			},
			{Name: "epsilon", Aliases: []string{"eps", "e"}, Cmds: []etcli.Cmd{{Name: "inner"}}},
		},
	}
}

func noSpaces(s string) string {
	if strings.Contains(s, " ") {
		return "must not contain spaces"
	}
	return ""
}

func smallInt(s string) string {
	if len(s) > 3 {
		return "too long"
	}
	return ""
}

// bothArgs is the handler struct of the errors tree's command with children.
type bothArgs struct {
	Verbose *bool
	Debug   int
	Profile *string
	Dir     *string
}

// errorsTree is the tree of the error cases.
var errorsTree = etcli.Cmd{
	Name: "tool",
	Desc: "Error tree",
	Flags: []etcli.Flag{
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool},
		{Long: "--debug", Short: 'd', Kind: etcli.Bool, Count: true},
		{Long: "--profile", Kind: etcli.String},
		{Long: "--dir", Kind: etcli.Path},
	},
	Cmds: []etcli.Cmd{
		{
			Name:    "task",
			Aliases: []string{"t"},
			Desc:    "Manage tasks",
			Cmds: []etcli.Cmd{
				{
					Name: "add",
					Flags: []etcli.Flag{
						{Long: "--title", Aliases: []string{"--name"}, Short: 'T', Kind: etcli.String, Validator: noSpaces},
						{Long: "--priority", Short: 'p', Kind: etcli.Int, Default: int64(100)},
						{Long: "--rate", Kind: etcli.Float},
						{Long: "--wait", Kind: etcli.Duration},
						{Long: "--fmt", Kind: etcli.Choice, Choices: []string{"json", "text", "yaml"}},
						{Long: "--tag", Kind: etcli.String, List: true},
						{Long: "--kind", Kind: etcli.Choice, Choices: []string{"alpha", "beta"}, List: true},
						{Long: "--force", Kind: etcli.Bool, Default: false},
						{Long: "--due", Kind: etcli.Path},
						{Long: "--code", Kind: etcli.String, Validator: smallInt},
					},
					Positionals: []etcli.Positional{{Name: "scope", Optional: true}},
				},
				{
					Name:  "done",
					Flags: []etcli.Flag{{Long: "--when", Kind: etcli.String, Required: true}},
					Positionals: []etcli.Positional{
						{Name: "id", Kind: etcli.Int, Validator: smallInt},
						{Name: "flag", Kind: etcli.Bool, Optional: true},
						{Name: "wait", Kind: etcli.Duration, Optional: true},
						{Name: "ratio", Kind: etcli.Float, Optional: true},
					},
				},
			},
		},
		{
			Name: "optional",
			Flags: []etcli.Flag{
				{Long: "--json", Kind: etcli.Bool},
				{Long: "--yaml", Kind: etcli.Bool},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "output", Mode: etcli.MutuallyExclusive, Flags: []string{"--json", "--yaml"}},
			},
		},
		{
			Name: "pick",
			Flags: []etcli.Flag{
				{Long: "--a", Kind: etcli.Bool},
				{Long: "--b", Short: 'b', Kind: etcli.String},
				{Long: "--x", Kind: etcli.Bool},
				{Long: "--y", Kind: etcli.Bool},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "need-one", Mode: etcli.RequiredOne, Flags: []string{"--a", "--b"}},
				{Name: "one-of", Mode: etcli.RequiredExactlyOne, Flags: []string{"--x", "--y"}},
			},
			Positionals: []etcli.Positional{{Name: "first"}},
		},
		{Name: "solo"},
		{Name: "pair", Positionals: []etcli.Positional{{Name: "left"}, {Name: "right", Optional: true}}},
		{Name: "take", Rest: "tail", Positionals: []etcli.Positional{{Name: "first"}}},
		{Name: "skip", AllowExtraPositionals: true, Positionals: []etcli.Positional{{Name: "first", Optional: true}}},
		{Name: "loose", AllowUnknownFlags: true, Positionals: []etcli.Positional{{Name: "word"}}},
		{Name: "num", Positionals: []etcli.Positional{{Name: "n", Kind: etcli.Int}, {Name: "m", Kind: etcli.Float, Optional: true}}},
		{Name: "secret", Hidden: true},
		{Name: "old", Deprecated: &etcli.Deprecation{Message: "gone"}},
		{
			Name: "both",
			Cmds: []etcli.Cmd{{Name: "child", Flags: []etcli.Flag{{Long: "--c", Kind: etcli.Bool}}}},
			Run:  etcli.Handle(func(ctx context.Context, a *bothArgs) error { return nil }),
		},
	},
}

// envTree is the tree of the environment cases.
var envTree = etcli.Cmd{
	Name: "envt",
	Flags: []etcli.Flag{
		{Long: "--profile", Kind: etcli.String, Env: "ENVT_PROFILE"},
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Env: "ENVT_VERBOSE"},
		{Long: "--ledger", Kind: etcli.String, Env: "ENVT_LEDGER"},
		{Long: "--directory", Short: 'D', Kind: etcli.String},
	},
	FlagGroups: []etcli.FlagGroup{
		{Name: "where", Mode: etcli.RequiredExactlyOne, Flags: []string{"--directory", "--ledger"}},
	},
	Cmds: []etcli.Cmd{
		{
			Name:    "run",
			Aliases: []string{"r"},
			Flags: []etcli.Flag{
				{Long: "--count", Kind: etcli.Int, Env: "ENVT_COUNT"},
				{Long: "--tag", Kind: etcli.String, List: true, Env: "ENVT_TAG"},
				{Long: "--name", Aliases: []string{"--nm"}, Short: 'n', Kind: etcli.String, Env: "ENVT_NAME"},
				{Long: "--force", Short: 'f', Kind: etcli.Bool, Env: "ENVT_FORCE"},
				{Long: "--dry", Kind: etcli.Bool, Env: "ENVT_DRY"},
				{Long: "--level", Short: 'l', Kind: etcli.Bool, Count: true, Env: "ENVT_LEVEL"},
			},
			FlagGroups: []etcli.FlagGroup{
				{Name: "mode", Mode: etcli.MutuallyExclusive, Flags: []string{"--force", "--dry"}},
				{Name: "any", Mode: etcli.RequiredOne, Flags: []string{"--name", "--count"}},
			},
			Positionals: []etcli.Positional{{Name: "target", Optional: true}},
		},
		{
			Name: "grp",
			Cmds: []etcli.Cmd{
				{Name: "leaf", Flags: []etcli.Flag{{Long: "--zone", Kind: etcli.String, Env: "ENVT_ZONE"}}},
			},
		},
	},
}

// envTable is the environment of the environment cases.
func envLookup(name string) (string, bool) {
	table := map[string]string{
		"ENVT_PROFILE": "prod",
		"ENVT_VERBOSE": "true",
		"ENVT_LEDGER":  "L1",
		"ENVT_COUNT":   "5",
		"ENVT_TAG":     "a,b",
		"ENVT_NAME":    "nm",
		"ENVT_FORCE":   "false",
		"ENVT_DRY":     "yes",
		"ENVT_LEVEL":   "9",
		"ENVT_ZONE":    "z",
	}
	v, ok := table[name]
	return v, ok
}

// completionTree exercises every feature the completion scripts show: nested
// commands, aliases, short flags, Choice, Bool, Count and Path flags, a
// repeatable flag, inherited flags, and hidden and deprecated entries.
var completionTree = etcli.Cmd{
	Name: "tool",
	Flags: []etcli.Flag{
		{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Desc: "Say more"},
		{Long: "--debug", Short: 'd', Kind: etcli.Bool, Count: true},
		{Long: "--profile"},
		{Long: "--secret-global", Kind: etcli.Bool, Hidden: true},
	},
	Cmds: []etcli.Cmd{
		{
			Name: "run", Aliases: []string{"r"}, Desc: "Run a thing: now",
			Positionals: []etcli.Positional{{Name: "file", Kind: etcli.Path, Optional: true}},
			Flags: []etcli.Flag{
				{Long: "--name", Aliases: []string{"--target-name"}},
				{Long: "--format", Short: 'f', Kind: etcli.Choice, Choices: []string{"json", "text", "yaml"}, Desc: "Output format"},
				{Long: "--config", Kind: etcli.Path},
				{Long: "--tag", List: true},
				{Long: "--old", Deprecated: &etcli.Deprecation{Replacement: "--name"}},
				{Long: "--hidden-flag", Hidden: true},
			},
		},
		{
			Name: "remote", Desc: "Manage remotes",
			Cmds: []etcli.Cmd{
				{Name: "add", Flags: []etcli.Flag{{Long: "--url"}}},
				{Name: "rm", Aliases: []string{"remove"}},
			},
		},
		{Name: "cp", Positionals: []etcli.Positional{{Name: "src", Kind: etcli.Path}, {Name: "dst"}}},
		{Name: "legacy", Deprecated: &etcli.Deprecation{Replacement: "run"}},
		{Name: "internal-only", Hidden: true, Flags: []etcli.Flag{{Long: "--inner"}}},
	},
}
