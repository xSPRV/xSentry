# xSentry roadmap

xSentry aims to make secret scanning easy to set up, fast enough to run before every commit, and lightweight enough to run from a single binary. The standard staged and CI workflows should work without an account or network access and should keep credential values out of reports.

## Current status

- **Available** — Embedded and custom rules, a rule test corpus, staged scans, a pre-commit hook that preserves existing hooks, commit range and history scans, scoped history exceptions, and redacted terminal and HTTP reports.
- **In progress** — Require context for the two broad entropy rules. This cuts noise from random-looking values and can miss unlabeled secrets that rely on these rules alone. Finish with local regression tests and both range and history CI scans.

## Release priorities

| Order | Work | Acceptance criteria |
| --- | --- | --- |
| 1 | Finish context-aware entropy and establish a detection baseline | Cover labeled and unlabeled high-entropy values, low-entropy values, provider formats, and benign fixtures such as checksums and identifiers. Run the same labeled samples and scan scope against pinned versions of xSentry, Gitleaks, and TruffleHog. Report precision, recall by secret family, and false positives per 1,000 changed lines. Record tool configuration and verification settings. |
| 2 | Ship JSON, then SARIF | Add stable rule IDs and a versioned JSON schema. Keep stdout machine readable and diagnostics on stderr. Preserve exit codes 0, 1, and 2, emit valid empty reports, and omit credential values. Add a GitHub Actions example that uploads SARIF even when findings fail the scan step. |
| 3 | Simplify installation and CI setup | Provide a five-minute quickstart from a released binary, clear help for each scan mode, and copyable GitHub and GitLab examples. Cover fresh repositories, existing hooks, and shallow checkouts. Preserve existing CLI flags if adding subcommands. |
| 4 | Add working-tree scans | Offer an explicit mode for tracked and untracked files. Document Git ignore behavior and how users can deliberately include an ignored file such as a local config. Bound file sizes, skip binaries and symlinks by default, and report skipped or unreadable files. Reuse the same rule engine across scan modes. |
| 5 | Reduce repeat triage | Group repeat exposures in history while retaining file, line, and commit occurrences. Define how to group findings without exporting raw credentials or guessable hashes. Add a baseline review flow for existing repositories and short, provider-specific rotation guidance. |
| 6 | Expand detection where the data shows gaps | Prioritize missed provider formats and recurring false positives from the evaluation corpus. Improve assignment and value handling for common config formats, then measure each change against the same corpus. Require evidence before adding a prefilter that can suppress findings. |

## Performance and release checks

- Measure staged, range, history, and eventually working-tree scans separately. Use fixed small and large fixture repositories and record tool version, machine, and scan scope.
- Track median and p95 elapsed time, peak memory, and release binary size. Record the first baseline before setting numerical budgets. Use the same fixtures to check regressions before release.
- Keep synthetic cases for expected detections, common false positives, and previously missed findings. Use a labeled holdout set when comparing detector changes so tuning on the test corpus does not hide regressions.

## Later features

- **Editor integration** — Start with on-demand scans and redacted diagnostics. Add scan-on-save once the CLI latency budget is measured.
- **Team policy and monitoring** — Add versioned shared rules and exceptions, scheduled scans, and ownership routing after report formats and grouping are stable.
- **More scan sources** — Evaluate archives and container images once the everyday Git and filesystem workflows are complete.
- **Optional credential verification** — Consider provider-supported checks for credentials users own or manage. Require explicit opt-in and keep the standard scan offline.
- **Optional AI triage** — Evaluate whether it helps explain or group ambiguous findings using redacted metadata. Keep it outside the blocking detection path and measure whether it reduces review time.
