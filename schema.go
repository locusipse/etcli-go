package etcli

import (
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// SchemaOptions are the options of WriteSchema. The zero value is etcli-zig's
// defaults: hidden commands and flags left out, deprecated ones, inherited
// flags, descriptions, docs and environment metadata included, and no
// command tree.
type SchemaOptions struct {
	// IncludeHidden writes hidden commands and flags too.
	IncludeHidden bool
	// ExcludeDeprecated leaves out deprecated commands and flags.
	ExcludeDeprecated bool
	// ExcludeInheritedFlags writes only a command's own flags.
	ExcludeInheritedFlags bool
	// ExcludeDocs writes every description as "" and leaves out "docs".
	ExcludeDocs bool
	// ExcludeEnv leaves out "env" and "envBehavior" from the flags.
	ExcludeEnv bool
	// IncludeCommandTree appends "commandTree", the same commands nested.
	IncludeCommandTree bool
}

// WriteSchema writes the command schema of root to w: one line of compact
// JSON, version 1, "flat" layout, with no trailing newline. It is etcli-zig's
// schema for the same tree and options, byte for byte: the commands in
// preorder (the root first, always, even when it is hidden or deprecated),
// each with its path, flags (inherited ones first), flag groups, positionals
// and Doc. A hidden or excluded command is left out with its whole subtree.
//
// The schema records Completion hints and Doc, which help and the completion
// scripts do not use. WriteSchema does not call Check and does not modify
// root; it returns only the error of w. Differences from etcli-zig, all
// deliberate (see CHANGELOG.md):
//   - It runs when the program does; there is no compile-time constant and no
//     packaging artifact. A program writes the file itself.
//   - The built-ins Run adds, such as completion, are not in the tree and so
//     not in the schema.
//   - CompleteDynamic is a marker with no callback (etcli-zig's
//     Completion.dynamic carries one), so Check cannot require a __complete
//     command. The schema is the same.
//   - ExitStatus.Code is an int, which Check limits to 0-255 (etcli-zig's
//     ExitCode is a u8). The JSON key is "exitCodes" either way.
//   - Go cannot express an explicitly empty Deprecation.Replacement or Flag.Env,
//     which etcli-zig writes as "" (an empty Env also gives "envBehavior":
//     "cli-run-fallback"): each is written as null, as an unset one is.
//   - A float default is written with strconv's 'f' format and the shortest
//     digits, not Zig's {d}. Only 1.5, 2.0 and 0.125 are compared with
//     etcli-zig's output; very large or very small values are not. A NaN or
//     infinite default is written as null, since JSON has no such number.
//   - A default of a Go type its kind does not take, such as an int, which
//     Check rejects, is written as null.
//   - Doc reaches only the schema: etcli-go has no man-page output.
func WriteSchema(w io.Writer, root Cmd, opts SchemaOptions) error {
	s := schemaWriter{o: opts, root: root.Name}
	s.b.WriteString(`{"schemaVersion":1,"layout":"flat","root":`)
	s.str(root.Name)
	s.b.WriteString(`,"commands":[`)
	first := true
	s.commands(&root, nil, nil, &first)
	s.b.WriteString("]")
	if opts.IncludeCommandTree {
		s.b.WriteString(`,"commandTree":`)
		s.tree(&root, nil, nil)
	}
	s.b.WriteString("}")
	_, err := io.WriteString(w, s.b.String())
	return err
}

type schemaWriter struct {
	b    strings.Builder
	o    SchemaOptions
	root string // the program name, the first word of every "command"
}

func (s *schemaWriter) visibleCmd(c *Cmd) bool {
	if c.Hidden && !s.o.IncludeHidden {
		return false
	}
	return !(c.Deprecated != nil && s.o.ExcludeDeprecated)
}

func (s *schemaWriter) visibleFlag(f *Flag) bool {
	if f.Hidden && !s.o.IncludeHidden {
		return false
	}
	return !(f.Deprecated != nil && s.o.ExcludeDeprecated)
}

// commands writes node, then its visible descendants, in preorder.
func (s *schemaWriter) commands(n *Cmd, path []string, inherited []Flag, first *bool) {
	if !*first {
		s.b.WriteString(",")
	}
	*first = false
	s.b.WriteString("{")
	s.fields(n, path, inherited)
	s.b.WriteString("}")
	below := s.below(n, inherited)
	for i := range n.Cmds {
		if s.visibleCmd(&n.Cmds[i]) {
			s.commands(&n.Cmds[i], appendPath(path, n.Cmds[i].Name), below, first)
		}
	}
}

// tree writes node and its visible children, nested.
func (s *schemaWriter) tree(n *Cmd, path []string, inherited []Flag) {
	s.b.WriteString("{")
	s.fields(n, path, inherited)
	s.b.WriteString(`,"children":[`)
	below := s.below(n, inherited)
	first := true
	for i := range n.Cmds {
		if !s.visibleCmd(&n.Cmds[i]) {
			continue
		}
		if !first {
			s.b.WriteString(",")
		}
		first = false
		s.tree(&n.Cmds[i], appendPath(path, n.Cmds[i].Name), below)
	}
	s.b.WriteString("]}")
}

// below is the flags the children of n inherit, root first.
func (s *schemaWriter) below(n *Cmd, inherited []Flag) []Flag {
	return append(append([]Flag(nil), inherited...), n.Flags...)
}

func appendPath(path []string, name string) []string {
	return append(append([]string(nil), path...), name)
}

// fields writes the keys of one command, without the braces.
func (s *schemaWriter) fields(n *Cmd, path []string, inherited []Flag) {
	b := &s.b
	b.WriteString(`"name":`)
	s.str(n.Name)
	b.WriteString(`,"aliases":`)
	s.strs(n.Aliases)
	b.WriteString(`,"hidden":`)
	b.WriteString(strconv.FormatBool(n.Hidden))
	b.WriteString(`,"deprecated":`)
	s.deprecation(n.Deprecated)
	b.WriteString(`,"path":`)
	s.strs(path)
	b.WriteString(`,"command":`)
	s.str(strings.Join(append([]string{s.root}, path...), " "))

	desc := n.Desc
	long := n.Desc
	if n.LongDesc != "" {
		long = n.LongDesc
	}
	if s.o.ExcludeDocs {
		desc, long = "", ""
	}
	b.WriteString(`,"summary":`)
	s.str(desc)
	b.WriteString(`,"description":`)
	s.str(long)

	b.WriteString(`,"subcommands":[`)
	first := true
	for i := range n.Cmds {
		if !s.visibleCmd(&n.Cmds[i]) {
			continue
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		s.str(n.Cmds[i].Name)
	}
	b.WriteString(`],"flags":[`)

	var all []Flag // the flags the command shows, inherited ones first
	var sources []string
	if !s.o.ExcludeInheritedFlags {
		for _, f := range inherited {
			all = append(all, f)
			sources = append(sources, "inherited")
		}
	}
	for _, f := range n.Flags {
		all = append(all, f)
		sources = append(sources, "local")
	}
	first = true
	for i := range all {
		if !s.visibleFlag(&all[i]) {
			continue
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		s.flag(&all[i], sources[i])
	}

	b.WriteString(`],"flagGroups":[`)
	first = true
	for i := range n.FlagGroups {
		g := &n.FlagGroups[i]
		if !s.groupVisible(g, all) {
			continue
		}
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(`{"name":`)
		s.str(g.Name)
		b.WriteString(`,"mode":`)
		s.str(g.Mode.String())
		b.WriteString(`,"flags":`)
		s.strs(g.Flags)
		b.WriteString(`,"description":`)
		s.docText(g.Desc)
		b.WriteString("}")
	}

	b.WriteString(`],"positionals":[`)
	for i := range n.Positionals {
		if i > 0 {
			b.WriteString(",")
		}
		p := &n.Positionals[i]
		b.WriteString(`{"name":`)
		s.str(p.Name)
		b.WriteString(`,"kind":`)
		s.str(p.Kind.String())
		b.WriteString(`,"required":`)
		b.WriteString(strconv.FormatBool(!p.Optional))
		b.WriteString(`,"default":`)
		s.value(p.Default)
		b.WriteString(`,"description":`)
		s.docText(p.Desc)
		b.WriteString(`,"completion":`)
		s.completion(p.Completion)
		b.WriteString("}")
	}
	b.WriteString("]")

	if !s.o.ExcludeDocs {
		b.WriteString(`,"docs":`)
		s.doc(&n.Doc)
	}
}

// groupVisible reports whether every member of g is one of flags and shown.
func (s *schemaWriter) groupVisible(g *FlagGroup, shown []Flag) bool {
	if len(g.Flags) == 0 {
		return false
	}
	for _, member := range g.Flags {
		found := false
		for i := range shown {
			if shown[i].Long == member {
				if !s.visibleFlag(&shown[i]) {
					return false
				}
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (s *schemaWriter) flag(f *Flag, source string) {
	b := &s.b
	b.WriteString(`{"long":`)
	s.str(f.Long)
	b.WriteString(`,"aliases":`)
	s.strs(f.Aliases)
	b.WriteString(`,"hidden":`)
	b.WriteString(strconv.FormatBool(f.Hidden))
	b.WriteString(`,"deprecated":`)
	s.deprecation(f.Deprecated)
	b.WriteString(`,"short":`)
	if f.Short == 0 {
		b.WriteString("null")
	} else {
		s.str(string(f.Short))
	}
	b.WriteString(`,"kind":`)
	s.str(f.Kind.String())
	b.WriteString(`,"choices":`)
	s.strs(f.Choices)
	b.WriteString(`,"list":`)
	b.WriteString(strconv.FormatBool(f.List))
	b.WriteString(`,"count":`)
	b.WriteString(strconv.FormatBool(f.Count))
	b.WriteString(`,"required":`)
	b.WriteString(strconv.FormatBool(f.Required))
	b.WriteString(`,"source":`)
	s.str(source)
	b.WriteString(`,"valueName":`)
	name := f.ValueName
	if name == "" {
		name = fallbackValueName(f.Kind)
	}
	s.str(name)
	b.WriteString(`,"default":`)
	s.value(f.Default)
	b.WriteString(`,"description":`)
	s.docText(f.Desc)
	b.WriteString(`,"completion":`)
	s.completion(f.Completion)
	if !s.o.ExcludeEnv {
		b.WriteString(`,"env":`)
		if f.Env == "" {
			b.WriteString("null")
		} else {
			s.str(f.Env)
			b.WriteString(`,"envBehavior":"cli-run-fallback"`)
		}
	}
	b.WriteString("}")
}

// fallbackValueName is the placeholder of a flag that sets none.
func fallbackValueName(k Kind) string {
	switch k {
	case String:
		return "VALUE"
	case Int:
		return "N"
	case Float:
		return "X"
	case Duration:
		return "DURATION"
	case Path:
		return "PATH"
	}
	return ""
}

func (s *schemaWriter) deprecation(d *Deprecation) {
	if d == nil {
		s.b.WriteString("null")
		return
	}
	s.b.WriteString(`{"message":`)
	s.str(d.Message)
	s.b.WriteString(`,"replacement":`)
	if d.Replacement == "" {
		s.b.WriteString("null")
	} else {
		s.str(d.Replacement)
	}
	s.b.WriteString("}")
}

func (s *schemaWriter) completion(c Completion) {
	s.b.WriteString(`{"kind":`)
	s.str(c.Kind.String())
	s.b.WriteString(`,"values":`)
	s.strs(c.Values)
	s.b.WriteString("}")
}

// value writes a default: null when there is none, else the value of the Go
// type its kind takes. A Duration is its nanoseconds. Any other type, such as
// an int, which Check rejects as a default, is written as null. A float is
// strconv's 'f' format with the shortest digits (not etcli-zig's {d}), or null
// when it is NaN or infinite.
func (s *schemaWriter) value(d any) {
	switch v := d.(type) {
	case bool:
		s.b.WriteString(strconv.FormatBool(v))
	case string:
		s.str(v)
	case int64:
		s.b.WriteString(strconv.FormatInt(v, 10))
	case time.Duration:
		s.b.WriteString(strconv.FormatInt(int64(v), 10))
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			s.b.WriteString("null")
		} else {
			s.b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
		}
	default:
		s.b.WriteString("null")
	}
}

// docText writes a description, or "" when docs are excluded.
func (s *schemaWriter) docText(text string) {
	if s.o.ExcludeDocs {
		text = ""
	}
	s.str(text)
}

func (s *schemaWriter) doc(d *Doc) {
	b := &s.b
	b.WriteString(`{"examples":[`)
	for i, e := range d.Examples {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"title":`)
		s.str(e.Title)
		b.WriteString(`,"command":`)
		s.str(e.Command)
		b.WriteString(`,"description":`)
		s.str(e.Desc)
		b.WriteString("}")
	}
	b.WriteString(`],"exitCodes":[`)
	for i, e := range d.ExitStatuses {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"code":`)
		b.WriteString(strconv.Itoa(e.Code))
		b.WriteString(`,"description":`)
		s.str(e.Desc)
		b.WriteString("}")
	}
	b.WriteString(`],"notes":`)
	s.strs(d.Notes)
	b.WriteString(`,"seeAlso":`)
	s.strs(d.SeeAlso)
	b.WriteString(`,"files":`)
	s.strs(d.Files)
	b.WriteString(`,"bugs":`)
	s.strs(d.Bugs)
	b.WriteString(`,"authors":`)
	s.strs(d.Authors)
	b.WriteString(`,"homepage":`)
	s.str(d.Homepage)
	b.WriteString(`,"license":`)
	s.str(d.License)
	b.WriteString(`,"copyright":`)
	s.str(d.Copyright)
	b.WriteString(`,"version":`)
	s.str(d.Version)
	b.WriteString(`,"sourceUrl":`)
	s.str(d.SourceURL)
	b.WriteString("}")
}

func (s *schemaWriter) strs(list []string) {
	s.b.WriteString("[")
	for i, v := range list {
		if i > 0 {
			s.b.WriteString(",")
		}
		s.str(v)
	}
	s.b.WriteString("]")
}

// str writes a JSON string with etcli-zig's escaping: the quote, the
// backslash and the C0 controls are escaped, and every other byte is copied
// as it is, so it does not match encoding/json (which also escapes <, >, &,
// U+2028 and invalid UTF-8).
func (s *schemaWriter) str(v string) {
	const hex = "0123456789abcdef"
	b := &s.b
	b.WriteByte('"')
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
}
