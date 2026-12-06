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

var filesize = make(map[int64][]string)

func Walk(dir string) error {
	// WalkDir geht durch dir und alle Unterordner.
	// Für JEDEN Eintrag ruft es die Funktion unten auf.
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Ist das Element (d) ein Ordner dann überspringen:
		if d.IsDir() {
			return nil
		}

		// Abfangen von den Werten die d.Info zurück gibt.
		info, err := d.Info()
		if err != nil {
			return err
		}

		filesize[info.Size()] = append(filesize[info.Size()], path)

		return nil // "alles gut, weiter zum nächsten Eintrag"
	})
	if err != nil {
		return err
	}
	for size, paths := range filesize {
		if len(paths) > 1 {
			fmt.Println(size, paths)
		}
	}
	return nil
}
