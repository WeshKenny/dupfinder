package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/WeshKenny/dupfinder/internal/hasher"
	"github.com/WeshKenny/dupfinder/internal/report"
	"github.com/WeshKenny/dupfinder/internal/scan"
)

var version = "dev"

func main() {
	// read options from the command line, e.g. "dupfinder --version"
	showVersion := flag.Bool("version", false, "Version anzeigen")
	flag.Parse()

	if *showVersion {
		fmt.Println("dupfinder", version)
		return
	}

	// flag.Args() are the values without "--", here the folder: "dupfinder E:\Downloads"
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Benutzung: dupfinder <ordner>")
		os.Exit(2)
	}
	dir := flag.Arg(0)

	fmt.Println("Durchsuche:", dir)

	// 1. scan – find all files in the folder and group them by size
	groups, err := scan.Walk(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		os.Exit(1)
	}

	// 2. send all the files with same size to the hasher and check the hash of the files
	hashgroups, err := hasher.HashGroups(groups)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		os.Exit(1)
	}
	// 3. report – print the duplicates
	report.SumOutput(hashgroups)
}
