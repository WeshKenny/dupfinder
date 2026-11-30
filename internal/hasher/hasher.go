// Package hasher berechnet den Fingerabdruck (SHA-256) von Dateien.
//
// Gleicher Inhalt → gleicher Hash. Name, Ordner und Datum spielen keine Rolle.
// Später: mehrere Dateien gleichzeitig hashen (Worker-Pool mit Goroutines).
//
// Das Paket heisst "hasher" und nicht "hash", weil Go schon ein eingebautes
// Paket "hash" hat.
//
// TODO (du): Hier schreibst du die Kernlogik selber.
// Nützliche Stichworte aus der Standardbibliothek:
//   - crypto/sha256: New()
//   - io: Copy
//   - os: Open
package hasher
