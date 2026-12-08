# xSentry contributor instructions

xSentry is a Go secret scanner for local development and CI. Keep setup simple, keep staged scans fast, and keep the standard scan usable offline.

## Development

- Use the Go version in `go.mod`. Format changed Go files with `gofmt`.
- Use `go test ./...` for the test suite and `go build -o xSentry ./cmd/xSentry` for a local build. Follow the maintainer's instructions about who runs checks and when to commit or push.
- Keep `internal/rules/default_rules.toml` and `rules.example.toml` in sync. Preserve rule IDs across display name changes.
- Use synthetic credentials in fixtures. For detector changes, cover both a value that should match and a similar value that should stay clean. Check the PR range and history scans for false positives in the fixtures and rule definitions.

## CLI and CI contracts

- Keep JSON and SARIF on stdout and progress and diagnostics on stderr. Omit matched credential values from all reports.
- Preserve scan exit codes. Use 0 for a clean scan, 1 for findings, and 2 for an error.
- Keep staged, commit range, and history scans distinct. Use SARIF from a scan of the checked-out revision for GitHub annotations.
- Keep generated binaries and scan reports out of commits. Update the README for CLI and workflow changes, and use `ROADMAP.md` for planned work.
