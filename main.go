// dupfinder findet doppelte Dateien in einem Ordner.
//
// main.go ist der "Chef": Hier wird nur zusammengebaut, nicht gerechnet.
// Die eigentliche Arbeit passiert in den Paketen unter internal/:
//
//	scan    → Welche Dateien sind gleich gross?
//	hasher  → Welche davon sind wirklich gleich (gleicher Fingerabdruck)?
//	report  → Ergebnis schön ausgeben
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/WeshKenny/dupfinder/internal/hasher"
	"github.com/WeshKenny/dupfinder/internal/report"
	"github.com/WeshKenny/dupfinder/internal/scan"
)

// version wird beim Bauen eingesetzt, z.B.:
//
//	go build -ldflags "-X main.version=v0.1.0"
//
// Ohne diese Option steht hier "dev".
var version = "dev"

func main() {
	// flag liest Optionen von der Kommandozeile, z.B. "dupfinder --version".
	showVersion := flag.Bool("version", false, "Version anzeigen")
	flag.Parse()

	if *showVersion {
		fmt.Println("dupfinder", version)
		return
	}

	// flag.Args() sind die Werte ohne "--", also der Ordner: "dupfinder E:\Downloads"
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Benutzung: dupfinder <ordner>")
		os.Exit(2)
	}
	dir := flag.Arg(0)

	fmt.Println("Durchsuche:", dir)

	// 1. scan – Dateien im Ordner finden und nach Grösse gruppieren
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
