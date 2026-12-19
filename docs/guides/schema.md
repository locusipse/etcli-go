# The command schema

`WriteSchema` writes a machine-readable description of a command tree: every
command with its path, flags, flag groups, positionals and documentation.
Tools that generate man pages, web docs, editor support or wrappers read it
instead of parsing help text. It is etcli-zig's schema: for the same tree and
options the bytes are the same.

<!-- from examples/schema_test.go -->
```go
root := schemaTree()
if err := etcli.WriteSchema(os.Stdout, root, etcli.SchemaOptions{ExcludeInheritedFlags: true, ExcludeEnv: true}); err != nil {
	fmt.Println(err)
	return
}
```

The output is one line of compact JSON with no trailing newline: add your own
if the output goes to a terminal. `WriteSchema` runs when the program does, so
a program that ships the file writes it itself, from a `schema` command or a
generator. It does not call `Check` and does not change the tree.

## What it contains

The top level is `schemaVersion` (1), `layout` (`"flat"`), `root` (the program
name) and `commands`, the commands in preorder: the root first, then each
command followed by its own subcommands. Each command has, in this order:
`name`, `aliases`, `hidden`, `deprecated`, `path` (canonical names from the
root, never aliases), `command` (the root name and the path as one string),
`summary` (`Desc`), `description` (`LongDesc`, else `Desc`), `subcommands`,
`flags`, `flagGroups`, `positionals` and `docs`.

A flag lists its `long` name, `aliases`, `hidden`, `deprecated`, `short`,
`kind`, `choices`, `list`, `count`, `required`, `source` (`"local"`, or
`"inherited"` for a flag of an ancestor, which come first), `valueName`,
`default`, `description`, `completion` and `env`. A flag with an `Env` also has
`"envBehavior":"cli-run-fallback"`: only `Run` reads the environment. Where
`ValueName` is empty the placeholder follows the kind (`VALUE`, `N`, `X`,
`DURATION`, `PATH`, and empty for a bool or a choice). A default is `null`
when there is none; a duration is written as nanoseconds.

## Options

The zero value of `SchemaOptions` is etcli-zig's defaults.

| Field | Effect |
|---|---|
| `IncludeHidden` | Hidden commands and flags are written. |
| `ExcludeDeprecated` | Deprecated commands and flags are left out. |
| `ExcludeInheritedFlags` | A command lists only its own flags. |
| `ExcludeDocs` | Every description is `""` and `docs` is left out. |
| `ExcludeEnv` | `env` and `envBehavior` are left out. |
| `IncludeCommandTree` | A `commandTree` key follows `commands`, with the same commands nested in `children`. |

A hidden command, and one left out for being deprecated, takes its subtree
with it. The root is always written. A flag group is left out when it has no
members or when a member is not listed on that command, so `ExcludeInheritedFlags`
drops a group that names an inherited flag.

## Documentation and completion hints

`Cmd.Doc` holds what help does not show: examples, exit statuses, notes,
see-also entries, files, bugs, authors, a homepage, a licence, a copyright, a
version and a source URL. `Flag.Completion` and `Positional.Completion` say
where a value's completions come from: `CompleteValues` with `Values`,
`CompleteFiles`, `CompleteDirectories` or `CompleteDynamic`. `Check` reports:

- an unknown completion kind, a completion value that is empty, unsafe or
  duplicated, and
  `Values` on a kind that is not `CompleteValues`;
- a doc example with no `Command`, and two examples with the same title;
- an exit status with no `Desc`, a repeated exit code, and one outside 0-255;
- an empty note, see-also, file, bug or author entry.

Both are data. Help ignores `Doc`, and the completion scripts ignore every
hint (see [Completions](completions.md)); only the schema records them.

## Differences from etcli-zig

| etcli-zig | etcli-go |
|---|---|
| `cli.schema.json` is a compile-time constant, and `cli.artifacts.schemaJson` names a file to package. | `WriteSchema` writes at run time; a program writes the file itself. |
| `Completion.dynamic(fn)` carries a callback its `__complete` command calls. | `CompleteDynamic` is a marker: there is no callback and no such command. The schema is the same. |
| An exit code is a `u8`. | `ExitStatus.Code` is an `int`, and `Check` rejects a value outside 0-255. The type is `ExitStatus`, as `ExitCodes` is taken. |
| A program's own `completion` command is in the schema. | The `completion` command `Run` adds is not in the tree, so it is not in the schema. |
| An explicitly empty `replacement` or `env` is written as `""` (an empty `env` also has `"envBehavior":"cli-run-fallback"`); an unset one is `null`. | Go cannot express an explicitly empty value: an empty `Replacement` or `Env` is `null`. |
| A tree that does not validate does not compile. | `WriteSchema` does not call `Check`. |
| A float default is written with Zig's `{d}`. | Go's `strconv` `'f'` format, shortest digits. Only `1.5`, `2.0` and `0.125` are compared with etcli-zig's output; very large and very small values are not. A NaN or infinite default is `null`, since JSON has no such number. |
| A default is a value of the kind's type. | A default of a Go type the kind does not take (such as an `int`, which `Check` rejects) is `null`. |
| `Doc` also feeds etcli-zig's man pages. | `Doc` reaches only the schema: etcli-go has no man-page output. |
