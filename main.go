package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/WeshKenny/dupfinder/internal/cleanup"
	"github.com/WeshKenny/dupfinder/internal/hasher"
	"github.com/WeshKenny/dupfinder/internal/report"
	"github.com/WeshKenny/dupfinder/internal/scan"
)

var version = "dev"

func main() {
	// read options from the command line, e.g. "dupfinder --version"
	showVersion := flag.Bool("version", false, "show version")
	// e.g. "dupfinder --keep newest <folder>", without --keep it is "oldest"
	keepFile := flag.String("keep", "oldest", "Define which of the duplicate files should be kept. Options are 'newest' or 'oldest'")
	// set --include-projects to check for duplicated files in projects aswell
	includeProjects := flag.Bool("include-projects", false, "include project folders to scan for duplicated files")
	moveDupes := flag.Bool("move", false, "Move not kept files to <folder>/dupfinder-trash")

	flag.Parse()

	if *showVersion {
		fmt.Println("dupfinder", version)
		return
	}

	// flag.Args() are the values without "--", here the folder: "dupfinder E:\Downloads"
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: dupfinder <folder>")
		os.Exit(2)
	}
	dir := flag.Arg(0)

	// Check if flag --keep is set correctly before scanning
	if *keepFile != "oldest" && *keepFile != "newest" {
		fmt.Fprintln(os.Stderr, "unknown value for --keep:", *keepFile, "(use oldest or newest)")
		os.Exit(2)
	}
	// a project folder (git, node_modules) is never scanned: its files are needed
	if !*includeProjects && scan.IsProject(dir) {
		fmt.Fprintln(os.Stderr, dir, "is a project folder (git or node_modules), nothing to scan.")
		os.Exit(1)
	}

	fmt.Println("Scanning:", dir)

	// 1. scan – find all files in the folder and group them by size
	groups, err := scan.Walk(dir, *includeProjects)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	// 2. hasher – hash the files with the same size, keep only real duplicates
	hashgroups, err := hasher.HashGroups(groups)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	switch *keepFile {
	case "oldest":
		for hash, group := range hashgroups {
			// a struct in a map can't be changed directly:
			// take it out (group), fill in Keep, put the whole group back
			keep, err := cleanup.OldestFile(group.Paths)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			group.Keep = keep
			hashgroups[hash] = group
		}

	case "newest":
		for hash, group := range hashgroups {
			// a struct in a map can't be changed directly:
			// take it out (group), fill in Keep, put the whole group back
			keep, err := cleanup.NewestFile(group.Paths)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			group.Keep = keep
			hashgroups[hash] = group
		}

	default:
		fmt.Fprintln(os.Stderr, "unknown value for --keep:", *keepFile, "(use oldest or newest)")
		os.Exit(1)
	}

	// 4. report – print the duplicates, [keep] marks the copy to keep
	report.SumOutput(hashgroups)

	if *moveDupes {
		var toMove []string
		for _, group := range hashgroups {
			extra := cleanup.ExtraFiles(group.Paths, group.Keep)
			for _, path := range extra {
				toMove = append(toMove, path)
			}
		}

		fmt.Println("\nWould move:")
		for _, path := range toMove {
			fmt.Println("  " + path)
		}
		fmt.Printf("Would move %d files\n", len(toMove))
	}
}
