# churchtools-utilities

[Deutsch](README.de.md)

Shared library of the ChurchTools tools (`churchtools-invite`,
`churchtools-dup`, `DienstOverview`): a Go module for command-line tools and a
TypeScript package for ChurchTools extensions.

## Go: `github.com/janmz/churchtools-utilities`

| Package | Contents |
| --- | --- |
| `ctapi` | REST client: login via token or password (incl. OAuth through an explicitly configured central instance), CSRF token on writes, one re-login on 401, retry on 429, size limits, same-host redirects only. Persons, groups, memberships, permissions, campuses, person statuses, service planning (service groups, services, calendars, events with assignments, slot state open/requested/confirmed). Custom endpoints via `CallAPI`, `GetJSONData(Query)`, `PostAPI`, `PutAPI`, `FetchAPIPages`, `FetchAPIList`, `PostLegacyAJAX`. |
| `ctconfig` | Configuration: sconfig encryption (`LoadSecure`/`SaveSecure` for any struct), URL normalisation and checks (https only, http for localhost), `Connection.Validate`, `CT_*` environment, atomic writes, `SetJSONKey`. |
| `ctcli` | German Cobra setup: help/usage templates, translated errors, path flag checks, Ctrl+C handling, input (`ReadLine`, `ReadPassword`, `Confirm`), selection by ID or name (`ResolveNamedItem`). |
| `csvutil` | CSV/formula injection protection (`EscapeFormula`/`UnescapeFormula`). |
| `fileacl` | Owner-only files (Windows ACL or 0600), atomic writes. |
| `iolimit` | Size limits for API responses, config and CSV. |
| `termio` | Line input with limit, password input without echo (UTF-8). |
| `textnorm` | `FoldAlnum` (compare without umlauts/accents/case), `Printable` (strip control characters). |

Until the module is published, use it side by side:

```
require github.com/janmz/churchtools-utilities v0.0.0
replace github.com/janmz/churchtools-utilities => ../utilities
```

Tool-specific endpoints stay in the tools and use the exported request layer of
`ctapi`, so authentication, CSRF and limits always apply.

## TypeScript: `ts/` (`@janmz/churchtools-utilities`)

For extensions based on `@churchtools/churchtools-client`: `initChurchTools`
(base URL from `window.settings`, login only in development), loaders for
campuses, service groups, services, calendars and events, `slotState` (same
rules as `ctapi`), `buildCategories`, `campusResolver`, date helpers
(`monthGrid`, local days), `escapeHtml`, `foldKey`, `readPref`/`writePref`.

```json
"dependencies": { "@janmz/churchtools-utilities": "file:../../utilities/ts" }
```

## Checks

```bash
cd ts && npm ci && cd ..
scripts/ci.sh            # Windows: scripts/ci.ps1
```

## License

MIT with attribution, donationware – see [LICENSE](LICENSE).
Donate to CFI Kinderhilfe: <https://cfi-kinderhilfe.de/?q=VAYACTUTIL>
