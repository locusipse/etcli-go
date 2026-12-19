//! Generator of etcli-zig's actual output for etcli-go's agreement tests.
//! Depends on etcli-zig by path (see build.zig.zon). Prints, to stdout:
//!
//!   @@@ <name> <byte length>\n<bytes>\n      one frame per help page
//!   E <name>\t<outcome>                       one line per parse case
//!   V <name>\t<tokens>                        one line per withEnv case
//!   S <tree> <variant>\t<json>                one line per schema: cli.schema.json
//!                                             of a tree under one set of options
//!
//! The trees here are mirrored by hand in etcli-go's tests (agreement_test.go).
//! The snapshot tree's Doc (integration_tests/snapshot_tree.zig) is not here, so
//! no schema is written for it; its schema is the copied snapshot file.

const std = @import("std");
const cli = @import("cli");

fn completeHosts(prefix: []const u8) []const []const u8 {
    _ = prefix;
    return &.{"localhost"};
}

// Tree A: etcli-zig's snapshot tree (integration_tests/snapshot_tree.zig).
const tool = cli.Cmd{
    .name = "tool",
    .desc = "Snapshot tool",
    .flags = &.{
        .{ .long = "--verbose", .short = 'v', .desc = "Verbose output", .kind = .bool, .default = .{ .bool = false } },
        .{ .long = "--debug", .short = 'd', .kind = .bool, .count = true, .desc = "Increase debug verbosity (repeatable)" },
        .{ .long = "--color", .kind = .choice, .choices = &.{ "auto", "always", "never" }, .default = .{ .choice = "auto" }, .desc = "When to colorize output" },
    },
    .flag_groups = &.{
        .{
            .name = "display",
            .mode = .required_one,
            .flags = &.{ "--verbose", "--color" },
            .desc = "Choose at least one display control.",
        },
    },
    .cmds = &.{
        .{
            .name = "run",
            .aliases = &.{"r"},
            .desc = "Run target",
            .flags = &.{
                .{ .long = "--name", .aliases = &.{"--target-name"}, .kind = .string, .desc = "Target name", .value_name = "NAME" },
                .{ .long = "--format", .short = 'f', .kind = .choice, .choices = &.{ "json", "text", "yaml" }, .default = .{ .choice = "text" }, .desc = "Output format" },
                .{ .long = "--rate", .kind = .float, .default = .{ .float = 1.5 }, .desc = "Sampling rate" },
                .{ .long = "--interval", .kind = .duration, .default = .{ .duration = 600 * 1_000_000_000 }, .desc = "Poll interval" },
                .{ .long = "--config", .kind = .path, .desc = "Config file path" },
                .{ .long = "--tag", .kind = .string, .list = true, .desc = "Repeatable tag" },
                .{ .long = "--host", .kind = .string, .completion = cli.Completion.dynamic(completeHosts), .desc = "Target host (dynamic)" },
            },
            .flag_groups = &.{
                .{
                    .name = "run-input",
                    .mode = .required_one,
                    .flags = &.{ "--name", "--host" },
                    .desc = "Choose at least one target input.",
                },
            },
            .positionals = &.{
                .{ .name = "target", .desc = "Target id", .kind = .string },
                .{ .name = "label", .desc = "Optional label", .kind = .string, .required = false, .default = .{ .string = "none" } },
            },
        },
    },
};

// Tree B: etcli-zig's inherited-help snapshot tree.
const inherited = cli.Cmd{
    .name = "tool",
    .desc = "Inherited help snapshot tool",
    .flags = &.{
        .{ .long = "--global", .short = 'g', .kind = .bool, .default = .{ .bool = false }, .desc = "Global flag" },
    },
    .cmds = &.{
        .{
            .name = "group",
            .desc = "Parent command",
            .flags = &.{
                .{ .long = "--profile", .kind = .string, .desc = "Profile name" },
            },
            .flag_groups = &.{
                .{
                    .name = "group-scope",
                    .mode = .required_one,
                    .flags = &.{ "--global", "--profile" },
                    .desc = "Choose a global or profile scope.",
                },
            },
            .cmds = &.{
                .{
                    .name = "run",
                    .desc = "Leaf command",
                    .flags = &.{
                        .{ .long = "--count", .short = 'c', .kind = .int, .default = .{ .int = 1 }, .desc = "Run count" },
                    },
                    .flag_groups = &.{
                        .{
                            .name = "leaf-scope",
                            .mode = .required_exactly_one,
                            .flags = &.{ "--profile", "--count" },
                            .desc = "Choose exactly one leaf scope.",
                        },
                    },
                },
            },
        },
    },
};

