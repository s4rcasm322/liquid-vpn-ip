# Liquid VPN Rules

> [!WARNING]
> This material is provided for scientific, technical, and educational purposes only. The author assumes no responsibility for any other use of the provided material. Before using it, make sure that your actions comply with the laws of your country. Any use for unlawful purposes is strictly prohibited. Commercial use of the provided material is not permitted.

Aggregated GeoIP and GeoSite databases for V2Ray/Xray-compatible routing.

This repository builds combined `geoip.dat` and `geosite.dat` files from
multiple upstream projects.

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

### GeoIP

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-ip
- https://github.com/runetfreedom/russia-v2ray-rules-dat
- https://github.com/Chocolate4U/Iran-v2ray-rules

MetaCubeX GeoIP is intentionally not merged because contribution analysis
showed that it added no unique CIDRs or categories beyond the other configured
sources.

### GeoSite

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-domains
- https://github.com/runetfreedom/russia-v2ray-rules-dat
- https://github.com/Chocolate4U/Iran-v2ray-rules
- https://github.com/MetaCubeX/meta-rules-dat

## Merge behavior

### GeoIP

Configured V2Ray/Xray-compatible GeoIP DAT files are aggregated with the V2Fly
GeoIP compiler into a single `geoip.dat`.

### GeoSite

Configured GeoSite DAT files are decoded as V2Ray/Xray protobuf data.

Category names are compared case-insensitively:

```text
TELEGRAM
telegram
TelEgRaM
```

are merged into a single canonical category:

```text
TELEGRAM
```

Exact duplicate domain rules are removed. Different matching types and
attributes remain distinct.

## Update policy

GitHub Actions checks upstream files every three days.

Downloaded upstream DAT files are fingerprinted with SHA256 and compared with
the fingerprint stored in the latest successful release.

If no upstream file changed, no merge and no new release are performed.

If at least one upstream DAT changed, the full analysis and merge pipeline
runs.

## Release contents

```text
geoip.dat
geoip.dat.sha256sum
geosite.dat
geosite.dat.sha256sum
<category>@domain.mrs   (one per published category)
<category>@ipcidr.mrs   (one per published category)
mrs.sha256
sources.sha256
```

## Mihomo (.mrs) rule-sets

In addition to the combined DAT files, a fixed set of categories is also
published as individual [mihomo](https://github.com/MetaCubeX/mihomo)
`.mrs` rule-sets, converted from the same merged `geoip.dat` / `geosite.dat`
with mihomo's own `convert-ruleset` tool. This lets a mihomo/Clash.Meta
config reference a single category directly as a `rule-providers` entry
instead of downloading the full DAT file.

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/<category>@domain.mrs
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/<category>@ipcidr.mrs
```

Only categories present in the merged output are published; the exact list
is defined in the build workflow. The mrs domain format only supports full
and suffix domain matches, so keyword/regex geosite rules for a category are
dropped during conversion — the workflow log for each category reports how
many rules were skipped for this reason.

## Compatibility

The generated files use V2Ray/Xray-compatible GeoIP and GeoSite DAT formats.

## Build tools

GeoIP aggregation:

- https://github.com/v2fly/geoip

GeoSite protobuf definitions:

- https://github.com/v2fly/v2ray-core

Custom tools:

```text
scripts/merge-geosite.go
scripts/export-geosite-mrs-sources.go
scripts/export-geoip-mrs-sources.go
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

This repository does not claim ownership of third-party GeoIP or GeoSite data.

All third-party data remains subject to the licenses, terms and usage
restrictions of its respective upstream project.

## Disclaimer

The generated databases are provided as-is.

Upstream projects may change their data, categories, formats, licenses or
availability at any time.
