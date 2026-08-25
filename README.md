# Liquid VPN Rules

Aggregated GeoIP and GeoSite databases for V2Ray/Xray-compatible routing.

This repository automatically builds combined `geoip.dat` and `geosite.dat`
files from multiple upstream projects.

Matching GeoSite categories are merged case-insensitively, category names are
normalized to uppercase, and exact duplicate rules are removed.

## Downloads

### GeoIP

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat
```

SHA256:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat.sha256sum
```

### GeoSite

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geosite.dat
```

SHA256:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geosite.dat.sha256sum
```

## Upstream sources

Both GeoIP and GeoSite data are currently taken from:

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-ip
- https://github.com/jameszeroX/zkeen-domains
- https://github.com/runetfreedom/russia-v2ray-rules-dat
- https://github.com/Chocolate4U/Iran-v2ray-rules
- https://github.com/MetaCubeX/meta-rules-dat

## Merge behavior

### GeoIP

All configured V2Ray/Xray-compatible GeoIP DAT files are aggregated with the
V2Fly GeoIP compiler into a single `geoip.dat`.

### GeoSite

All configured GeoSite DAT files are decoded as V2Ray/Xray protobuf data.

Category names are compared case-insensitively:

```text
TELEGRAM
telegram
TelEgRaM
```

are treated as the same category and stored as:

```text
TELEGRAM
```

Exact duplicate domain rules are removed. Different domain matching types and
attributes remain distinct.

## Source contribution analysis

Every successful release also contains:

```text
source-analysis.md
```

The report shows, separately for GeoIP and GeoSite:

- raw rule count from each source;
- unique rules inside each source;
- rules added compared with all sources listed before it;
- rules found exclusively in that source;
- total categories;
- newly introduced categories;
- categories exclusive to that source.

The configured source order is:

```text
Loyalsoldier
ZKeen
RunetFreedom
Chocolate4U
MetaCubeX
```

This means `New vs previous sources` directly shows how much each additional
source expands the aggregate after the sources above it.

`Exclusive` is order-independent and means the exact rule exists in only one
of the configured upstream sources.

## Validation

A release is published only after required GeoIP and GeoSite categories have
been found and verified to be non-empty.

Examples include:

```text
geosite:TELEGRAM
geosite:YOUTUBE
geosite:OPENAI
geosite:2GIS

geoip:TELEGRAM
geoip:CLOUDFLARE
geoip:UA
```

If a required category disappears, the workflow fails and the previous
successful release remains `latest`.

## Update policy

GitHub Actions checks upstream files every three days.

The exact downloaded upstream DAT files are fingerprinted with SHA256 and
compared with the fingerprint stored in the latest release.

If none of the upstream files changed:

```text
no merge
no validation build
no new release
```

If at least one upstream DAT changed, the repository runs the full analysis,
merge and validation pipeline.

## Release contents

A successful release contains:

```text
geoip.dat
geoip.dat.sha256sum
geosite.dat
geosite.dat.sha256sum
sources.sha256
source-analysis.md
```

## Compatibility

The generated files use standard V2Ray/Xray-compatible GeoIP and GeoSite DAT
formats and are intended for compatible clients such as Xray/V2Ray-based
applications.

Exact configuration syntax depends on the client.

## Build tools

GeoIP aggregation:

- https://github.com/v2fly/geoip

GeoSite protobuf definitions:

- https://github.com/v2fly/v2ray-core

Custom tools:

```text
scripts/merge-geosite.go
scripts/validate-dat.go
scripts/analyze-sources.go
```

## Integrity verification

```bash
sha256sum -c geoip.dat.sha256sum
sha256sum -c geosite.dat.sha256sum
```

## Purpose

This repository is maintained for non-commercial, technical and educational
use, primarily for personal VPN and proxy routing configurations.

## Licensing and third-party data

This repository does not claim ownership of third-party GeoIP or GeoSite
datasets.

All third-party data remains subject to the licenses, terms and usage
restrictions of its respective upstream project.

Please review the current terms of every upstream project before redistributing
or using the generated databases.

## Disclaimer

The generated databases are provided as-is.

Upstream projects may change their data, categories, formats, licenses or
availability at any time.