// Tree F: every help feature the snapshots do not reach (no env flags: the
// ENVIRONMENT line names cli.run in etcli-zig and Run in etcli-go).
const feat = cli.Cmd{
    .name = "feat",
    .desc = "Feature tree",
    .long_desc = "  Long lead-in of the root.\n  Second line, indented.",
    .flags = &.{
        .{ .long = "--global", .short = 'g', .kind = .bool, .default = .{ .bool = true }, .desc = "Global flag" },
        .{ .long = "--level", .short = 'l', .kind = .bool, .count = true, .desc = "Level" },
        .{ .long = "--hidden-root", .kind = .bool, .hidden = true, .desc = "Hidden root flag" },
        .{ .long = "--old-root", .kind = .string, .deprecated = .{ .message = "use the new one", .replacement = "--global" }, .desc = "Old root flag" },
    },
    .cmds = &.{
        .{
            .name = "alpha",
            .aliases = &.{ "a", "al" },
            .desc = "Alpha command",
            .long_desc = "Long alpha description.\n  Indented line.",
            .flags = &.{
                .{ .long = "--out", .short = 'o', .aliases = &.{ "--output", "--dest" }, .kind = .string, .desc = "Output file", .completion = cli.Completion.files },
                .{ .long = "--size", .kind = .int, .default = .{ .int = -3 }, .desc = "Size" },
                .{ .long = "--ratio", .kind = .float, .default = .{ .float = 2.0 }, .desc = "Ratio" },
                .{ .long = "--limit", .kind = .float, .default = .{ .float = 0.125 } },
                .{ .long = "--timeout", .kind = .duration, .default = .{ .duration = 90 * 1_000_000_000 }, .desc = "Timeout" },
                .{ .long = "--delay", .kind = .duration, .default = .{ .duration = 1500 * 1_000_000 }, .desc = "Delay" },
                .{ .long = "--zero", .kind = .duration, .default = .{ .duration = 0 } },
                .{ .long = "--hour", .kind = .duration, .default = .{ .duration = 7_200_000_000_000 } },
                .{ .long = "--tiny", .kind = .duration, .default = .{ .duration = 1_234 } },
                .{ .long = "--mode", .kind = .choice, .choices = &.{ "a", "b", "c" }, .default = .{ .choice = "b" }, .desc = "Mode" },
                .{ .long = "--path", .kind = .path, .default = .{ .path = "/tmp/x" }, .desc = "Path" },
                .{ .long = "--label", .kind = .string, .default = .{ .string = "hi" }, .desc = "Label", .completion = cli.Completion.valueChoices(&.{ "hi", "yo", "a-b_c.d/e@f%g+h,i=j" }) },
                .{ .long = "--names", .kind = .string, .list = true, .desc = "Names", .completion = cli.Completion.directories },
                .{ .long = "--on", .kind = .bool, .default = .{ .bool = true }, .desc = "On" },
                .{ .long = "--need", .kind = .string, .required = true, .desc = "Needed" },
                .{ .long = "--maybe", .kind = .int },
                .{ .long = "--secret", .kind = .string, .hidden = true, .desc = "Secret flag" },
                .{ .long = "--legacy", .kind = .string, .deprecated = .{ .message = "old", .replacement = "--out" }, .desc = "Legacy flag" },
                .{ .long = "--gone", .kind = .bool, .deprecated = .{ .message = "removed soon" } },
                .{ .long = "--moved", .kind = .bool, .deprecated = .{ .replacement = "--on" } },
                .{ .long = "--a-very-long-flag-name-here", .short = 'x', .aliases = &.{"--also-long-alias"}, .kind = .string, .desc = "Long label" },
            },
            .flag_groups = &.{
                .{ .name = "g1", .mode = .mutually_exclusive, .flags = &.{ "--out", "--label" }, .desc = "Pick one." },
                .{ .name = "g2", .mode = .required_exactly_one, .flags = &.{ "--need", "--maybe" } },
                .{ .name = "g3", .mode = .required_one, .flags = &.{"--secret"}, .desc = "Hidden group." },
                .{ .name = "a-very-long-group-name", .mode = .required_one, .flags = &.{ "--mode", "--path" }, .desc = "Long group." },
            },
            .positionals = &.{
                .{ .name = "src", .kind = .path, .desc = "Source", .completion = cli.Completion.files },
                .{ .name = "dst", .required = false, .default = .{ .string = "out" }, .desc = "Destination", .completion = cli.Completion.valueChoices(&.{ "out", "err" }) },
                .{ .name = "n", .kind = .int, .required = false, .default = .{ .int = 7 }, .completion = cli.Completion.directories },
                .{ .name = "t", .kind = .duration, .required = false, .default = .{ .duration = 7_200_000_000_000 }, .desc = "Time" },
                .{ .name = "flag", .kind = .bool, .required = false },
                .{ .name = "a-long-positional-name", .kind = .float, .required = false, .desc = "Long" },
            },
            .rest_field = "rest",
            .doc = .{
                .examples = &.{
                    .{ .command = "feat alpha in" },
                    .{ .title = "Titled", .command = "feat alpha --out x in", .desc = "Writes to x." },
                },
                .exit_codes = &.{
                    .{ .code = 0, .desc = "Success." },
                    .{ .code = 3, .desc = "Partial failure." },
                },
                .see_also = &.{ "feat(1)", "other(7)" },
                .notes = &.{ "First note.", "Second \"quoted\" note." },
                .files = &.{ "/etc/feat.conf", "~/.featrc" },
                .bugs = &.{"None known."},
                .authors = &.{ "A. Author", "B. Author" },
                .homepage = "https://example.test/feat",
                .license = "MIT",
                .copyright = "Copyright (c) 2026 Example",
                .version = "1.2.3",
                .source_url = "https://example.test/feat/src",
            },
        },
        .{ .name = "beta", .hidden = true, .desc = "Hidden command" },
        .{ .name = "gamma", .deprecated = .{ .message = "legacy", .replacement = "alpha" }, .desc = "Deprecated command" },
        .{
            .name = "delta",
            .desc = "Group command",
            .flags = &.{.{ .long = "--dflag", .kind = .string, .desc = "Group flag" }},
            .cmds = &.{
                .{ .name = "dx", .desc = "Leaf x", .flags = &.{.{ .long = "--xflag", .kind = .int, .desc = "X flag" }}, .positionals = &.{.{ .name = "item" }} },
                .{ .name = "dy", .deprecated = .{ .message = "gone" }, .desc = "Deprecated leaf" },
                .{ .name = "dz", .hidden = true, .desc = "Hidden leaf", .aliases = &.{"zz"} },
            },
        },
        .{ .name = "epsilon", .aliases = &.{ "eps", "e" }, .cmds = &.{.{ .name = "inner" }} },
    },
};

