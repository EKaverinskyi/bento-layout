# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `env --layout <layout> [--bento-root <dir>]` command: prints POSIX shell code that adds the layout's `on_path` folders to `PATH`, for use as `eval "$(bento-layout env ...)"` in `.zshrc` or `.bashrc`. The bento root is `--bento-root` or the `BENTO_ROOT` environment variable. Prints nothing and exits 0 if the root does not exist (drive not mounted); skips missing folders and folders already on `PATH`. Changes nothing on disk.
- `env install --layout <layout> --bento-root <dir> [--rc <file>] [--dry-run]`: writes one line to a shell startup file (`--rc`, or `~/.zshrc` / `~/.bashrc` from `$SHELL`) that exports `BENTO_ROOT` (from `--bento-root`, or the current `$BENTO_ROOT`) and runs the `eval` line, preceded by a `# bento-layout:` comment. Running it again, or after a change, replaces that comment and the line after it, so the file keeps one such line. The layout and root are checked first; on any error, or if the file has more than one such comment, the file is not changed. A `--bento-root` that does not exist gives a warning but is still written. Edits through symlinks and writes atomically, and keeps the final newline.
- `env uninstall [--rc <file>] [--dry-run]`: removes the comment and line written by `env install` (and the blank line before them) from the startup file. Does nothing if they are not there, keeps any other line, and leaves the file unchanged on error.

## [0.1.0] - 2026-11-16

### Added

- `check --layout <layout> --path <dir>` command and rule engine (ported from the Python prototype): both flags are required. Checks the layout against the universal rules (`--rules`, default `<layouts-dir>/rules.toml`) and its own rules and scenarios, then compares the real directory with it. Missing folders fail, extra folders are only listed. Exits 1 on any failure or incomplete layout.
- `init <layout> <target>` command: loads a layout (by path or by name from `--layouts-dir`) and creates its folders in the given target directory (required; use `.` for the current one); supports `--dry-run` and never changes existing folders.
- Layout loader (`internal/layout`): reads any layout directory with the same structure and validates its folder paths.
- Project description and high-level roadmap.
- Repository boilerplate: README, license, editor and git settings, markdown linting and pre-commit hooks.
- First layout definition, `personal`, in `layouts/personal/`: the folder tree, layout-specific rules and scenarios.
- Universal layout rules that every layout must follow, in `layouts/rules.toml`.
- Go project skeleton: a cobra CLI with a `version` command.
- Makefile with `build`, `test`, `lint`, `fmt` and `check` targets, and golangci-lint configuration with a pre-commit hook.
- GitHub Actions CI on every push: markdown checks, Go lint, workflow lint (actionlint) and tests on Linux and macOS. Binaries for all four target platforms are built on every push and kept as artifacts for 30 days.
- Releases: pushing a `v*.*.*` tag runs CI, then GoReleaser publishes archives and checksums for Linux and macOS (amd64 and arm64) as a GitHub Release.
