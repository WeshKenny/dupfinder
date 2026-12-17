# Changelog

All notable changes per version.

## [Unreleased]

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
