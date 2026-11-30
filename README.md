# dupfinder

Ein Kommandozeilen-Programm in Go, das doppelte Dateien in einem Ordner findet.

> 🚧 In Arbeit – noch nicht benutzbar.

## Wie es funktioniert

1. Alle Dateien im Ordner nach **Grösse** gruppieren (schnell).
2. Nur gleich grosse Dateien **hashen** (SHA-256 = Fingerabdruck des Inhalts).
3. Dateien mit gleichem Hash sind Duplikate.

## Benutzung

```
go run . <ordner>
go run . --version
```

## Projektstruktur

```
dupfinder/
├── main.go                  # Startpunkt: liest Optionen, ruft die Teile nacheinander auf
├── internal/
│   ├── scan/
│   │   ├── scan.go          # Ordner durchlaufen, Dateien nach Grösse gruppieren
│   │   └── scan_test.go
│   ├── hasher/
│   │   ├── hasher.go        # Fingerabdruck (SHA-256) berechnen, später gleichzeitig
│   │   └── hasher_test.go
│   └── report/
│       └── report.go        # Ergebnis schön ausgeben
├── go.mod                   # "Ausweis" des Projekts: Name + Go-Version
├── .gitignore               # was nicht ins Repo soll (z.B. die fertige .exe)
├── README.md                # Was ist das, wie benutze ich es
├── CHANGELOG.md             # Was ist in welcher Version neu
└── CLAUDE.md                # Projektkontext für Claude
```
