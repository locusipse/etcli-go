package etcli_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/locusipse/etcli-go"
)

// allArgs has a field of every type Parse can fill.
type allArgs struct {
	// The root's flags, inherited.
	Verbose *bool // flag without default or required: *bool
	Level   int   // count: int

	// Flags of the command, by field type.
	Name   *string        // *T
	Title  string         // default: T
	Need   string         // required: T
	Port   *int64         // int
	PortD  int64          // int with default
	Rate   *float64       // float
	RateD  float64        // float with default
	Wait   *time.Duration // duration
	WaitD  time.Duration  // duration with default
	Cfg    *string        // path
	CfgD   string         // path with default
	Fmt    *string        // choice
	FmtD   string         // choice with default
	Flag   *bool          // bool
	FlagD  bool           // bool with default
	FlagR  bool           // required bool
	Tags   []string       // list
	Kinds  []string       // choice list
	DryRun *bool          // --dry-run
	Odd    *string        `etcli:"--tagged-name"` // bound by a tag

	// Positionals.
	Id     string          // required: T
	Count  int64           // required int
	Maybe  *string         // optional: *T
	Dflt   string          // optional with default: T
	DfltI  int64           // optional int with default
	Dur    *time.Duration  // optional duration
	B      *bool           // optional bool
	Ratio  *float64        // optional float
	TaskId *string         // task-id
	Tail   []string        // Rest
	Skip   int             // not named by the tree
	_      struct{}        // unexported fields are not touched
	Other  map[string]bool // not named by the tree
}

func argsTree(run etcli.Handler) etcli.Cmd {
	return etcli.Cmd{
		Name: "tool",
		Flags: []etcli.Flag{
			{Long: "--verbose", Short: 'v', Kind: etcli.Bool},
			{Long: "--level", Short: 'l', Kind: etcli.Bool, Count: true},
		},
		Cmds: []etcli.Cmd{{
			Name: "go",
			Flags: []etcli.Flag{
				{Long: "--name"},
				{Long: "--title", Default: "untitled"},
				{Long: "--need", Required: true},
				{Long: "--port", Kind: etcli.Int},
				{Long: "--port-d", Kind: etcli.Int, Default: int64(8080)},
				{Long: "--rate", Kind: etcli.Float},
				{Long: "--rate-d", Kind: etcli.Float, Default: 0.5},
				{Long: "--wait", Kind: etcli.Duration},
				{Long: "--wait-d", Kind: etcli.Duration, Default: 10 * time.Minute},
				{Long: "--cfg", Kind: etcli.Path},
				{Long: "--cfg-d", Kind: etcli.Path, Default: "/etc/x"},
				{Long: "--fmt", Kind: etcli.Choice, Choices: []string{"json", "text"}},
				{Long: "--fmt-d", Kind: etcli.Choice, Choices: []string{"json", "text"}, Default: "text"},
				{Long: "--flag", Kind: etcli.Bool},
				{Long: "--flag-d", Kind: etcli.Bool, Default: true},
				{Long: "--flag-r", Kind: etcli.Bool, Required: true},
				{Long: "--tags", List: true},
				{Long: "--kinds", Kind: etcli.Choice, Choices: []string{"a", "b"}, List: true},
				{Long: "--dry-run", Kind: etcli.Bool},
				{Long: "--tagged-name"},
			},
			Positionals: []etcli.Positional{
				{Name: "id"},
				{Name: "count", Kind: etcli.Int},
				{Name: "maybe", Optional: true},
				{Name: "dflt", Optional: true, Default: "fallback"},
				{Name: "dflt-i", Kind: etcli.Int, Optional: true, Default: int64(3)},
				{Name: "dur", Kind: etcli.Duration, Optional: true},
				{Name: "b", Kind: etcli.Bool, Optional: true},
				{Name: "ratio", Kind: etcli.Float, Optional: true},
				{Name: "task-id", Optional: true},
			},
			Rest: "tail",
			Run:  run,
		}},
	}
}

var noopHandler = etcli.Handle(func(ctx context.Context, a *allArgs) error { return nil })

func TestArgsTreeIsValid(t *testing.T) {
	if err := etcli.Check(argsTree(noopHandler)); err != nil {
		t.Fatal(err)
	}
}

func parseArgs(t *testing.T, argv ...string) *allArgs {
	t.Helper()
	res, err := etcli.Parse(argsTree(noopHandler), append([]string{"tool", "go"}, argv...))
	if err != nil {
		t.Fatal(err)
	}
	args, ok := res.Args.(*allArgs)
	if !ok || args == nil {
		t.Fatalf("Args is %T, want a non-nil *allArgs", res.Args)
	}
	return args
}

func TestArgsAbsentValues(t *testing.T) {
	a := parseArgs(t, "--need", "n", "--flag-r", "i", "7")
	want := allArgs{
		Title: "untitled", Need: "n", PortD: 8080, RateD: 0.5, WaitD: 10 * time.Minute,
		CfgD: "/etc/x", FmtD: "text", FlagD: true, FlagR: true,
		Id: "i", Count: 7, Dflt: "fallback", DfltI: 3,
	}
	if !reflect.DeepEqual(*a, want) {
		t.Errorf("got  %+v\nwant %+v", *a, want)
	}
	// The kinds of absence: nil pointers, nil lists, zero count.
	if a.Verbose != nil || a.Name != nil || a.Port != nil || a.Wait != nil || a.Maybe != nil ||
		a.Tags != nil || a.Tail != nil || a.Level != 0 {
		t.Errorf("absent values are not zero: %+v", *a)
	}
}

