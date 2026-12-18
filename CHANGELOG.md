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
- A quickstart (`docs/quickstart.md`), eight guides (`docs/guides/`) and the
  examples they copy from (`examples/`), as Go tests whose output is checked.
  A test fails when a Go block or a transcript in the README or `docs/`
  differs from its example.
- Shell completions for bash, zsh and fish: `WriteCompletion`, `Shell` (with
  `Bash`, `Zsh`, `Fish`, `String` and `ParseShell`) and the opt-in
  `Options.Completion`, which makes `Run` answer `completion <shell>`. The
  scripts are etcli-go's own, from the tree alone, and are not etcli-zig's;
  they are pinned in `testdata/completion/`, and a test runs them in the
  installed shells. etcli-zig's dynamic completion (`cli.Completion.dynamic`,
  which asks the program for a flag's values) is not supported: the scripts
  offer only the values declared in the tree. New exported API, no break.

### Not yet

- Man pages and the command schema.
