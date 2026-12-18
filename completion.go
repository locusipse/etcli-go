package etcli

import (
	"fmt"
	"io"
	"strings"
)

// Shell names a shell WriteCompletion writes a completion script for.
type Shell int

// The supported shells.
const (
	Bash Shell = iota
	Zsh
	Fish
)

// String returns the shell's name: bash, zsh or fish.
func (s Shell) String() string {
	switch s {
	case Bash:
		return "bash"
	case Zsh:
		return "zsh"
	case Fish:
		return "fish"
	}
	return "unknown"
}

// ParseShell returns the shell called name (bash, zsh or fish) and whether
// there is one.
func ParseShell(name string) (Shell, bool) {
	for _, s := range []Shell{Bash, Zsh, Fish} {
		if s.String() == name {
			return s, true
		}
	}
	return 0, false
}

// WriteCompletion writes the completion script of root's command tree for
// shell to w. The script completes subcommand names and aliases, the flags of
// the command being typed with those of its ancestors (--long, aliases, -s and
// the reserved --help and -h), the values of Choice flags and file names for
// Path flags. Hidden commands and flags are left out; deprecated ones are
// offered, as in help. The script depends on the tree alone: it never calls
// the program. WriteCompletion does not modify root and returns an error only
// for an invalid shell or a failed write.
func WriteCompletion(w io.Writer, root Cmd, shell Shell) error {
	nodes := completionNodes(&root)
	var script string
	switch shell {
	case Bash:
		script = posixScript(&root, nodes, false)
	case Zsh:
		script = posixScript(&root, nodes, true)
	case Fish:
		script = fishScript(&root, nodes)
	default:
		return fmt.Errorf("etcli: invalid shell %d", int(shell))
	}
	_, err := io.WriteString(w, script)
	return err
}

// compFlag is one flag as the scripts see it.
type compFlag struct {
	words   []string // --long, its aliases, then -s
	value   bool     // takes a value
	choices []string // the values of a Choice flag
	file    bool     // the value is a path
}

// compNode is one command whose position the scripts recognise. key is "/"
// for the root and the canonical names joined by "/" below it.
type compNode struct {
	key   string
	cmds  []string    // the spellings offered after this command
	trans [][2]string // each spelling and the key it leads to
	flags []compFlag  // own and inherited, root first
}

// completionNodes walks the tree in declaration order, leaving out hidden
// commands and everything below them and hidden flags.
func completionNodes(root *Cmd) []compNode {
	var out []compNode
	h := helper{}
	var walk func(c *Cmd, key string, inherited []Flag)
	walk = func(c *Cmd, key string, inherited []Flag) {
		flags := append(append([]Flag(nil), inherited...), c.Flags...)
		n := compNode{key: key}
		for i := range flags {
			if f := &flags[i]; h.visibleFlag(f) {
				n.flags = append(n.flags, newCompFlag(f))
			}
		}
		n.flags = append(n.flags, compFlag{words: []string{"--help", "-h"}})
		for i := range c.Cmds {
			child := &c.Cmds[i]
			if !h.visibleCmd(child) {
				continue
			}
			to := strings.TrimSuffix(key, "/") + "/" + child.Name
			for _, word := range append([]string{child.Name}, child.Aliases...) {
				n.cmds = append(n.cmds, word)
				n.trans = append(n.trans, [2]string{word, to})
			}
		}
		out = append(out, n)
		for i := range c.Cmds {
			if h.visibleCmd(&c.Cmds[i]) {
				walk(&c.Cmds[i], strings.TrimSuffix(key, "/")+"/"+c.Cmds[i].Name, flags)
			}
		}
	}
	walk(root, "/", nil)
	return out
}

func newCompFlag(f *Flag) compFlag {
	cf := compFlag{words: append([]string{f.Long}, f.Aliases...)}
	if f.Short != 0 {
		cf.words = append(cf.words, "-"+string(f.Short))
	}
	cf.value = f.Kind != Bool && !f.Count
	if f.Kind == Choice {
		cf.choices = f.Choices
	}
	cf.file = f.Kind == Path
	return cf
}

func (n *compNode) flagWords() []string {
	var out []string
	for _, f := range n.flags {
		out = append(out, f.words...)
	}
	return out
}

// ident makes a name safe in a shell function name.
func ident(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, name)
}

// shq quotes s for bash and zsh.
func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// fq quotes s for fish.
func fq(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

func quoteAll(q func(string) string, words []string) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = q(w)
	}
	return out
}

