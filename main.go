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
	keepFile := flag.String("keep", "oldest", "which copy to keep: oldest")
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

	fmt.Println("Scanning:", dir)

	// 1. scan – find all files in the folder and group them by size
	groups, err := scan.Walk(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	// 2. send all the files with same size to the hasher and check the hash of the files
	hashgroups, err := hasher.HashGroups(groups)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	if *keepFile == "oldest" {
		// mark the oldest file in each group as the one to keep
		for hash, group := range hashgroups {
			keep, err := cleanup.OldestFile(group.Paths)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			group.Keep = keep
			hashgroups[hash] = group
		}
	}

	// 3. report – print the duplicates
	report.SumOutput(hashgroups)
}
