# Mitwirken

1. Go 1.25 oder neuer (1.26+ für staticcheck), Node.js 22.12 oder neuer.
2. `npm ci` in `ts/`; Hook aktivieren: `git config core.hooksPath .githooks`.
3. Vor jedem Commit: `scripts/ci.sh` (Windows: `scripts/ci.ps1`).

Regeln:

- Die Bibliothek wird von mehreren Tools genutzt. APIs stabil halten; ändert
  sich ein exportierter Name, `churchtools-invite`, `churchtools-dup` und
  `DienstOverview` im selben Schritt anpassen und deren CI-Skripte ausführen.
- Hierher gehört nur tool-unabhängiger Code. Tool-spezifische Endpunkte nutzen
  die exportierte Anfrage-Schicht von `ctapi` (`CallAPI`, `GetJSONData`, …).
- Regeln für Plätze und Kategorien gibt es in Go (`ctapi`) und TypeScript
  (`ts/`); beide mit Tests ändern.
- Bei jeder Änderung `version.json` erhöhen und `Changelog.md` ergänzen.
- Neue Abhängigkeiten nur in Versionen, die mindestens 14 Tage alt sind.
- Texte für Anwender Deutsch, Code-Kommentare Englisch.
