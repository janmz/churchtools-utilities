# Changelog

Änderungen an der gemeinsamen Bibliothek (Go-Modul und `ts/`). Version in
`version.json`.

## [1.1.1.12] - 2026-12-08 20:46:54

- Fix: Vulnuarable includes and installation process

### Sicherheit

- `ts/`: Entwicklungswerkzeuge `cross-spawn` 7.1.2 (kritische Lücken unter
  Windows) und `minimatch` 11.0.10 (Override angehoben). Lockfile mit
  npm 10.9.11 erzeugt (npm 10 aus Node 22 in der CI).
- `scripts/npm-audit.sh` in `scripts/ci.sh`: hohe und kritische Lücken in
  Laufzeitabhängigkeiten lassen die Prüfung scheitern, Lücken in
  Entwicklungswerkzeugen werden nur gemeldet; ohne Netz nur eine Warnung,
  `SKIP_AUDIT=1` überspringt.
- CI läuft zusätzlich wöchentlich; Dependabot für npm (`ts/`), Go und GitHub
  Actions mit 14 Tagen Wartezeit (Sicherheitsupdates ohne Wartezeit).

## [1.1.0.11] - 2026-11-30 16:03:34

### Neu

- `ts/`: `loadGroupCandidates` – Kandidaten aus Gruppenmitgliedschaften
  statt aus einem Termin: aktive Mitglieder der Gruppen mit ihren
  Abwesenheiten an einem Tag (`GET /persons/{id}/absences` mit Datumsfilter,
  ohne ihn fehlen manche Abwesenheiten), im Format des Kandidaten-Endpunkts.
  Nicht lesbare Gruppen werden übersprungen, nicht lesbare Abwesenheiten
  gelten als „anwesend“; höchstens sechs Abfragen gleichzeitig, Cache je
  Person und Tag.
- `Service`: Felder `groupIds` und `onlyAssignFromGroups`.

## [1.1.0.10] - 2026-11-30 15:37:33

### Neu

- `ts/`: `candidateEntries` nimmt optional den Ziel-Dienst und -Termin
  (`CandidateTarget`): Personen, die diesen Dienst im Termin schon haben,
  fallen weg (auch wenn ChurchTools sie als „anderer Dienst am selben Tag“
  meldet); Personen mit einer früheren, nicht zugesagten (ungültig
  gewordenen) Anfrage für diesen Dienst werden als `declined` markiert. Ohne
  Ziel bleibt das Verhalten wie bisher; `CandidateEntry.declined` ist neu.

## [1.0.1.9] - 2026-11-30 13:27:13

### Behoben

- `ts/package-lock.json`: fehlende Einträge `@emnapi/core` und
  `@emnapi/runtime` 2.0.0-beta.2 (optionale Abhängigkeiten von Vite/Rolldown
  für wasm32) ergänzt. npm 11 ließ das Lockfile durchgehen, `npm ci` mit dem
  npm 10 von Node 22 brach in der CI mit „Missing … from lock file“ ab.

## [1.0.0.8] - 2026-11-29 17:41:53

### Geändert

- Erste stabile Version: Go-Modul als Tag `v1.0.0`, TS-Paket `ts/` als
  Version 1.0.0. Keine Änderung an Schnittstellen oder Verhalten gegenüber
  0.4.1.7.

## [0.4.1.7] - 2026-11-29 14:11:51

### Sicherheit

- `golang.org/x/sys` von v0.29.0 auf v0.44.0 (GO-2026-5024; vom Code nicht
  aufgerufen). v0.44.0 ist die älteste korrigierte Version und verlangt kein
  neueres Go als 1.25.
- `ts/`: `minimatch` für typescript-eslint per `overrides` auf 11.0.8
  festgelegt (GHSA-g3hv-75wg-m249, ReDoS; nur Lint-Werkzeug). Die korrigierte
  typescript-eslint-Version ist jünger als 14 Tage, minimatch 11.0.8 nicht.
- Tests: realistische Instanznamen in `ctapi/instance_test.go` durch neutrale
  Platzhalter ersetzt.

## [0.4.0.6] - 2026-11-29 13:51:28

### Neu

- `ts/`: Dienste einteilen – `loadServiceCandidates` (mögliche Personen eines
  Dienstes in einem Termin, `GET /events/{id}/services/{id}/candidates`),
  `assignServiceRequest` (Person als „angefragt“ eintragen,
  `PUT /events/{id}/servicerequests/{id}`), `candidateEntries` (Abwesende
  entfernen, Personen mit anderem Dienst am selben Tag markieren, sortieren).
