# dupfinder

A small command-line tool written in Go that finds duplicate files in a folder (for example in your Downloads).

Only uses the Go standard library. Works on Windows, Linux and macOS. No admin rights needed.

## Example

```
> dupfinder E:\Downloads
Scanning: E:\Downloads

3 copies (2.1 GB each):
  E:\Downloads\debian-12.iso
  E:\Downloads\debian-12 (1).iso
  E:\Downloads\old\debian-12.iso

2 copies (1.2 MB each):
  E:\Downloads\invoice.pdf
  E:\Downloads\invoice (1).pdf

Found: 2 groups, 3 extra files
Wasted: 4.2 GB
```

If nothing is found, it prints `No duplicates found.`

dupfinder only **shows** duplicates. It does not delete or move anything.

## How it works

1. Walk through the folder and all subfolders and group files by **size** (fast, no file is read).
2. Only files with the same size are **hashed** (SHA-256 = fingerprint of the content).
3. Files with the same hash have the same content: they are duplicates.

## Installation

You need [Go](https://go.dev/dl/) (version from `go.mod`).

```
git clone https://github.com/WeshKenny/dupfinder.git
cd dupfinder
go install .
```

This puts `dupfinder` into your Go bin folder (`go env GOPATH` + `\bin`). If that folder is in your `PATH`, you can run `dupfinder` from anywhere.

## Usage

```
dupfinder <folder>
dupfinder --version
```

Without installing:

```
go run . <folder>
```

Exit codes: `0` = ok, `1` = error (e.g. folder not found), `2` = wrong usage.

## Roadmap

Planned next steps (small steps, one feature per release):

- Show which copy is the **oldest** (suggestion: keep this one).
- `--dry-run`: show which files **would** be removed, without changing anything.
- **Remove duplicates** with a safety net: ask for confirmation and move files to a trash folder instead of deleting them for good.
- Options like `--min-size`, only certain file types, exclude folders.
- Hash many files at the same time (worker pool) to make it faster.
- Progress display in the terminal.
- Report as JSON or HTML.
- Ready-to-use binaries for Windows, Linux and macOS on the releases page.

See [CHANGELOG.md](CHANGELOG.md) for what is already done.

## Development

```
go test ./...      # run all tests
go vet ./...       # check for common mistakes
go fmt ./...       # format the code
```

Every push and pull request to `main` runs vet, tests and build on GitHub Actions.

Build with a version number:

```
go build -ldflags "-X main.version=v0.1.0"
```

## Project structure

```
dupfinder/
├── main.go                  # entry point: reads options, calls scan -> hasher -> report
├── internal/
│   ├── scan/
│   │   ├── scan.go          # walk the folder, group files by size
│   │   └── scan_test.go
│   ├── hasher/
│   │   ├── hasher.go        # SHA-256 of files, group files by hash
│   │   └── hasher_test.go
│   └── report/
│       └── report.go        # print the result in a readable way
├── .github/workflows/
│   └── ci.yml               # GitHub Actions: vet, test, build
├── go.mod                   # module name + Go version
├── .gitignore               # what should not go into the repo (e.g. the .exe)
├── README.md                # what is this, how to use it
└── CHANGELOG.md             # what is new in which version
```
