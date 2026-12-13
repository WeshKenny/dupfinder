# Changelog

All notable changes per version.

## [Unreleased]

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
