# churchtools-utilities

[English](README.md)

Gemeinsame Bibliothek der ChurchTools-Werkzeuge (`churchtools-invite`,
`churchtools-dup`, `DienstOverview`): ein Go-Modul für Kommandozeilen-Tools und
ein TypeScript-Paket für ChurchTools-Erweiterungen.

## Go: `github.com/janmz/churchtools-utilities`

| Paket | Inhalt |
| --- | --- |
| `ctapi` | REST-Client: Anmeldung per Login-Token oder Passwort (inkl. OAuth über eine ausdrücklich konfigurierte Zentralinstanz), CSRF-Token für Schreibzugriffe, eine erneute Anmeldung bei 401, Wiederholung bei 429, Größenlimits, Weiterleitungen nur auf denselben Host. Personen, Gruppen, Mitgliedschaften, Berechtigungen, Standorte, Personenstatus, Dienstplanung (Dienstgruppen, Dienste, Kalender, Termine mit Dienstzuordnungen, Platzstatus offen/angefragt/zugesagt). Eigene Endpunkte über `CallAPI`, `GetJSONData(Query)`, `PostAPI`, `PutAPI`, `FetchAPIPages`, `FetchAPIList`, `PostLegacyAJAX`. |
| `ctconfig` | Konfiguration: sconfig-Verschlüsselung (`LoadSecure`/`SaveSecure` für beliebige Structs), URL-Normalisierung und -Prüfung (nur https, http nur für localhost), `Connection.Validate`, `CT_*`-Umgebungsvariablen, atomares Schreiben, `SetJSONKey`. |
| `ctcli` | Deutsche Cobra-Oberfläche: Hilfe-/Usage-Vorlagen, übersetzte Fehlermeldungen, Pfad-Optionen prüfen, Strg+C-Behandlung, Eingaben (`ReadLine`, `ReadPassword`, `Confirm`), Auswahl per ID oder Name (`ResolveNamedItem`). |
| `csvutil` | Schutz vor CSV-/Formel-Injection (`EscapeFormula`/`UnescapeFormula`). |
| `fileacl` | Dateien nur für den eigenen Benutzer (Windows-ACL bzw. 0600), atomares Schreiben. |
| `iolimit` | Größenlimits für API-Antworten, Konfiguration und CSV. |
| `termio` | Zeileneingabe mit Limit, Passworteingabe ohne Echo (UTF-8). |
| `textnorm` | `FoldAlnum` (Vergleich ohne Umlaute/Akzente/Groß-Klein), `Printable` (Steuerzeichen entfernen). |

Einbindung, solange das Modul nicht veröffentlicht ist (Repositories
nebeneinander):

```
require github.com/janmz/churchtools-utilities v0.0.0
replace github.com/janmz/churchtools-utilities => ../utilities
```

Tool-spezifische Endpunkte bleiben im jeweiligen Tool und nutzen die exportierte
Anfrage-Schicht von `ctapi`, damit Authentifizierung, CSRF und Limits immer
gelten.

## TypeScript: `ts/` (`@janmz/churchtools-utilities`)

Für Erweiterungen auf Basis von `@churchtools/churchtools-client`:
`initChurchTools` (Basis-URL aus `window.settings`, Login nur im
Entwicklungsmodus), Laden von Standorten, Dienstgruppen, Diensten, Kalendern und
Terminen, `slotState` (gleiche Regeln wie `ctapi`), `buildCategories`,
`campusResolver`, Datumshelfer (`monthGrid`, lokale Tage), `escapeHtml`,
`foldKey`, `readPref`/`writePref`.

Einbindung in einer Erweiterung:

```json
"dependencies": { "@janmz/churchtools-utilities": "file:../../utilities/ts" }
```

## Prüfen

```bash
cd ts && npm ci && cd ..
scripts/ci.sh            # Windows: scripts/ci.ps1
```

## Lizenz

MIT mit Namensnennung, Donationware – siehe [LICENSE](LICENSE).
Spende an die CFI Kinderhilfe: <https://cfi-kinderhilfe.de/?q=VAYACTUTIL>
