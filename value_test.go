package etcli

import (
	"math"
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	good := map[string]time.Duration{
		"0": 0, "1": time.Second, "600": 600 * time.Second,
		"500ns": 500, "7us": 7 * time.Microsecond, "500ms": 500 * time.Millisecond,
		"1s": time.Second, "10m": 10 * time.Minute, "1h": time.Hour,
		"5 s": 5 * time.Second, "5\tms": 5 * time.Millisecond, "5s ": 5 * time.Second,
		"007": 7 * time.Second,
	}
	for in, want := range good {
		got, err := parseDuration(in)
		if err != nil || got != want {
			t.Errorf("parseDuration(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{
		"", "foo", "5xx", "1xyz", "abc", "ms", "-5s", "+5s", "1.5h", "1h30m", "5S", "5 5s", " 5s",
		"99999999999999999999s", "18446744073709551615h", "9223372036854775808ns", "9223372036854775808",
	} {
		if got, err := parseDuration(in); err == nil {
			t.Errorf("parseDuration(%q) = %v, want an error", in, got)
		}
	}
	if got, err := parseDuration("9223372036854775807ns"); err != nil || got != time.Duration(math.MaxInt64) {
		t.Errorf("the largest Duration: %v, %v", got, err)
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		0: "0s", time.Hour: "1h", 10 * time.Minute: "10m", 90 * time.Second: "90s",
		1500 * time.Millisecond: "1500ms", 2 * time.Hour: "2h", 1234: "1234ns",
		time.Microsecond: "1us", 90 * time.Minute: "90m", -time.Second: "-1000000000ns",
	}
	for d, want := range cases {
		if got := formatDuration(d); got != want {
			t.Errorf("formatDuration(%d) = %q, want %q", int64(d), got, want)
		}
	}
}

func TestExportName(t *testing.T) {
	cases := map[string]string{
		"--dry-run": "DryRun", "task-id": "TaskId", "a_b-c": "ABC", "--x": "X",
		"name": "Name", "Name": "Name", "--a--b": "AB", "tail": "Tail", "": "",
	}
	for in, want := range cases {
		if got := exportName(in); got != want {
			t.Errorf("exportName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEditDistance(t *testing.T) {
	cases := []struct {
		a, b string
		d    int
	}{
		{"", "", 0}, {"a", "", 1}, {"", "abc", 3}, {"kitten", "sitting", 3},
		{"tsak", "task", 2}, {"jsn", "json", 1}, {"same", "same", 0}, {"ab", "ba", 2},
	}
	for _, tc := range cases {
		if got := editDistance(tc.a, tc.b); got != tc.d {
			t.Errorf("editDistance(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.d)
		}
	}
}

func TestConvert(t *testing.T) {
	if v, ok := convert(Int, "-7"); !ok || v != int64(-7) {
		t.Error("int")
	}
	if _, ok := convert(Int, "1_000"); ok {
		t.Error("underscores in an int")
	}
	if v, ok := convert(Float, "2.5"); !ok || v != 2.5 {
		t.Error("float")
	}
	if _, ok := convert(Float, "1e999"); ok {
		t.Error("a float out of range")
	}
	if v, ok := convert(Bool, "true"); !ok || v != true {
		t.Error("bool")
	}
	if _, ok := convert(Bool, "TRUE"); ok {
		t.Error("bool is case-sensitive")
	}
	if v, ok := convert(Path, "a b"); !ok || v != "a b" {
		t.Error("path")
	}
}