fn noSpaces(s: []const u8) ?[]const u8 {
    if (std.mem.indexOfScalar(u8, s, ' ') != null) return "must not contain spaces";
    return null;
}

fn smallInt(s: []const u8) ?[]const u8 {
    if (s.len > 3) return "too long";
    return null;
}

// Tree E: the tree of the error cases.
const errtool = cli.Cmd{
    .name = "tool",
    .desc = "Error tree",
    .flags = &.{
        .{ .long = "--verbose", .short = 'v', .kind = .bool },
        .{ .long = "--debug", .short = 'd', .kind = .bool, .count = true },
        .{ .long = "--profile", .kind = .string },
        .{ .long = "--dir", .kind = .path },
    },
    .cmds = &.{
        .{
            .name = "task",
            .aliases = &.{"t"},
            .desc = "Manage tasks",
            .cmds = &.{
                .{
                    .name = "add",
                    .flags = &.{
                        .{ .long = "--title", .aliases = &.{"--name"}, .short = 'T', .kind = .string, .validator = noSpaces },
                        .{ .long = "--priority", .short = 'p', .kind = .int, .default = .{ .int = 100 } },
                        .{ .long = "--rate", .kind = .float },
                        .{ .long = "--wait", .kind = .duration },
                        .{ .long = "--fmt", .kind = .choice, .choices = &.{ "json", "text", "yaml" } },
                        .{ .long = "--tag", .kind = .string, .list = true },
                        .{ .long = "--kind", .kind = .choice, .choices = &.{ "alpha", "beta" }, .list = true },
                        .{ .long = "--force", .kind = .bool, .default = .{ .bool = false } },
                        .{ .long = "--due", .kind = .path },
                        .{ .long = "--code", .kind = .string, .validator = smallInt },
                    },
                    .positionals = &.{
                        .{ .name = "scope", .required = false },
                    },
                },
                .{
                    .name = "done",
                    .flags = &.{
                        .{ .long = "--when", .kind = .string, .required = true },
                    },
                    .positionals = &.{
                        .{ .name = "id", .kind = .int, .validator = smallInt },
                        .{ .name = "flag", .kind = .bool, .required = false },
                        .{ .name = "wait", .kind = .duration, .required = false },
                        .{ .name = "ratio", .kind = .float, .required = false },
                    },
                },
            },
        },
        .{
            .name = "optional",
            .flags = &.{
                .{ .long = "--json", .kind = .bool },
                .{ .long = "--yaml", .kind = .bool },
            },
            .flag_groups = &.{
                .{ .name = "output", .mode = .mutually_exclusive, .flags = &.{ "--json", "--yaml" } },
            },
        },
        .{
            .name = "pick",
            .flags = &.{
                .{ .long = "--a", .kind = .bool },
                .{ .long = "--b", .short = 'b', .kind = .string },
                .{ .long = "--x", .kind = .bool },
                .{ .long = "--y", .kind = .bool },
            },
            .flag_groups = &.{
                .{ .name = "need-one", .mode = .required_one, .flags = &.{ "--a", "--b" } },
                .{ .name = "one-of", .mode = .required_exactly_one, .flags = &.{ "--x", "--y" } },
            },
            .positionals = &.{.{ .name = "first" }},
        },
        .{ .name = "solo" },
        .{ .name = "pair", .positionals = &.{ .{ .name = "left" }, .{ .name = "right", .required = false } } },
        .{ .name = "take", .rest_field = "tail", .positionals = &.{.{ .name = "first" }} },
        .{ .name = "skip", .allow_extra_positionals = true, .positionals = &.{.{ .name = "first", .required = false }} },
        .{ .name = "loose", .allow_unknown_flags = true, .positionals = &.{.{ .name = "word" }} },
        .{ .name = "num", .positionals = &.{ .{ .name = "n", .kind = .int }, .{ .name = "m", .kind = .float, .required = false } } },
        .{ .name = "secret", .hidden = true },
        .{ .name = "old", .deprecated = .{ .message = "gone" } },
        .{ .name = "both", .cmds = &.{.{ .name = "child", .flags = &.{.{ .long = "--c", .kind = .bool }} }}, .run = cli.handler(noop) },
    },
};