- `ts/`: `CtWriter`/`CtClient`; `initChurchTools` schaltet das CSRF-Token für
  Schreibzugriffe ein (nötig für die Browser-Sitzung in ChurchTools).

## [0.3.0.5] - 2026-11-29 12:59:18

### Geändert

- `ts/`: `initChurchTools` meldet sich nicht mehr selbst an und ist synchron.
  Neu ist `devProxy`: Im Entwicklungsmodus geht der Client an die eigene
  Adresse des Entwicklungsservers, dessen Proxy `/api` weiterleitet und sich
  anmeldet. `devUsername`/`devPassword` entfallen, weil Vite `VITE_*`-Werte in
  das gebaute Bundle schreibt und Zugangsdaten so in die Erweiterung gelangen
  könnten. Der zurückgegebene `baseUrl` bleibt die Instanz (für Links).

## [0.2.0.4] - 2026-11-28 15:43:27

### Neu

- `ts/`: `buildServiceCategories` fasst Dienste mit gleichem ersten Wort über
  Dienstgruppen und Standorte zusammen („Predigt A“, „Predigt Standort B“ →
  „Predigt“), `servicePrefix` liefert dieses erste Wort, `categoryServiceIds`
  die Dienste einer Kategorie beider Arten.

### Geändert

- `ts/`: `ServiceCategory` hat jetzt `kind` (`group` | `service`) und
  `serviceIds`; Schlüssel tragen die Art als Präfix (`group:technik`,
  `service:predigt`, siehe `CATEGORY_KEY_PREFIX`).

## [0.1.0.3] - 2026-11-28 12:18:53

### Geändert

- Testdaten und Kommentare verwenden nur noch neutrale Platzhalter
  („Max Muster“, „Standort A“, „Musterstadt“) statt realistischer Personen-
  und Ortsnamen.

## [0.1.0.2] - 2026-11-28 12:02:54

### Neu

- `ctapi.IntFromAny` für tool-eigene Endpunkte, die lose typisierte
  API-Felder selbst auswerten (z. B. Beziehungen in churchtools-dup).
- Tests aus churchtools-dup übernommen, die gemeinsamen Code betreffen
  (Login, Gruppensuche mit Ausweichnamen, Gruppen-ID statt Mitgliedschafts-ID,
  Reihenfolge beim Gruppenbeitritt, `EnrichPersons`, Exportdatum,
  flexible Zahlenfelder, Datenschutz-Einwilligung als Array).

## [0.1.0.1] - 2026-11-28 11:48:00

### Neu

- Go-Modul `github.com/janmz/churchtools-utilities` aus dem doppelt gepflegten
  Code von `churchtools-invite` und `churchtools-dup` aufgebaut (Stand invite
  inkl. Sicherheitsfixes, ergänzt um die Adress-/Erstellungsdatum-Felder und
  `EnrichPersons` aus dup):
  `ctapi`, `ctconfig`, `ctcli`, `csvutil`, `fileacl`, `iolimit`, `termio`, `textnorm`.
- `ctapi`: exportierte Anfrage-Schicht für tool-spezifische Endpunkte
  (`CallAPI`, `GetJSONData(Query)`, `PostAPI`, `PutAPI`, `FetchAPIPages`,
  `FetchAPIList`, `PostLegacyAJAX`, `NewAPIError`, …) und Dienstplanung
  (`ListServiceGroups`, `ListServices`, `ListCalendars`,
  `ListEventsWithServices`, `EventService.State`).
- `ctconfig`: generische sconfig-Speicherung für beliebige Config-Structs,
  `Connection.Validate`, `ApplyConnectionEnv`, `SetJSONKey`.
- `ctcli`: deutsche Cobra-Oberfläche, Strg+C, Eingaben, `ResolveNamedItem`
  (Meldung „nicht gefunden“ jetzt geschlechtsneutral).
- TypeScript-Paket `ts/` (`@janmz/churchtools-utilities`) für
  ChurchTools-Erweiterungen.
- Go-Werkzeuge ignorieren `ts/` (`ignore`-Direktive), damit Go-Dateien aus
  `node_modules` nicht mitgeprüft werden.
