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
)

func Walk(dir string) error {
	fmt.Println("scan hat bekommen:", dir)
	return nil
}