fn noop(args_ptr: *const anyopaque) anyerror!void {
    _ = args_ptr;
}

const Case = struct { name: []const u8, argv: []const []const u8 };

const err_cases = [_]Case{
    .{ .name = "typo-subcommand", .argv = &.{ "tool", "-v", "tsak" } },
    .{ .name = "invalid-choice-suggestion", .argv = &.{ "tool", "task", "add", "--fmt", "jsn" } },
    .{ .name = "group-mutually-exclusive", .argv = &.{ "tool", "optional", "--json", "--yaml" } },
    .{ .name = "empty-argv", .argv = &.{} },
    .{ .name = "program-name-only", .argv = &.{"tool"} },
    .{ .name = "bare-group", .argv = &.{ "tool", "task" } },
    .{ .name = "bare-group-alias", .argv = &.{ "tool", "t" } },
    .{ .name = "help-flag", .argv = &.{ "tool", "task", "add", "-h", "--bogus" } },
    .{ .name = "help-after-dashdash", .argv = &.{ "tool", "solo", "--", "--help" } },
    .{ .name = "help-as-flag-value", .argv = &.{ "tool", "--profile", "--help" } },
    .{ .name = "subcommand-no-suggestion", .argv = &.{ "tool", "zzzzzzzz" } },
    .{ .name = "subcommand-nested", .argv = &.{ "tool", "task", "nope" } },
    .{ .name = "subcommand-nested-suggestion", .argv = &.{ "tool", "task", "don" } },
    .{ .name = "subcommand-alias-suggestion", .argv = &.{ "tool", "tas" } },
    .{ .name = "subcommand-after-flag-value", .argv = &.{ "tool", "--profile", "task", "task", "add", "--title", "x" } },
    .{ .name = "subcommand-after-flag-value-unknown", .argv = &.{ "tool", "--profile", "task" } },
    .{ .name = "subcommand-word-after-flags", .argv = &.{ "tool", "-v", "--dir", "d", "nope" } },
    .{ .name = "missing-subcommand-group", .argv = &.{ "tool", "task", "-v" } },
    .{ .name = "missing-subcommand-root", .argv = &.{ "tool", "--dir", "d" } },
    .{ .name = "missing-subcommand-dashdash", .argv = &.{ "tool", "--" } },
    .{ .name = "version-flag-not-builtin", .argv = &.{ "tool", "--version" } },
    .{ .name = "version-word-not-builtin", .argv = &.{ "tool", "version" } },
    .{ .name = "empty-token-skipped", .argv = &.{ "tool", "", "task", "" } },
    .{ .name = "unknown-flag-suggestion", .argv = &.{ "tool", "task", "add", "--titel", "x" } },
    .{ .name = "unknown-flag-suggestion-equals", .argv = &.{ "tool", "task", "add", "--titel=x" } },
    .{ .name = "unknown-flag-no-suggestion", .argv = &.{ "tool", "task", "add", "--zzzzzzzzzz" } },
    .{ .name = "unknown-flag-short", .argv = &.{ "tool", "task", "add", "-z" } },
    .{ .name = "unknown-flag-short-suggestion", .argv = &.{ "tool", "task", "add", "-U" } },
    .{ .name = "unknown-flag-bundle", .argv = &.{ "tool", "task", "add", "-vz" } },
    .{ .name = "unknown-flag-bundle-nonbool", .argv = &.{ "tool", "task", "add", "-vT" } },
    .{ .name = "unknown-flag-negated-count", .argv = &.{ "tool", "task", "add", "--no-debug" } },
    .{ .name = "unknown-flag-alias-suggestion", .argv = &.{ "tool", "task", "add", "--nam", "x" } },
    .{ .name = "unknown-flag-before-subcommand", .argv = &.{ "tool", "--bogus", "task", "add" } },
    .{ .name = "missing-value", .argv = &.{ "tool", "task", "add", "--title" } },
    .{ .name = "missing-value-short", .argv = &.{ "tool", "task", "add", "-T" } },
    .{ .name = "missing-value-flag-of-leaf-as-subcommand", .argv = &.{ "tool", "task", "--title", "add" } },
    .{ .name = "invalid-int", .argv = &.{ "tool", "task", "add", "--priority", "abc" } },
    .{ .name = "invalid-int-empty", .argv = &.{ "tool", "task", "add", "--priority=" } },
    .{ .name = "invalid-int-float", .argv = &.{ "tool", "task", "add", "-p", "1.5" } },
    .{ .name = "invalid-int-attached", .argv = &.{ "tool", "task", "add", "-p9x" } },
    .{ .name = "invalid-float", .argv = &.{ "tool", "task", "add", "--rate", "fast" } },
    .{ .name = "invalid-duration", .argv = &.{ "tool", "task", "add", "--wait", "1h30m" } },
    .{ .name = "invalid-duration-fraction", .argv = &.{ "tool", "task", "add", "--wait", "1.5h" } },
    .{ .name = "invalid-duration-sign", .argv = &.{ "tool", "task", "add", "--wait=-5s" } },
    .{ .name = "invalid-bool-inline", .argv = &.{ "tool", "task", "add", "--force=maybe" } },
    .{ .name = "invalid-choice-no-suggestion", .argv = &.{ "tool", "task", "add", "--fmt", "zzzzzz" } },
    .{ .name = "invalid-choice-case", .argv = &.{ "tool", "task", "add", "--fmt", "JSON" } },
    .{ .name = "invalid-list-choice", .argv = &.{ "tool", "task", "add", "--kind", "alpha", "--kind", "alpa" } },
    .{ .name = "invalid-validator-message", .argv = &.{ "tool", "task", "add", "--title", "a b" } },
    .{ .name = "invalid-validator-inline", .argv = &.{ "tool", "task", "add", "--name=a b" } },
    .{ .name = "invalid-validator-short", .argv = &.{ "tool", "task", "add", "-Ta b" } },
    .{ .name = "invalid-validator-before-kind", .argv = &.{ "tool", "task", "add", "--code", "12345" } },
    .{ .name = "invalid-positional-int", .argv = &.{ "tool", "task", "done", "--when", "now", "x" } },
    .{ .name = "invalid-positional-validator", .argv = &.{ "tool", "task", "done", "--when", "now", "12345" } },
    .{ .name = "invalid-positional-bool", .argv = &.{ "tool", "task", "done", "--when", "now", "1", "maybe" } },
    .{ .name = "invalid-positional-duration", .argv = &.{ "tool", "task", "done", "--when", "now", "1", "true", "5x" } },
    .{ .name = "invalid-positional-float", .argv = &.{ "tool", "task", "done", "--when", "now", "1", "true", "5s", "nope" } },
    .{ .name = "missing-required", .argv = &.{ "tool", "task", "done" } },
    .{ .name = "missing-required-before-positional", .argv = &.{ "tool", "task", "done", "7" } },
    .{ .name = "missing-required-positional", .argv = &.{ "tool", "task", "done", "--when", "now" } },
    .{ .name = "missing-required-positional-pair", .argv = &.{ "tool", "pair" } },
    .{ .name = "too-many-positionals", .argv = &.{ "tool", "solo", "extra" } },
    .{ .name = "too-many-positionals-second", .argv = &.{ "tool", "pair", "a", "b", "c", "d" } },
    .{ .name = "too-many-after-dashdash", .argv = &.{ "tool", "solo", "--", "-x" } },
    .{ .name = "duplicate-flag", .argv = &.{ "tool", "task", "add", "--title", "a", "--title", "b" } },
    .{ .name = "duplicate-flag-mixed-spellings", .argv = &.{ "tool", "task", "add", "--title", "a", "-T", "b" } },
    .{ .name = "duplicate-flag-alias", .argv = &.{ "tool", "task", "add", "--title=a", "--name=b" } },
    .{ .name = "duplicate-bool", .argv = &.{ "tool", "task", "add", "-v", "-v" } },
    .{ .name = "duplicate-bool-bundle", .argv = &.{ "tool", "task", "add", "-vv" } },
    .{ .name = "duplicate-negation", .argv = &.{ "tool", "task", "add", "--force", "--no-force" } },
    .{ .name = "duplicate-short-attached", .argv = &.{ "tool", "task", "add", "-Ta", "-Tb" } },
    .{ .name = "group-required-one-none", .argv = &.{ "tool", "pick", "--x", "first" } },
    .{ .name = "group-exactly-one-none", .argv = &.{ "tool", "pick", "--a", "first" } },
    .{ .name = "group-exactly-one-two", .argv = &.{ "tool", "pick", "--a", "--x", "--y", "first" } },
    .{ .name = "group-required-before-positional", .argv = &.{ "tool", "pick" } },
    .{ .name = "group-negation-counts", .argv = &.{ "tool", "optional", "--json", "--no-yaml" } },
    .{ .name = "group-inline-bool-counts", .argv = &.{ "tool", "optional", "--no-json", "--yaml=false" } },
    .{ .name = "ok-simple", .argv = &.{ "tool", "task", "add", "--title", "x" } },
    .{ .name = "ok-alias", .argv = &.{ "tool", "t", "add", "-Tx", "--priority=-3", "scope" } },
    .{ .name = "ok-bundle", .argv = &.{ "tool", "task", "add", "-vdd" } },
    .{ .name = "ok-count-equals", .argv = &.{ "tool", "-d", "--debug=false", "solo" } },
    .{ .name = "ok-negative-positional", .argv = &.{ "tool", "num", "-5" } },
    .{ .name = "ok-negative-float-after-dashdash", .argv = &.{ "tool", "num", "1", "--", "-1.5" } },
    .{ .name = "error-negative-float-no-dashdash", .argv = &.{ "tool", "num", "1", "-1.5" } },
    .{ .name = "ok-subcommand-after-positional", .argv = &.{ "tool", "foo", "pair", "x" } },
    .{ .name = "ok-rest", .argv = &.{ "tool", "take", "a", "b", "c" } },
    .{ .name = "ok-skip", .argv = &.{ "tool", "skip", "a", "b", "c" } },
    .{ .name = "ok-loose-unknown", .argv = &.{ "tool", "loose", "--zzz", "val", "word" } },
    .{ .name = "loose-swallows-positional", .argv = &.{ "tool", "loose", "--zzz", "word" } },
    .{ .name = "ok-loose-unknown-then-flag", .argv = &.{ "tool", "loose", "--zzz", "--yyy", "word" } },
    .{ .name = "ok-hidden", .argv = &.{ "tool", "secret" } },
    .{ .name = "ok-deprecated", .argv = &.{ "tool", "old" } },
    .{ .name = "ok-leaf-with-children-bare", .argv = &.{ "tool", "both" } },
    .{ .name = "ok-leaf-with-children", .argv = &.{ "tool", "both", "child", "--c" } },
    .{ .name = "ok-dashdash-help-positional", .argv = &.{ "tool", "take", "--", "--help", "-h" } },
    .{ .name = "ok-single-dash-positional", .argv = &.{ "tool", "pair", "-" } },
    .{ .name = "empty-flag-value", .argv = &.{ "tool", "task", "add", "--title=", "--fmt=" } },
    .{ .name = "empty-flag-value-separate", .argv = &.{ "tool", "task", "add", "--title", "" } },
};

