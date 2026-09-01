# CLAUDE.md

Guidance for Claude Code working in this repository.

This repository builds merged V2Ray/Xray-compatible `geoip.dat` and `geosite.dat`
from upstream DAT releases. It ships data, not a service: every change is judged
by whether the published databases stay correct, reproducible and installable.

## Working agreement

- Edit files in the working tree. Do **not** run `git commit`, `git push`, or
  create branches, tags or releases. The maintainer reviews the diff and commits.
- When a change spans several files, leave all of them in a consistent state and
  summarize what changed and why.
- Prefer a complete final file over scattered partial edits.

## Pipeline invariants

Do not change these without being asked. Each one is a deliberate decision, and
"cleaning it up" silently breaks published output.

- **`v2fly/geoip` is pinned to a tag** (`--branch "202608050239"` in the
  workflow). Do not float it to `main` or `latest`.
- **MetaCubeX GeoIP is intentionally not merged.** Contribution analysis showed
  it added no unique CIDRs or categories over the configured sources. MetaCubeX
  is used for **GeoSite only**. Do not "restore the missing source".
- **The change gate is an upstream fingerprint.** `sources.sha256` is compared
  against the copy in the latest release; identical means no merge, no release,
  no Pages deploy. Do not replace this with an unconditional build, and keep
  `sources.sha256` in the release assets — dropping it forces a rebuild forever.
- **Release tags are `YYYY.MM.DD-N`**, with `N` derived from existing tags for
  that date, published with `--latest`.
- **A release is published only after validation passes.** Never reorder the
  validation steps after the release step, and never add `|| true` to them: a
  failed validation must leave the previous release as `latest`.
- **Merge output must stay deterministic** — categories sorted, rules sorted,
  `proto.MarshalOptions{Deterministic: true}`. Reproducible output is what makes
  checksums meaningful.

## Category contract

`scripts/merge-geosite.go` defines the semantics. Preserve them:

- Categories are matched **case-insensitively** (`telegram`, `TelEgRaM` and
  `TELEGRAM` are one category) and emitted **uppercase**.
- Merging is a **union** of rules across sources; input order affects nothing
  but log output. Adding a source can only add rules, never replace them.
- Deduplication keys on the **full protobuf encoding of each rule**, so
  `domain` / `full` / `keyword` / `regexp` and differing attributes stay
  distinct. Do not "simplify" this to compare only the domain string.

The required-category lists passed to `validate-dat` in the workflow are a
**contract**, not an arbitrary sample: they are the categories the published
databases are relied on to contain. Adding entries is fine. Removing one is a
deliberate decision — ask first.

Names in those lists must be written in the exact canonical uppercase form. The
validator fails on missing, empty **and case-mismatched** names, so
`"telegram"` fails the build even though the category exists.

## Before proposing a change as done

CI enforces all of these, so check them locally first:

```bash
gofmt -l scripts          # must print nothing
go vet ./scripts/merge-geosite.go
go vet ./scripts/validate-dat.go
go vet ./scripts/analyze-sources.go
go mod verify
git diff --exit-code -- go.mod go.sum   # go.mod/go.sum must stay clean
```

Each script is built as a standalone `main` via `go build -o <bin> ./scripts/<file>.go`,
so they cannot share package-level identifiers. Keep each file self-contained.

## Non-obvious behavior

- **Pages is not redeployed when upstreams are unchanged.** `deploy-pages` is
  gated on `sources_changed == 'true'`, so a no-change run leaves the previous
  deployment in place. Pages and the latest release can therefore be built from
  the same data but at different times.
- **A failed validation leaves stale artifacts published.** `latest` keeps
  pointing at the previous release, which is the intended safety behavior — but
  it means a silently failing schedule looks identical to "nothing changed".
  Check the workflow run history, not just the release list.
- **`workflow_dispatch` reruns are not free of side effects.** If upstreams
  changed since the last release, a manual run publishes a real release.
- **GitHub disables scheduled workflows in public repositories after 60 days
  without repository activity.** If releases stop appearing, check that the
  schedule is still enabled before debugging the pipeline itself.
- Upstream projects can change their categories, formats or availability at any
  time. A validation failure is more often an upstream change than a bug here.

## Secrets

This repository holds no credentials and must not gain any. The workflow uses
only `${{ github.token }}`. Never add tokens, keys, UUIDs or endpoint details to
files, commit messages or logs.
