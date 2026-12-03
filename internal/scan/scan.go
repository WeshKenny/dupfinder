// Package scan durchläuft einen Ordner und gruppiert die Dateien nach Grösse.
//
// Warum zuerst nach Grösse? Dateien mit unterschiedlicher Grösse können nicht
// gleich sein. Die Grösse kennt das Betriebssystem schon, darum ist das sehr
// schnell. Nur gleich grosse Dateien müssen danach gehasht werden.
//
// TODO (du): Hier schreibst du die Kernlogik selber.
// Nützliche Stichworte aus der Standardbibliothek:
//   - path/filepath: WalkDir
//   - io/fs: DirEntry, Info()
package scan

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

func Walk(dir string) error {
	// WalkDir geht durch dir und alle Unterordner.
	// Für JEDEN Eintrag ruft es die Funktion unten auf.
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ist das Element (d) ein Ordner, dann:
		if d.IsDir() {
			fmt.Println("= Ordner =")
			// Ist das Element (d) kein ordner, dann:
		} else {
			fmt.Println("= File =")
		}
		fmt.Println(path) // Den Pfad zum Element ausgeben

		return nil // "alles gut, weiter zum nächsten Eintrag"
	})
}