fn writeOutcome(comptime root: cli.Cmd, w: *std.Io.Writer, c: Case) !void {
    var detail: cli.Detail = undefined;
    const result = cli.parse(root, c.argv, &detail) catch {
        // formatError writes "error: ...\n"; keep the line, drop the newline.
        var buf: [1024]u8 = undefined;
        var fw: std.Io.Writer = .fixed(&buf);
        try cli.formatError(detail, &fw);
        const line = fw.buffered();
        try w.print("E {s}\t{s}\n", .{ c.name, std.mem.trimEnd(u8, line, "\n") });
        return;
    };
    switch (result) {
        .help => |path| {
            try w.print("E {s}\thelp", .{c.name});
            for (path) |seg| try w.print(" {s}", .{seg});
            try w.print("\n", .{});
        },
        .match => |u| {
            try w.print("E {s}\tok {s}\n", .{ c.name, @tagName(std.meta.activeTag(u)) });
        },
    }
}

fn frame(w: *std.Io.Writer, name: []const u8, text: []const u8) !void {
    try w.print("@@@ {s} {d}\n", .{ name, text.len });
    try w.writeAll(text);
    try w.writeAll("\n");
}

const Variant = struct { name: []const u8, opts: cli.help.Options };

const variants = [_]Variant{
    .{ .name = "plain", .opts = .{} },
    .{ .name = "color", .opts = .{ .color = true } },
    .{ .name = "w40", .opts = .{ .width = 40 } },
    .{ .name = "w48", .opts = .{ .width = 48 } },
    .{ .name = "w49", .opts = .{ .width = 49 } },
    .{ .name = "hidden", .opts = .{ .include_hidden = true } },
    .{ .name = "nodep", .opts = .{ .include_deprecated = false } },
    .{ .name = "color-w40-hidden", .opts = .{ .color = true, .width = 40, .include_hidden = true } },
    .{ .name = "hidden-nodep", .opts = .{ .include_hidden = true, .include_deprecated = false } },
};

