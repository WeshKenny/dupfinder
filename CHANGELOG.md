# Changelog

All notable changes per version.

## [Unreleased]

## [0.3.1] - 2026-12-20

Small improvements for the flags.

### Changed

- `.git` folders are always skipped, even with `--include-projects`.
- `--keep` is checked right at the start, before scanning. An unknown value stops dupfinder at once (exit code `2`, wrong usage).
- Clearer help text for `--keep`.

### Added

- Test that a `.git` folder is skipped with `--include-projects`.

## [0.3.0] - 2026-12-20

dupfinder now skips files and folders that are no real duplicates or should never be touched.

### Added

- Empty files (0 bytes) are skipped. They all look the same, but are no real duplicates.
- Project folders are skipped with everything inside: folders with a `.git` inside and folders called `node_modules` (`scan.IsProject`).
- If the start folder is a project folder, dupfinder stops with a message (exit code `1`).
- `--include-projects` flag: scan project folders anyway.
- Tests for skipping empty files, git projects, `node_modules` and for `--include-projects`.

### Changed

- `scan.Walk` takes a second value: `Walk(dir, includeProjects)`.

## [0.2.0] - 2026-12-17

dupfinder now shows which copy of a duplicate group you should keep.

### Added

- `[keep]` in the output marks the copy to keep in each group.
- `--keep oldest|newest` flag: keep the oldest (default) or the newest copy, based on the last modified date.
- New package `internal/cleanup` with `OldestFile` and `NewestFile`, with tests.
- Unknown values for `--keep` stop the program with an error message.

### Fixed

- Summary uses singular for one: `1 group`, `1 extra file` (was `1 groups`, `1 extra files`).

## [0.1.0] - 2026-12-13

First version: dupfinder finds duplicate files in a folder.

### Added

- Walk through a folder and all subfolders and group files by size (`internal/scan`).
- Hash files with the same size (SHA-256) and keep only files with the same content (`internal/hasher`).
- Readable output: number of copies, size per file, number of extra files and wasted space (`internal/report`).
- `--version` flag (version is set at build time with `-ldflags`).
- Exit codes: `0` ok, `1` error, `2` wrong usage.
- Tests for `scan` and `hasher`.
- GitHub Actions CI: `go vet`, `go test`, `go build` on every push and pull request to `main`.
