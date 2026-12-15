package etcli_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/locusipse/etcli-go"
)

func TestKindNames(t *testing.T) {
	want := map[etcli.ErrorKind]string{
		etcli.UnknownFlag:               "unknown_flag",
		etcli.MissingValue:              "missing_value",
		etcli.InvalidValue:              "invalid_value",
		etcli.MissingRequired:           "missing_required",
		etcli.MissingRequiredPositional: "missing_required_positional",
		etcli.TooManyPositionals:        "too_many_positionals",
		etcli.UnknownSubcommand:         "unknown_subcommand",
		etcli.MissingSubcommand:         "missing_subcommand",
		etcli.UnexpectedArgument:        "unexpected_argument",
		etcli.DuplicateFlag:             "duplicate_flag",
		etcli.FlagGroupViolation:        "flag_group_violation",
	}
	for k, name := range want {
		if k.String() != name {
			t.Errorf("%d: %q, want %q", int(k), k.String(), name)
		}
	}
	if len(want) != 11 {
		t.Error("etcli-zig has eleven kinds")
	}
}

func TestErrorLines(t *testing.T) {
	cases := []struct {
		err  etcli.ParseError
		want string
	}{
		{etcli.ParseError{Kind: etcli.UnknownSubcommand, Arg: "tsak", CmdPath: "tool", Suggestion: "task"},
			"unknown subcommand (got tsak) [in: tool]; did you mean task?"},
		{etcli.ParseError{Kind: etcli.InvalidValue, Flag: "--fmt", Arg: "jsn", Suggestion: "json"},
			"invalid value: --fmt (got jsn); did you mean json?"},
		{etcli.ParseError{Kind: etcli.FlagGroupViolation, Group: "output", GroupMode: etcli.MutuallyExclusive,
			GroupFlags: []string{"--json", "--yaml"}, CmdPath: "tool optional"},
			"flag group violation: output (mutually_exclusive) [--json, --yaml] [in: tool optional]"},
		{etcli.ParseError{Kind: etcli.InvalidValue, Flag: "--n", Arg: "", Message: "m"}, "invalid value (m): --n (got )"},
		{etcli.ParseError{Kind: etcli.InvalidValue, Positional: "p", Arg: "x"}, "invalid value: <p> (got x)"},
		{etcli.ParseError{Kind: etcli.MissingValue, Flag: "--out"}, "flag missing value: --out"},
		{etcli.ParseError{Kind: etcli.MissingRequired, Flag: "--out"}, "required flag missing: --out"},
		{etcli.ParseError{Kind: etcli.MissingRequiredPositional, Positional: "id"}, "required positional missing: <id>"},
		{etcli.ParseError{Kind: etcli.TooManyPositionals, Arg: "x"}, "too many positional arguments (got x)"},
		{etcli.ParseError{Kind: etcli.MissingSubcommand, CmdPath: "task"}, "missing subcommand [in: task]"},
		{etcli.ParseError{Kind: etcli.UnexpectedArgument, Arg: "too many tokens"}, "unexpected argument (got too many tokens)"},
		{etcli.ParseError{Kind: etcli.DuplicateFlag, Flag: "--a"}, "flag specified more than once: --a"},
		{etcli.ParseError{Kind: etcli.UnknownFlag, Arg: "--x"}, "unknown flag (got --x)"},
		{etcli.ParseError{Kind: etcli.UnknownSubcommand, CmdPath: "tool"}, "unknown subcommand [in: tool]"},
		{etcli.ParseError{Kind: etcli.FlagGroupViolation, Group: "g", GroupMode: etcli.RequiredOne, CmdPath: "t c"},
			"flag group violation: g (required_one) [in: t c]"},
	}
	for _, tc := range cases {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("got  %q\nwant %q", got, tc.want)
		}
		var b bytes.Buffer
		e := tc.err
		if err := etcli.FormatError(&b, &e); err != nil || b.String() != "error: "+tc.want+"\n" {
			t.Errorf("FormatError wrote %q, %v", b.String(), err)
		}
	}
}

func TestFormatErrorOfOtherErrors(t *testing.T) {
	var b bytes.Buffer
	_ = etcli.FormatError(&b, errors.New("plain"))
	if b.String() != "error: plain\n" {
		t.Errorf("%q", b.String())
	}
	b.Reset()
	pe := &etcli.ParseError{Kind: etcli.MissingValue, Flag: "--x"}
	_ = etcli.FormatError(&b, fmt.Errorf("wrapped: %w", pe))
	if b.String() != "error: flag missing value: --x\n" {
		t.Errorf("a wrapped *ParseError: %q", b.String())
	}
	if err := etcli.FormatError(failWriter{}, pe); err == nil {
		t.Error("the writer's error is lost")
	}
}

func TestParseReturnsAParseError(t *testing.T) {
	_, err := etcli.Parse(etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "a"}}}, []string{"tool", "b"})
	var pe *etcli.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("%T", err)
	}
	if err == nil || err.Error() != pe.Error() {
		t.Error("Error text differs")
	}
	if res, err := etcli.Parse(etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{{Name: "a"}}}, []string{"tool", "a"}); err != nil || res.Path[0] != "a" {
		t.Errorf("%v %v", res, err)
	}
}