fn helpFrames(comptime root: cli.Cmd, comptime tree: []const u8, comptime paths: []const []const []const u8, w: *std.Io.Writer) !void {
    inline for (paths) |path| {
        inline for (variants) |v| {
            const text = comptime cli.helpTextWithOptions(root, path, v.opts);
            comptime var label: []const u8 = tree;
            inline for (path) |seg| label = label ++ " " ++ seg;
            try frame(w, label ++ " " ++ v.name, text);
        }
    }
}

// Tree V: environment fallback.
const envtool = cli.Cmd{
    .name = "envt",
    .flags = &.{
        .{ .long = "--profile", .kind = .string, .env = "ENVT_PROFILE" },
        .{ .long = "--verbose", .short = 'v', .kind = .bool, .env = "ENVT_VERBOSE" },
        .{ .long = "--ledger", .kind = .string, .env = "ENVT_LEDGER" },
        .{ .long = "--directory", .short = 'D', .kind = .string },
    },
    .flag_groups = &.{
        .{ .name = "where", .mode = .required_exactly_one, .flags = &.{ "--directory", "--ledger" } },
    },
    .cmds = &.{
        .{
            .name = "run",
            .aliases = &.{"r"},
            .flags = &.{
                .{ .long = "--count", .kind = .int, .env = "ENVT_COUNT" },
                .{ .long = "--tag", .kind = .string, .list = true, .env = "ENVT_TAG" },
                .{ .long = "--name", .aliases = &.{"--nm"}, .short = 'n', .kind = .string, .env = "ENVT_NAME" },
                .{ .long = "--force", .short = 'f', .kind = .bool, .env = "ENVT_FORCE" },
                .{ .long = "--dry", .kind = .bool, .env = "ENVT_DRY" },
                .{ .long = "--level", .short = 'l', .kind = .bool, .count = true, .env = "ENVT_LEVEL" },
            },
            .flag_groups = &.{
                .{ .name = "mode", .mode = .mutually_exclusive, .flags = &.{ "--force", "--dry" } },
                .{ .name = "any", .mode = .required_one, .flags = &.{ "--name", "--count" } },
            },
            .positionals = &.{.{ .name = "target", .required = false }},
        },
        .{
            .name = "grp",
            .cmds = &.{
                .{ .name = "leaf", .flags = &.{.{ .long = "--zone", .kind = .string, .env = "ENVT_ZONE" }} },
            },
        },
    },
};

