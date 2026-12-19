# Changelog

All notable changes to etcli-go are recorded here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The core, at parity with etcli-zig: the tree types (`Cmd`, `Flag`,
  `Positional`, `FlagGroup`, `Deprecation`) and `Check`; `Parse` and
  `Dispatch`; typed handlers (`Handle`) filled by reflection; `WriteHelp`;
  `WithEnv`; `Run` and `Main` with `--version`, `--about`, deprecation
  warnings, colour and exit codes; `ParseError` and `FormatError` with
  suggestions; etcli-zig's duration syntax.
- Tests that compare help, error lines and the environment fallback with
  etcli-zig's output, in `testdata/etcli-zig/`.
- A quickstart (`docs/quickstart.md`), nine guides (`docs/guides/`) and the
  examples they copy from (`examples/`), as Go tests whose output is checked.
  A test fails when a Go block or a transcript in the README or `docs/`
  differs from its example.
- Shell completions for bash, zsh and fish: `WriteCompletion`, `Shell` (with
  `Bash`, `Zsh`, `Fish`, `String` and `ParseShell`) and the opt-in
  `Options.Completion`, which makes `Run` add a `completion <shell>` command
  to the root. New exported API, no break. The scripts are etcli-go's own,
  from the tree alone, and are not etcli-zig's; they are pinned in
  `testdata/completion/`, and tests run them in the installed shells.
  They complete commands, flags (with descriptions in zsh and fish), `Choice`
  values, file names for `Path` flags and positionals, `--flag=VALUE`,
  `-fVALUE` and the three words bash splits `--flag=value` into, and stop
  offering flags and commands after `--`. The built-in is a command of the
  tree: it shows in help, its script completes it, an unknown, missing or
  extra shell is etcli-zig's error line (`error: invalid value (expected
  bash, zsh or fish): <shell> (got tcsh)`), and the caller's tree is not
  changed. `WriteCompletion` does not call `Check` and never expands text from
  the tree. The guide installs the scripts for each shell.

  Deliberate differences from etcli-zig, each also in the code (the doc
  comment of `WriteCompletion` and of `Options.Completion`) and in
  `docs/guides/completions.md`:
  - `Options.Completion` is a built-in command instead of a `completion`
    command the program writes itself, as Go has no compile-time generation.
    `WriteCompletion` and `ParseShell` remain for a program that writes its
    own. A root that has a command or alias `completion` keeps it.
  - Aliases of commands are offered and followed; etcli-zig offers none.
  - A `Path` positional completes file names, in its own slot; etcli-zig's
    offers nothing. In bash a `Path` flag steps into folders
    (`compopt -o filenames`) and names with spaces stay whole; fish has no
    global `-f`, which would remove files from a `Path` positional.
  - `--` ends flags and commands: after it only positionals complete.
  - The walk variable is `node`, not `path`, which is tied to `$PATH` in zsh
    and empties it there in etcli-zig's script (an etcli-zig bug to report).
  - Fish reads the line with `commandline -xpc`, falling back to `-opc`, and
    walks it once per command line.
  - The tree's `Completion` hints (below) are recorded by `WriteSchema` but
    not used by the scripts. `Choice` flags complete their choices and `Path`
    flags and positionals complete files, as etcli-zig does for the flags;
    there is no directories-only completion, and a positional of your own has
    no fixed values (only the built-in's shell argument does).
  - No dynamic completion: `cli.Completion.dynamic`, where the script asks the
    program for a flag's values, is not supported; the scripts never run the
    program.
  - No option to include hidden entries (etcli-zig's `scriptWithOptions`):
    `WriteCompletion` takes none, and hidden commands and flags are left out.

- The command schema: `WriteSchema` and `SchemaOptions`, which write
  etcli-zig's schema (version 1, flat layout, one line of JSON) for a tree,
  and the data it records: `Cmd.Doc` (`Doc`, `DocExample`, `ExitStatus`) and
  `Flag.Completion` and `Positional.Completion` (`Completion`,
  `CompletionKind` with `CompleteNone`, `CompleteValues`, `CompleteFiles`,
  `CompleteDirectories` and `CompleteDynamic`). New exported API, no break:
  the zero value of each new field keeps today's behaviour. The schema of
  etcli-zig's snapshot tree equals its snapshot file byte for byte
  (`testdata/etcli-zig/schema/tool.schema.json`, copied unchanged). `Check`
  reports an unknown completion kind, an empty, unsafe or duplicated
  completion value, `Values`
  on a kind that takes none, a doc example with no `Command` or a repeated
  title, an exit status with no `Desc`, a repeated one or one outside 0-255,
  and an empty note, see-also, file, bug or author entry. Help, `Parse` and
  `Dispatch` ignore `Doc` and `Completion`. The guide is
  `docs/guides/schema.md`.

  Deliberate differences from etcli-zig, each also in the doc comment of
  `WriteSchema` and in the guide:
  - `CompleteDynamic` is a marker with no callback: etcli-go has no
    `__complete` command, so `Check` cannot require one. The schema is the
    same.
  - The scripts ignore every hint, as above.
  - The exit status type is `ExitStatus` with an `int` code (etcli-zig:
    `ExitCode`, a `u8`), as `ExitCodes` is already `Run`'s policy; `Check`
    rejects a code outside 0-255. The JSON key is `exitCodes` either way.
  - Go cannot express an explicitly empty value: an empty
    `Deprecation.Replacement` or `Flag.Env` is written as `null` (etcli-zig
    writes `""` for one set to empty, and for an empty `env` also
    `"envBehavior":"cli-run-fallback"`; `null` for an unset one).
  - The schema is written at run time. There is no compile-time constant and
    no packaging artifact; a program writes the file itself.
  - The built-ins `Run` adds, such as `completion`, are not in the tree and so
    not in the schema.
  - `WriteSchema` does not call `Check`, so a tree etcli-zig would not compile
    still produces output.
  - Float defaults are written with Go's `strconv` `'f'` format. Only `1.5`,
    `2.0` and `0.125` are compared with etcli-zig's output; very large and
    very small values are not. A NaN or infinite default is written as
    `null`. A default of a Go type the kind does not take (such as an `int`,
    which `Check` rejects) is also `null`.
  - Doc reaches only the schema; etcli-go has no man-page output.

### Not yet

- Man pages.
