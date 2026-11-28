# Security Policy

Please report security issues privately to the repository maintainer; do not
open public issues with exploit details.

Security-relevant behaviour of this library (changes need review):

- `ctapi` sends credentials only to the configured instance and an explicitly
  configured central instance (`main_url`), refuses cross-host redirects and
  OAuth redirects to other hosts or without https, limits response sizes and
  strips control characters from server text in errors.
- `ctconfig` encrypts secrets machine-bound (sconfig), writes config files
  atomically and restricts them to the current user; only https URLs are
  accepted (http only for localhost).
- `csvutil` protects exported cells against formula injection.
- `ts/` escapes all text with `escapeHtml` before it is put into HTML.