fn envLookup(name: []const u8) ?[]const u8 {
    const table = [_][2][]const u8{
        .{ "ENVT_PROFILE", "prod" },
        .{ "ENVT_VERBOSE", "true" },
        .{ "ENVT_LEDGER", "L1" },
        .{ "ENVT_COUNT", "5" },
        .{ "ENVT_TAG", "a,b" },
        .{ "ENVT_NAME", "nm" },
        .{ "ENVT_FORCE", "false" },
        .{ "ENVT_DRY", "yes" },
        .{ "ENVT_LEVEL", "9" },
        .{ "ENVT_ZONE", "z" },
    };
    for (table) |kv| if (std.mem.eql(u8, kv[0], name)) return kv[1];
    return null;
}

const env_cases = [_]Case{
    .{ .name = "env-root-only", .argv = &.{ "envt", "run" } },
    .{ .name = "env-program-only", .argv = &.{"envt"} },
    .{ .name = "env-bare-group", .argv = &.{ "envt", "grp" } },
    .{ .name = "env-group-leaf", .argv = &.{ "envt", "grp", "leaf" } },
    .{ .name = "env-flag-present-long", .argv = &.{ "envt", "run", "--profile", "dev" } },
    .{ .name = "env-flag-present-inline", .argv = &.{ "envt", "run", "--profile=dev" } },
    .{ .name = "env-flag-present-before-path", .argv = &.{ "envt", "--profile", "dev", "run" } },
    .{ .name = "env-flag-present-negation", .argv = &.{ "envt", "run", "--no-verbose" } },
    .{ .name = "env-flag-present-short", .argv = &.{ "envt", "run", "-v" } },
    .{ .name = "env-flag-present-bundle", .argv = &.{ "envt", "run", "-vf" } },
    .{ .name = "env-flag-present-attached-short", .argv = &.{ "envt", "run", "-nvalue" } },
    .{ .name = "env-flag-present-alias", .argv = &.{ "envt", "run", "--nm", "x" } },
    .{ .name = "env-value-looks-like-flag", .argv = &.{ "envt", "run", "--name", "--count" } },
    .{ .name = "env-after-dashdash", .argv = &.{ "envt", "run", "--", "--profile" } },
    .{ .name = "env-group-partner-present", .argv = &.{ "envt", "run", "--directory", "D" } },
    .{ .name = "env-group-partner-short", .argv = &.{ "envt", "run", "-D", "D" } },
    .{ .name = "env-mutually-exclusive-partner", .argv = &.{ "envt", "run", "--dry" } },
    .{ .name = "env-required-one-partner", .argv = &.{ "envt", "run", "--name", "x" } },
    .{ .name = "env-alias-command", .argv = &.{ "envt", "r", "target" } },
    .{ .name = "env-positional", .argv = &.{ "envt", "run", "target", "more" } },
    .{ .name = "env-subcommand-after-flag", .argv = &.{ "envt", "-v", "run" } },
    .{ .name = "env-empty-token", .argv = &.{ "envt", "", "run", "" } },
    .{ .name = "env-unknown-command", .argv = &.{ "envt", "nope" } },
    .{ .name = "env-empty-argv", .argv = &.{} },
};

