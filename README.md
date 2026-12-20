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

`[keep]` marks the copy you should keep. By default this is the **oldest** file (by last modified date). With `--keep newest` it is the newest file.

If nothing is found, it prints `No duplicates found.`

dupfinder only **shows** duplicates. It does not delete or move anything.

## How it works

1. Walk through the folder and all subfolders and group files by **size** (fast, no file is read).
2. Only files with the same size are **hashed** (SHA-256 = fingerprint of the content).
3. Files with the same hash have the same content: they are duplicates.

### What is skipped

- **Empty files** (0 bytes): they all look the same, but are no real duplicates.
- **Project folders**: a folder with a `.git` inside, or a folder called `node_modules`. Files in there are needed by the project, even if they are duplicates. The whole folder is skipped, with everything inside.
- **`.git` folders**: always skipped, even with `--include-projects`. They hold git's own data, not your files.

If the folder you start with is a project folder itself, dupfinder stops with a message. Use `--include-projects` to scan project folders anyway.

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
dupfinder <folder>                  # mark the oldest copy with [keep]
dupfinder --keep newest <folder>    # mark the newest copy with [keep]
dupfinder --include-projects <folder>   # also scan project folders (git, node_modules)
dupfinder --version
```

Options:

| Option | Values | Default | What it does |
|---|---|---|---|
| `--keep` | `oldest`, `newest` | `oldest` | which copy in each group is marked with `[keep]` |
| `--include-projects` | – | off | also scan project folders (see "What is skipped") |
| `--version` | – | – | show the version and exit |

Tip: `--include-projects` on a big folder (e.g. all your repos) can take a long time, because many small files are hashed.

Options must come **before** the folder.

Without installing:

```
go run . <folder>
```

Exit codes: `0` = ok, `1` = error (e.g. folder not found, folder is a project), `2` = wrong usage (e.g. no folder given, unknown `--keep` value).

## Roadmap

Planned next steps (small steps, one feature per release):

- ~~Show which copy to keep (oldest or newest).~~ Done in v0.2.0 (`--keep`).
- ~~Skip empty files and project folders.~~ Done in v0.3.0 (`--include-projects` to scan them anyway).
- ~~Always skip the `.git` folder itself, even with `--include-projects`.~~ Done in v0.3.1.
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
go build -ldflags "-X main.version=v0.3.1"
```

## Project structure

```
dupfinder/
├── main.go                  # entry point: reads options, calls scan -> hasher -> cleanup -> report
├── internal/
│   ├── scan/
│   │   ├── scan.go          # walk the folder, group files by size
│   │   └── scan_test.go
│   ├── hasher/
│   │   ├── hasher.go        # SHA-256 of files, group files by hash
│   │   └── hasher_test.go
│   ├── cleanup/
│   │   ├── cleanup.go       # decide which copy to keep (oldest / newest)
│   │   └── cleanup_test.go
│   └── report/
│       └── report.go        # print the result in a readable way
├── .github/workflows/
│   └── ci.yml               # GitHub Actions: vet, test, build
├── go.mod                   # module name + Go version
├── .gitignore               # what should not go into the repo (e.g. the .exe)
├── README.md                # what is this, how to use it
└── CHANGELOG.md             # what is new in which version
```