// posixScript writes the bash script, or the zsh one when zsh is true. Both
// follow the words typed so far to find the command, skipping the value of a
// flag that takes one, then offer what that command accepts.
func posixScript(root *Cmd, nodes []compNode, zsh bool) string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	fn := "_" + ident(root.Name)

	offer := func(words []string) string {
		if zsh {
			return "compadd -- " + strings.Join(quoteAll(shq, words), " ")
		}
		return `COMPREPLY=($(compgen -W ` + shq(strings.Join(words, " ")) + ` -- "$cur"))`
	}
	files := `COMPREPLY=($(compgen -f -- "$cur"))`
	first, curExpr, prevExpr, wordExpr, bound := "1", "${COMP_WORDS[COMP_CWORD]}", "${COMP_WORDS[COMP_CWORD-1]}", "${COMP_WORDS[i]}", "COMP_CWORD"
	if zsh {
		files = "_files"
		first, curExpr, prevExpr, wordExpr, bound = "2", "${words[CURRENT]}", "${words[CURRENT-1]}", "${words[i]}", "CURRENT"
		line("#compdef " + root.Name)
	} else {
		line("# bash completion for " + root.Name)
	}
	line("# Generated by etcli-go. Load it with: source <(" + root.Name + " completion " + map[bool]string{false: "bash", true: "zsh"}[zsh] + ")")
	line("")
	line(fn + "() {")
	// The variable is not called path: in zsh that is tied to $PATH.
	line("    local cur prev node='/' w i")
	if !zsh {
		line("    COMPREPLY=()")
	}
	line("    cur=" + curExpr)
	line("    prev=" + prevExpr)
	line("    for ((i = " + first + "; i < " + bound + "; i++)); do")
	line("        w=" + wordExpr)
	line(`        case "$node|$w" in`)
	for _, n := range nodes {
		var pats []string
		for _, f := range n.flags {
			if f.value {
				for _, w := range f.words {
					pats = append(pats, shq(n.key+"|"+w))
				}
			}
		}
		if len(pats) > 0 {
			line("            " + strings.Join(pats, "|") + ") i=$((i + 1)) ;;")
		}
		for _, t := range n.trans {
			line("            " + shq(n.key+"|"+t[0]) + ") node=" + shq(t[1]) + " ;;")
		}
	}
	line("            *) ;;")
	line("        esac")
	line("    done")
	line(`    case "$node|$prev" in`)
	for _, n := range nodes {
		for _, f := range n.flags {
			if !f.value {
				continue
			}
			action := "return"
			switch {
			case len(f.choices) > 0:
				action = offer(f.choices) + "; return"
			case f.file:
				action = files + "; return"
			}
			pats := make([]string, len(f.words))
			for i, w := range f.words {
				pats[i] = shq(n.key + "|" + w)
			}
			line("        " + strings.Join(pats, "|") + ") " + action + " ;;")
		}
	}
	line("        *) ;;")
	line("    esac")
	line("    if [[ $cur == -* ]]; then")
	line(`        case "$node" in`)
	for _, n := range nodes {
		line("            " + shq(n.key) + ") " + offer(n.flagWords()) + " ;;")
	}
	line("        esac")
	line("    else")
	line(`        case "$node" in`)
	for _, n := range nodes {
		if len(n.cmds) > 0 {
			line("            " + shq(n.key) + ") " + offer(n.cmds) + " ;;")
		}
	}
	line("            *) ;;")
	line("        esac")
	line("    fi")
	line("}")
	line("")
	if zsh {
		line(`if [ "$funcstack[1]" = ` + shq(fn) + ` ]; then`)
		line(`    ` + fn + ` "$@"`)
		line("else")
		line("    compdef " + fn + " " + shq(root.Name))
		line("fi")
	} else {
		line("complete -F " + fn + " " + shq(root.Name))
	}
	return b.String()
}

// fishScript writes the fish script. A helper function finds the command
// from the words typed so far, and each completion is conditioned on it.
func fishScript(root *Cmd, nodes []compNode) string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	id := ident(root.Name)
	at := "__" + id + "_at"
	path := "__" + id + "_path"
	line("# fish completion for " + root.Name)
	line("# Generated by etcli-go. Load it with: " + root.Name + " completion fish | source")
	line("")
	line("function " + path)
	line("    set -l node /")
	line("    set -l skip 0")
	line("    set -l words (commandline -opc)")
	line("    set -e words[1]")
	line("    for w in $words")
	line("        if test $skip = 1")
	line("            set skip 0")
	line("            continue")
	line("        end")
	line(`        switch "$node|$w"`)
	for _, n := range nodes {
		var pats []string
		for _, f := range n.flags {
			if f.value {
				for _, w := range f.words {
					pats = append(pats, fq(n.key+"|"+w))
				}
			}
		}
		if len(pats) > 0 {
			line("            case " + strings.Join(pats, " "))
			line("                set skip 1")
		}
		for _, t := range n.trans {
			line("            case " + fq(n.key+"|"+t[0]))
			line("                set node " + fq(t[1]))
		}
	}
	line("        end")
	line("    end")
	line("    echo $node")
	line("end")
	line("")
	line("function " + at)
	line("    test (" + path + ") = $argv[1]")
	line("end")
	line("")
	line("complete -c " + fq(root.Name) + " -f")
	for _, n := range nodes {
		cond := " -n " + fq(at+" "+fq(n.key))
		if len(n.cmds) > 0 {
			line("complete -c " + fq(root.Name) + cond + " -a " + fq(strings.Join(n.cmds, " ")))
		}
		for _, f := range n.flags {
			for _, w := range f.words {
				spec := " -s " + strings.TrimPrefix(w, "-")
				if strings.HasPrefix(w, "--") {
					spec = " -l " + fq(strings.TrimPrefix(w, "--"))
				}
				switch {
				case len(f.choices) > 0:
					spec += " -x -a " + fq(strings.Join(f.choices, " "))
				case f.file:
					spec += " -r -F"
				case f.value:
					spec += " -x"
				}
				line("complete -c " + fq(root.Name) + cond + spec)
			}
		}
	}
	return b.String()
}
