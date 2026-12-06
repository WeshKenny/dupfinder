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
	"io/fs"
	"path/filepath"
)

// Walk gibt zwei Dinge zurück: die Map mit den Gruppen und einen Fehler.
// Gross geschrieben, damit main.go die Funktion aufrufen kann.
func Walk(dir string) (map[int64][]string, error) {
	// Map erstellen, die die Grösse speichert und alle Files die gleich gross sind.
	// Steht IN Walk, damit jeder Aufruf eine frische, leere Map bekommt.
	// make() braucht es, sonst kann man nichts hineinschreiben.
	var filesize = make(map[int64][]string)

	// Phase 1: alles sammeln.
	// WalkDir geht durch dir und alle Unterordner.
	// Für JEDEN Eintrag ruft es die Funktion unten auf.
	// Das Ergebnis kommt in err, damit danach noch Phase 2 Platz hat.
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		// Eintrag konnte nicht gelesen werden: Fehler an Walk weitergeben.
		if err != nil {
			return err
		}

		// Ist das Element (d) ein Ordner dann überspringen:
		// (return nil = weiter zum nächsten Eintrag, WalkDir geht trotzdem hinein)
		if d.IsDir() {
			return nil
		}

		// Abfangen von den Werten die d.Info zurück gibt.
		// Info() braucht nichts (leere Klammer), gibt aber zwei Werte zurück.
		info, err := d.Info()
		if err != nil {
			return err
		}

		// Pfad an die Liste für diese Grösse anhängen.
		// Gibt es die Grösse noch nicht, ist die Liste einfach leer.
		// Size() mit Klammern = ausführen, sonst wäre es nur die Funktion.
		filesize[info.Size()] = append(filesize[info.Size()], path)

		return nil // "alles gut, weiter zum nächsten Eintrag"
	})
	// Fehler aus WalkDir: keine Map (nil), nur den Fehler an main.go geben.
	if err != nil {
		return nil, err
	}

	// Phase 2: filtern. Erst jetzt ist klar, welche Grössen mehrfach vorkommen.
	// Nur Gruppen mit mehr als einer Datei kommen in dupes.
	var dupes = make(map[int64][]string)
	for size, paths := range filesize { // size = Schlüssel, paths = Liste
		if len(paths) > 1 { // len = Anzahl Elemente in der Liste
			dupes[size] = paths // ganze Liste unter dieser Grösse ablegen
		}
	}
	return dupes, nil // alles gut: Map zurück, kein Fehler
}
