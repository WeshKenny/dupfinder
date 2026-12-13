// Package report prints the found duplicates in a readable way.
package report

import "fmt"

// SumOutput shows every group of duplicates and a short summary at the end.
// groups: hash -> list of paths (what hasher.HashGroups returns)
func SumOutput(groups map[string][]string) {
	// nothing found: say it and stop here
	if len(groups) == 0 {
		fmt.Println("Keine Duplikate gefunden.")
		return
	}

	// count all files that could be deleted (every copy except one per group)
	extra := 0

	for _, paths := range groups {
		// header of the group, e.g. "3 Kopien:"
		fmt.Printf("\n%d Kopien:\n", len(paths))

		// every file on its own line, indented
		for _, path := range paths {
			fmt.Println("  " + path)
		}

		// keep one file, the rest is extra
		extra += len(paths) - 1
	}

	// summary at the end
	fmt.Printf("\nGefunden: %d Gruppen, %d Dateien zu viel\n", len(groups), extra)
}
