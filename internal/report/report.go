// Package report prints the found duplicates in a readable way.
package report

import (
	"fmt"

	"github.com/WeshKenny/dupfinder/internal/hasher"
)

// SumOutput shows every group of duplicates and a short summary at the end.
// groups: hash -> Group (size + paths), what hasher.HashGroups returns
func SumOutput(groups map[string]hasher.Group) {
	// nothing found: say it and stop here
	if len(groups) == 0 {
		fmt.Println("No duplicates found.")
		return
	}

	// count all files and bytes that could be deleted (every copy except one per group)
	extra := 0
	var wasted int64

	for _, group := range groups {
		// header of the group, e.g. "3 copies (2.1 GB each):"
		fmt.Printf("\n%d copies (%s each):\n", len(group.Paths), formatSize(group.Size))

		// every file on its own line, indented
		for _, path := range group.Paths {
			// same width on both sides, so all paths line up
			if path == group.Keep {
				fmt.Println("  [keep] " + path)
			} else {
				fmt.Println("         " + path)
			}
		}

		// keep one file, the rest is extra
		copies := len(group.Paths) - 1
		extra += copies
		wasted += group.Size * int64(copies)
	}
	groupWord := "groups"
	if len(groups) == 1 {
		groupWord = "group"
	}

	extraWord := "files"
	if extra == 1 {
		extraWord = "file"
	}

	// summary at the end
	fmt.Printf("\nFound: %d %s, %d %s can be removed\n", len(groups), groupWord, extra, extraWord)
	fmt.Printf("Wasted: %s\n", formatSize(wasted))
}

// formatSize turns bytes into a readable text, e.g. 2254857830 -> "2.1 GB"
func formatSize(bytes int64) string {
	const unit = 1024

	// small files: just show bytes
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	// divide by 1024 until the number is small enough (KB -> MB -> GB -> TB)
	size := float64(bytes)
	units := []string{"KB", "MB", "GB", "TB"}
	i := -1
	for size >= unit && i < len(units)-1 {
		size /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", size, units[i])
}
