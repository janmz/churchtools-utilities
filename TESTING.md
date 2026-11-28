# Testing

```bash
scripts/ci.sh                         # Go + TypeScript + doc/version checks
go test ./...                         # Go only
go test ./ctapi_test -run TestListEventsWithServices -v
cd ts && npm test                     # Vitest
```

- Go tests mock ChurchTools with `httptest`; `newLoggedInClient(t, mux)` in
  `ctapi_test/helpers_test.go` adds whoami/csrftoken. Internal tests
  (`ctapi/*_test.go`) cover login, OAuth, redirects, pagination limits.
- `ctconfig_test` sets `ctconfig.SetTestEnvironment(os.TempDir())` in
  `TestMain` (sconfig path rules, fixed machine identity).
- `ts/test` covers slot states, categories, campus resolution, date grid,
  escaping and the event loader (with a fake `CtReader`).

After changing exported APIs also run the CI scripts of `churchtools-invite`,
`churchtools-dup` and `DienstOverview`.
