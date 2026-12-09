# xSentry

![xSentry scans Git changes for exposed secrets](assets/xsentry-banner.png)

xSentry is a cross-platform secret scanner for detecting credentials and other sensitive values in Git changes. It can
scan staged changes before a commit, changes between two commits in CI, the latest commit, or the full commit history.

## Features

* **Smart Detection:** Uses a hybrid engine combining Regular Expressions and Shannon Entropy to find both known
  patterns (like AWS keys) and unknown, random secrets.
* **Pre-Commit Hook:** Installs easily into `.git/hooks` to block secrets before they leave your machine.
* **Git-Aware:** Scans added lines in staged changes, a commit, a commit range, or commit history.
* **Cross-Platform:** Works seamlessly on Windows, macOS, and Linux.
* **Configurable:** Fully customizable rules and ignore lists.
* **Centralized Reporting:** Can send findings to a central dashboard via JSON/HTTP.

---

## Quickstart

1. Download the archive for your operating system and CPU from [GitHub Releases](https://github.com/xSPRV/xSentry/releases).
   Choose `arm64` for Apple Silicon or `amd64` for an Intel Mac or standard x86-64 PC. Windows archives are ZIP files.
2. Extract `xSentry` (or `xSentry.exe` on Windows) into the root of the Git repository you want to scan. Git must be
   installed for staged and range scans. The binary includes its default rules.
3. From that repository, stage the files you want to review, then run:

```bash
./xSentry --scan-staged
```

The scan checks added lines in the Git index. If there are no staged changes, it has nothing to check.
To run it automatically at commit time, use `./xSentry -install-hook`. Keep the binary in the repository root
for the installed hook and exclude it from version control. On Windows PowerShell, use `./xSentry.exe` in these commands.
If the release you downloaded predates staged scanning, use the build-from-source instructions below.

## Other installation options

### Docker

Use the [official xSentry container image](https://github.com/xSPRV/xSentry/pkgs/container/xsentry) to run xSentry
without installing Go or building it from source.

```bash
docker pull ghcr.io/xsprv/xsentry:latest
docker run --rm -v "$(pwd):/src:ro" ghcr.io/xsprv/xsentry:latest -path=/src --scan-history
```

This scans the mounted repository's full history. For faster CI checks, use `-base` and `-head` to scan only the
changes in a push or pull request.

### Build from source

If you have Go 1.27+ installed:

```bash
git clone https://github.com/xSPRV/xSentry.git
cd xSentry
go build -o xSentry ./cmd/xSentry
```

---

## Usage

### Scan modes

All Git scan modes inspect added lines in diffs. They do not scan uncommitted, unstaged working-tree changes.

#### Scan changes introduced by the latest commit

```bash
./xSentry -path="."
```

#### Scan the entire commit history

```bash
./xSentry -path="." --scan-history
```

#### Scan changes between two commits (useful for CI)

This scans lines added since the merge base of `base` and `head`. Fetch both commits before running it.

```bash
./xSentry -path="." -base="<base-sha>" -head="<head-sha>"
```

`-head` defaults to `HEAD`. Use `--scan-history` for a complete history scan; it cannot be combined with `-base`.

#### Scan staged changes

This is the mode used by the installed pre-commit hook:

```bash
./xSentry --scan-staged
```

#### Scan text from standard input

```bash
echo "my-secret-key" | ./xSentry
# OR
cat config.yaml | ./xSentry
```

### Command Line Flags

| Flag | Description | Default |
| :-- | :-- | :-- |
| `-path` | Path to a Git repository. | `""` (read stdin) |
| `-scan-history` | Scan every commit in repository history. | `false` |
| `-base` | Base commit/ref for a range scan; requires `-path`. | `""` (disabled) |
| `-head` | Head commit/ref for a range scan. | `HEAD` |
| `-scan-staged` | Scan staged changes (used by the pre-commit hook). | `false` |
| `-install-hook` | Install xSentry's pre-commit hook in this repository. | `false` |
| `-rules` | Path to a custom TOML rules file. | Built-in rules |
| `-ignore` | Path to the rule ignore file. | `.xSentry-ignore` |
| `-report-url` | POST findings as JSON to this URL. | `""` |
| `-format` | Scan output format: `text`, `json`, or `sarif`. | `text` |
| `-color` | Color output: `auto`, `always`, or `never`. | `auto` |

`-base` cannot be combined with `--scan-history`. The ignore file path and any path supplied with `-rules` are
relative to the current working directory by default.

xSentry includes its default rule set in the binary, so it can run from any working directory without a local
`rules.example.toml`. Pass `-rules="rules.example.toml"` to load that file explicitly, or provide another TOML file
to customize detection.

### Install the pre-commit hook

Build or place the `xSentry` binary in your repository root, then run:

```bash
./xSentry -install-hook
```

The hook scans staged changes and blocks the commit when it finds a possible secret. If a pre-commit hook already
exists, xSentry leaves it unchanged; add `xSentry --scan-staged` to that hook yourself.

### Exit codes

| Code | Meaning |
| :--: | :-- |
| `0` | Scan completed with no findings. |
| `1` | One or more potential secrets were found. |
| `2` | The scan could not run or report findings. |

---

## Configuration

### Rules

xSentry uses its built-in TOML rule set by default. To customize rules, pass a TOML file with `-rules`; the root-level
`rules.example.toml` is an editable example. You can define simple regex rules or hybrid "Regex + Entropy" rules.
Rules can also exclude file paths from that specific detector with `exclude_paths`. Each entry is a regular expression
matched against the repository-relative path, with path separators normalized to `/`.

For broad entropy-based rules, optional `context_keywords` can require at least one listed term to appear on the same
changed line, case-insensitively. This helps avoid flagging unrelated random-looking values while leaving
provider-specific rules active.
For example:

```toml
context_keywords = ["key", "token", "secret", "password", "credential", "auth"]
```

```toml
# Simple Regex Rule

[[rules]]
name = "AWS Access Key"
regex = 'AKIA[0-9A-Z]{16}'

# Hybrid Rule (Checks Regex AND Entropy)

[[rules]]
name = "Generic API Key"
regex = 'key = "[A-Za-z0-9]{20,}"'
entropy = 4.5 # Only flag if entropy is > 4.5
exclude_paths = ['(^|/)go\.sum$'] # Do not treat Go module checksums as secrets
```

### Ignoring Secrets

**1. Inline Comments (Best Practice):** If a specific line is a false positive, add the ignore comment to the end of
that line.

```go
apiKey := "this-is-public-info-not-a-secret" // xSentry-ignore
```

**2. Global Ignore File (`.xSentry-ignore`):** Ignore a rule everywhere by adding its exact name to the file. Blank
lines and lines starting with `#` are ignored.

```plaintext
# Ignore the generic key rule globally

Generic API Key
```

For a confirmed false positive in a historical commit, `.xSentry-ignore` also supports an exact finding exception.
Include the full commit hash, repository-relative path, line, rule name, and a short reason. This exception applies
only to that finding in full-history scans; it does not suppress the same rule in later commits or range scans.

```text
finding|<commit-sha>|path/to/file|42|Rule Name|Reason this historical finding is safe to ignore.
```

---

## CI/CD Integration

To prevent secrets from being merged, run xSentry as a blocking step in your CI pipeline.

### GitHub Actions

The repository workflow scans only the changes in pushes and pull requests. It scans full history on a manual run or weekly schedule. A range scan needs both commits available, so the checkout uses `fetch-depth: 0`.

The GitHub and GitLab examples below pin the planned `v1.2.0` release. Use them once that image tag is published
in the [xSentry container package](https://github.com/xSPRV/xSentry/pkgs/container/xsentry).
Add this example to a workflow under `.github/workflows/`:

```yaml
name: xSentry
on: pull_request
jobs:
  xSentry:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - name: Checkout code
        uses: actions/checkout@v6
        with:
          fetch-depth: 0
      - name: Run Scan
        env:
          XSENTRY_BASE_SHA: ${{ github.event.pull_request.base.sha }}
          XSENTRY_HEAD_SHA: ${{ github.sha }}
        run: |
          docker run --rm --user "$(id -u):$(id -g)" \
            -v "$GITHUB_WORKSPACE:/src:ro" \
            ghcr.io/xsprv/xsentry:v1.2.0 \
            -path=/src -base="$XSENTRY_BASE_SHA" -head="$XSENTRY_HEAD_SHA"
```

### GitLab CI

Add this to `.gitlab-ci.yml` to scan merge request changes. Use `GIT_DEPTH: "0"` so Git can find the merge base.
[GitLab runner checkout settings](https://docs.gitlab.com/ci/runners/configure_runners/)

```yaml
stages:
  - security

secret_scan:
  stage: security
  image:
    name: ghcr.io/xsprv/xsentry:v1.2.0
    entrypoint: [""]
  variables:
    GIT_DEPTH: "0"
  rules:
    - if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
  script:
    - cd "$CI_PROJECT_DIR"
    - BASE_SHA="${CI_MERGE_REQUEST_TARGET_BRANCH_SHA:-$CI_MERGE_REQUEST_DIFF_BASE_SHA}"
    - xSentry -path=. -base="$BASE_SHA" -head="$CI_COMMIT_SHA"
  allow_failure: false
```

### Azure CI

On a Windows agent, use a Windows ZIP archive and fetch complete history. This example pins the version to
`1.2.0`, which supports history scanning. Change the version and architecture together with the archive name.

```yaml
# azure-pipelines.yml
steps:
  - checkout: self
    fetchDepth: 0
  - task: PowerShell@2
    displayName: "Install and Run xSentry"
    inputs:
      targetType: 'inline'
      script: |
        $archive = "xSentry_1.2.0_windows_amd64.zip"
        $directory = Join-Path $env:AGENT_TEMPDIRECTORY "xsentry"
        $zip = Join-Path $env:AGENT_TEMPDIRECTORY $archive
        Invoke-WebRequest -Uri "https://github.com/xSPRV/xSentry/releases/download/v1.1.2/$archive" -OutFile $zip
        Expand-Archive -Path $zip -DestinationPath $directory -Force
        & (Join-Path $directory "xSentry.exe") -path="." --scan-history
```

### SARIF for GitHub code scanning

The [xSentry CI workflow](.github/workflows/status-check.yml) saves an `xsentry-sarif` artifact for completed scans,
including scans that fail the check because they found a secret. To also publish commit range results to GitHub
code scanning, enable code scanning and set the repository Actions variable `XSENTRY_UPLOAD_SARIF` to `true`.
Full history scans and fork pull requests keep their downloadable reports.

Use `-format=sarif` to write a SARIF 2.1.0 report to stdout. Findings include the rule ID and source location.
Matched credential values are omitted, and progress and diagnostics go to stderr.

```bash
./xSentry -path=. -base=origin/main -format=sarif > xsentry.sarif
```

Upload reports from scans of the checked-out revision so GitHub can locate the findings at the correct lines.
Use PR range scans for annotations and save full-history reports separately, since older line numbers can differ
from the current files.

This example scans pull requests and uploads the report after exit code 1. The scan step still fails when it finds
a secret. A scan error does not trigger an upload. See [GitHub's SARIF upload requirements](https://docs.github.com/en/code-security/how-tos/find-and-fix-code-vulnerabilities/integrate-with-existing-tools/upload-sarif-file).

```yaml
name: xSentry code scanning
on: pull_request
jobs:
  scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      actions: read
      security-events: write
    steps:
      - uses: actions/checkout@v6
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod
      - run: go build -o xSentry ./cmd/xSentry
      - name: Scan pull request
        id: scan
        env:
          XSENTRY_BASE_SHA: ${{ github.event.pull_request.base.sha }}
        run: |
          status=0
          ./xSentry -path=. -base="$XSENTRY_BASE_SHA" -format=sarif > xsentry.sarif || status=$?
          if [ "$status" -le 1 ] && [ -s xsentry.sarif ]; then
            echo "report_ready=true" >> "$GITHUB_OUTPUT"
          fi
          exit "$status"
      - name: Upload SARIF
        if: ${{ !cancelled() && steps.scan.outputs.report_ready == 'true' }}
        uses: github/codeql-action/upload-sarif@v4
        with:
          sarif_file: xsentry.sarif
          category: xsentry-pr
```

### Reporting to Dashboard

Use `-format=json` to write a report to stdout for scripts or CI:

```bash
./xSentry --scan-staged -format=json > xsentry-report.json
```

Progress and errors go to stderr. Completed scans emit one report, even when they find nothing:

```json
{"schema_version":1,"count":0,"findings":[]}
```

Each finding contains `rule_id`, `file`, `line`, and `details`, plus `commit` when available. Reports omit matched
credential values. Built-in rules have fixed IDs. For custom rules, set a unique `id` to keep it stable across rule
renames. Rules without an explicit ID use their name. Scan exit codes still apply, including exit code 1 when the
report contains findings.

If you use a central security dashboard, use `-report-url` to POST findings as JSON. xSentry sends a report only when
it finds something; the payload contains a `count` and a `findings` array.

```bash
./xSentry -path="." --scan-history \
  -report-url="https://dashboard.internal/api/webhooks/xsentry"
```

---

## Roadmap

See the [xSentry roadmap](ROADMAP.md) for release priorities, detection benchmarks, and future features.

## Security

If you find a vulnerability in xSentry itself, please open an issue or contact the maintainers directly.