fn writeEnv(w: *std.Io.Writer, c: Case) !void {
    const out = cli.withEnv(envtool, c.argv, envLookup);
    try w.print("V {s}\t", .{c.name});
    for (out) |tok| try w.print("[{s}]", .{tok});
    try w.print("\n", .{});
}

const SchemaVariant = struct { name: []const u8, opts: cli.schema.Options };

// Each set of options etcli-go's SchemaOptions can express, alone and combined.
const schema_variants = [_]SchemaVariant{
    .{ .name = "default", .opts = .{} },
    .{ .name = "hidden", .opts = .{ .include_hidden = true } },
    .{ .name = "nodep", .opts = .{ .include_deprecated = false } },
    .{ .name = "hidden-nodep", .opts = .{ .include_hidden = true, .include_deprecated = false } },
    .{ .name = "noinherited", .opts = .{ .include_inherited_flags = false } },
    .{ .name = "nodocs", .opts = .{ .include_docs = false } },
    .{ .name = "noenv", .opts = .{ .include_env_metadata = false } },
    .{ .name = "tree", .opts = .{ .include_command_tree = true } },
    .{ .name = "tree-hidden", .opts = .{ .include_command_tree = true, .include_hidden = true } },
    .{ .name = "bare", .opts = .{
        .include_command_tree = true,
        .include_deprecated = false,
        .include_docs = false,
        .include_env_metadata = false,
        .include_inherited_flags = false,
    } },
};

// The schema is one line of JSON: strings escape their newlines and tabs.
fn schemaLines(comptime root: cli.Cmd, comptime tree: []const u8, w: *std.Io.Writer) !void {
    inline for (schema_variants) |v| {
        const text = comptime cli.schema.json(root, v.opts);
        try w.print("S {s} {s}\t{s}\n", .{ tree, v.name, text });
    }
}

comptime {
    cli.validate(tool);
    cli.validate(inherited);
    cli.validate(feat);
    cli.validate(errtool);
    cli.validate(envtool);
}

pub fn main(init: std.process.Init) !void {
    var stdout_buf: [65536]u8 = undefined;
    var stdout_writer: std.Io.File.Writer = .init(.stdout(), init.io, &stdout_buf);
    const w = &stdout_writer.interface;

    try helpFrames(tool, "tool", &.{ &.{}, &.{"run"} }, w);
    try helpFrames(inherited, "inherited", &.{ &.{}, &.{"group"}, &.{ "group", "run" } }, w);
    try helpFrames(feat, "feat", &.{
        &.{},
        &.{"alpha"},
        &.{"beta"},
        &.{"gamma"},
        &.{"delta"},
        &.{ "delta", "dx" },
        &.{ "delta", "dy" },
        &.{ "delta", "dz" },
        &.{"epsilon"},
        &.{ "epsilon", "inner" },
    }, w);
    inline for (err_cases) |c| try writeOutcome(errtool, w, c);
    inline for (env_cases) |c| try writeEnv(w, c);
    try schemaLines(feat, "feat", w);
    try schemaLines(inherited, "inherited", w);
    try schemaLines(envtool, "envt", w);
    try w.flush();
}