func TestArgsEveryFieldType(t *testing.T) {
	a := parseArgs(t,
		"-vll", "--name", "nm", "--title=t", "--need", "n",
		"--port", "-8", "--port-d=9", "--rate", "1.25", "--rate-d", "2",
		"--wait", "500ms", "--wait-d", "2h", "--cfg", "a/b", "--cfg-d=c",
		"--fmt", "json", "--fmt-d", "json", "--flag", "--no-flag-d", "--flag-r=true",
		"--tags", "x", "--tags=y", "--kinds", "a", "--kinds", "b", "--dry-run", "--tagged-name", "tn",
		"id1", "42", "mb", "df", "11", "90", "true", "3.5", "tid", "r1", "r2",
	)
	str := func(s string) *string { return &s }
	i64 := func(n int64) *int64 { return &n }
	f64 := func(f float64) *float64 { return &f }
	dur := func(d time.Duration) *time.Duration { return &d }
	yes, no := true, false
	want := allArgs{
		Verbose: &yes, Level: 2,
		Name: str("nm"), Title: "t", Need: "n",
		Port: i64(-8), PortD: 9, Rate: f64(1.25), RateD: 2,
		Wait: dur(500 * time.Millisecond), WaitD: 2 * time.Hour,
		Cfg: str("a/b"), CfgD: "c", Fmt: str("json"), FmtD: "json",
		Flag: &yes, FlagD: false, FlagR: true,
		Tags: []string{"x", "y"}, Kinds: []string{"a", "b"}, DryRun: &yes, Odd: str("tn"),
		Id: "id1", Count: 42, Maybe: str("mb"), Dflt: "df", DfltI: 11, Dur: dur(90 * time.Second),
		B: &yes, Ratio: f64(3.5), TaskId: str("tid"), Tail: []string{"r1", "r2"},
	}
	_ = no
	if !reflect.DeepEqual(*a, want) {
		t.Errorf("got  %+v\nwant %+v", *a, want)
	}
}

func TestArgsNegatedBoolIsFalseNotNil(t *testing.T) {
	a := parseArgs(t, "--need", "n", "--flag-r", "--no-flag", "--verbose=false", "i", "1")
	if a.Flag == nil || *a.Flag || a.Verbose == nil || *a.Verbose {
		t.Errorf("Flag=%v Verbose=%v, want pointers to false", a.Flag, a.Verbose)
	}
}

func TestArgsNamesFromHyphensAndUnderscores(t *testing.T) {
	type args struct {
		DryRun *bool
		TaskId string
		Snake  string
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
		Name:        "go",
		Flags:       []etcli.Flag{{Long: "--dry-run", Kind: etcli.Bool}},
		Positionals: []etcli.Positional{{Name: "task-id"}, {Name: "snake"}},
		Run:         etcli.Handle(func(ctx context.Context, a *args) error { return nil }),
	}}}
	if err := etcli.Check(root); err != nil {
		t.Fatal(err)
	}
	res, err := etcli.Parse(root, []string{"tool", "go", "--dry-run", "T1", "s"})
	if err != nil {
		t.Fatal(err)
	}
	a := res.Args.(*args)
	if a.DryRun == nil || !*a.DryRun || a.TaskId != "T1" || a.Snake != "s" {
		t.Errorf("got %+v", *a)
	}
}

func TestArgsFieldOfTheWrongTypeIsLeftZero(t *testing.T) {
	type args struct {
		Count string // the tree wants int64
		Name  *string
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{
		Name:  "go",
		Flags: []etcli.Flag{{Long: "--count", Kind: etcli.Int, Default: int64(2)}, {Long: "--name"}},
		Run:   etcli.Handle(func(ctx context.Context, a *args) error { return nil }),
	}}}
	res, err := etcli.Parse(root, []string{"tool", "go", "--name", "n"})
	if err != nil {
		t.Fatal(err)
	}
	a := res.Args.(*args)
	if a.Count != "" || a.Name == nil || *a.Name != "n" {
		t.Errorf("got %+v", *a)
	}
}

func TestArgsAreFreshForEveryParse(t *testing.T) {
	root := argsTree(noopHandler)
	argv := []string{"tool", "go", "--need", "n", "--flag-r", "--tags", "a", "i", "1"}
	r1, _ := etcli.Parse(root, argv)
	r2, _ := etcli.Parse(root, argv)
	a1, a2 := r1.Args.(*allArgs), r2.Args.(*allArgs)
	if a1 == a2 {
		t.Fatal("two parses share one struct")
	}
	a1.Tags[0] = "changed"
	if a2.Tags[0] != "a" {
		t.Error("two parses share one list")
	}
}

func TestArgsAbsentWithoutHandler(t *testing.T) {
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "go"}}}
	res, err := etcli.Parse(root, []string{"tool", "go"})
	if err != nil || res.Args != nil || res.Help {
		t.Errorf("got %+v, %v", res, err)
	}
}

type ctxKey struct{}

// TestDispatchPassesContextAndArgs checks that the handler gets Dispatch's
// context and a non-nil args, and that Dispatch returns the handler's error.
func TestDispatchPassesContextAndArgs(t *testing.T) {
	var got *allArgs
	var gotCtx context.Context
	h := etcli.Handle(func(ctx context.Context, a *allArgs) error {
		got, gotCtx = a, ctx
		return nil
	})
	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	var out strings.Builder
	err := etcli.Dispatch(ctx, argsTree(h), []string{"tool", "go", "--need", "n", "--flag-r", "i", "5"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Id != "i" || got.Count != 5 {
		t.Errorf("handler args = %+v", got)
	}
	if gotCtx.Value(ctxKey{}) != "marker" {
		t.Error("handler did not get the caller's context")
	}
	if out.Len() != 0 {
		t.Errorf("Dispatch wrote %q", out.String())
	}
}
