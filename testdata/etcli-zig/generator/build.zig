const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});
    const etcli_dep = b.dependency("etcli", .{ .target = target, .optimize = optimize });
    const cli_mod = etcli_dep.module("cli");
    const exe = b.addExecutable(.{
        .name = "agree",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{.{ .name = "cli", .module = cli_mod }},
        }),
    });
    b.installArtifact(exe);
    const run = b.addRunArtifact(exe);
    run.addPassthruArgs();
    b.step("run", "Run the generator").dependOn(&run.step);
}
