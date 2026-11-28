# Tests

```bash
scripts/ci.sh                         # Go + TypeScript + Doku-/Versionsprüfung
go test ./...                         # nur Go
go test ./ctapi_test -run TestListEventsWithServices -v
cd ts && npm test                     # Vitest
```

- Go-Tests bauen ChurchTools mit `httptest` nach; `newLoggedInClient(t, mux)` in
  `ctapi_test/helpers_test.go` ergänzt whoami/csrftoken. Interne Tests
  (`ctapi/*_test.go`) decken Anmeldung, OAuth, Weiterleitungen und
  Paginierungsgrenzen ab.
- `ctconfig_test` setzt `ctconfig.SetTestEnvironment(os.TempDir())` in
  `TestMain` (Pfadregeln von sconfig, feste Maschinenkennung).
- `ts/test` prüft Platzstatus, Kategorien, Standortzuordnung, Monatsraster,
  Maskierung und das Laden von Terminen (mit einem Fake-`CtReader`).

Nach Änderungen an exportierten APIs auch die CI-Skripte von
`churchtools-invite`, `churchtools-dup` und `DienstOverview` ausführen.
