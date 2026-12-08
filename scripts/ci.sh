#!/usr/bin/env bash
# Local and CI checks for churchtools-utilities:
#   Go:  tidy, gofmt, vet, staticcheck, tests
#   TS:  typecheck, ESLint, Vitest, npm audit (ts/)
#   Repo: EN/DE doc pairs, version.json and Changelog consistent
# SKIP_STATICCHECK=1 skips staticcheck (needs Go >= 1.26), SKIP_TS=1 the
# TypeScript part, SKIP_AUDIT=1 only npm audit.
set -euo pipefail

cd "$(dirname "$0")/.."
STATICCHECK_VERSION="v0.8.2"

for doc in README CONTRIBUTING SECURITY TESTING; do
  if [ ! -f "$doc.md" ] || [ ! -f "$doc.de.md" ]; then
    echo "$doc.md und $doc.de.md müssen beide vorhanden sein." >&2
    exit 1
  fi
done

version="$(sed -n 's/.*"version": *"\([0-9.]*\)".*/\1/p' version.json)"
if [ -z "$version" ] || ! grep -q "## \[${version}\]" Changelog.md; then
  echo "Changelog.md hat keinen Eintrag für Version ${version:-?} aus version.json." >&2
  exit 1
fi

if ! go mod tidy -diff; then
  echo "go.mod/go.sum nicht aufgeräumt – \"go mod tidy\" ausführen."
  exit 1
fi

# Only the module's package directories (not ts/node_modules).
unformatted="$(gofmt -l $(go list -f '{{.Dir}}' ./...))"
if [ -n "$unformatted" ]; then
  echo "gofmt: folgende Dateien sind nicht formatiert (gofmt -w ausführen):"
  echo "$unformatted"
  exit 1
fi

go vet ./...
if [ "${SKIP_STATICCHECK:-}" != "1" ]; then
  go run "honnef.co/go/tools/cmd/staticcheck@${STATICCHECK_VERSION}" ./...
fi
go test ./...

if [ "${SKIP_TS:-}" != "1" ]; then
  (cd ts && npm run check)
  bash scripts/npm-audit.sh ts
fi

echo "CI checks passed."
