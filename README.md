# dupfinder

A small command-line tool written in Go that finds duplicate files in a folder (for example in your Downloads).

Only uses the Go standard library. Works on Windows, Linux and macOS. No admin rights needed.

## Example

```
> dupfinder E:\Downloads
Scanning: E:\Downloads

3 copies (2.1 GB each):
  [keep] E:\Downloads\old\debian-12.iso
         E:\Downloads\debian-12.iso
         E:\Downloads\debian-12 (1).iso

2 copies (1.2 MB each):
  [keep] E:\Downloads\invoice.pdf
         E:\Downloads\invoice (1).pdf

Found: 2 groups, 3 extra files
Wasted: 4.2 GB
```

`[keep]` marks the copy you should keep (default: the **oldest** file, by last modified date).
dupfinder only **shows** duplicates. It does not delete or move anything.

## How it works

1. Group all files by **size** (fast, no file is read).
2. Hash only files with the same size (SHA-256 = fingerprint of the content).
3. Same hash = same content = duplicate.

### What is skipped

- **Empty files** (0 bytes): no real duplicates.
- **Project folders** (a folder with a `.git` inside, or `node_modules`): their files are needed by the project. Scan them anyway with `--include-projects`.
- **`.git` folders**: always skipped, even with `--include-projects`.

## Installation

Download `dupfinder.exe` (Windows) from the [releases page](https://github.com/WeshKenny/dupfinder/releases), or build it yourself with [Go](https://go.dev/dl/):

```
git clone https://github.com/WeshKenny/dupfinder.git
cd dupfinder
go install .
```

`go install` puts `dupfinder` into your Go bin folder (`go env GOPATH` + `\bin`). Add that folder to your `PATH` to run it from anywhere.

## Usage

```
dupfinder [options] <folder>
```

Options must come **before** the folder.

| Option | Values | Default | What it does |
|---|---|---|---|
| `--keep` | `oldest`, `newest` | `oldest` | which copy in each group is marked with `[keep]` |
| `--include-projects` | – | off | also scan project folders (see [What is skipped](#what-is-skipped)). Can be slow on big folders. |
| `--version` | – | – | show the version |

Exit codes: `0` = ok, `1` = error (e.g. folder not found, folder is a project), `2` = wrong usage (e.g. no folder, unknown `--keep` value).

## Roadmap

- `--dry-run`: show which files **would** be removed.
- **Remove duplicates** with a safety net: ask first, move to a trash folder instead of deleting.
- Options like `--min-size`, only certain file types, exclude folders.
- Hash many files at the same time (worker pool).
- Progress display, report as JSON or HTML.
- Binaries for Linux and macOS on the releases page.

Already done: see [CHANGELOG.md](CHANGELOG.md).

## Development

```
go run . <folder>  # run without installing
go test ./...      # run all tests
go vet ./...       # check for common mistakes
go build -ldflags "-X main.version=v0.3.1"   # build with a version number
```

Every push and pull request to `main` runs vet, tests and build on GitHub Actions.

```
main.go               # reads options, calls scan -> hasher -> cleanup -> report
internal/scan/        # walk the folder, group files by size
internal/hasher/      # SHA-256 of files, group files by hash
internal/cleanup/     # decide which copy to keep (oldest / newest)
internal/report/      # print the result
```
