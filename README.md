# Liquid VPN Rules

Aggregated GeoIP and GeoSite databases for V2Ray/Xray-compatible routing.

This repository automatically builds combined `geoip.dat` and `geosite.dat`
databases from multiple upstream sources.

Matching categories from different sources are merged together, while exact
duplicate entries are removed.

## Downloads

### GeoIP

Latest database:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat
```

SHA256:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat.sha256sum
```

### GeoSite

Latest database:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geosite.dat
```

SHA256:

```text
https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geosite.dat.sha256sum
```

## Sources

### GeoIP

The resulting `geoip.dat` currently includes data from:

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-ip

### GeoSite

The resulting `geosite.dat` currently includes data from:

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-domains

Additional sources may be added in the future.

## How merging works

### GeoIP

Upstream GeoIP databases are aggregated into a single V2Ray/Xray-compatible
`geoip.dat`.

Categories from the upstream databases are preserved and combined during the
build process.

### GeoSite

GeoSite databases are parsed as V2Ray/Xray GeoSite protobuf data.

Categories with the same name are merged into a single category.

For example:

```text
Loyalsoldier: youtube ─┐
                       ├──> youtube
ZKeen:        youtube ─┘
```

Exact duplicate rules inside matching categories are automatically removed.

Different rule types are preserved.

For example:

```text
domain:example.com
full:example.com
```

are considered different rules and both are retained.

Rule attributes are preserved as well.

## Release contents

Each release contains:

```text
geoip.dat
geoip.dat.sha256sum
geosite.dat
geosite.dat.sha256sum
```

The latest release is always available through the permanent
`releases/latest/download/...` URLs shown above.

## Usage

The generated files are intended for applications compatible with the
V2Ray/Xray GeoIP and GeoSite DAT formats.

Example routing categories:

```text
geosite:TELEGRAM
geosite:YOUTUBE

geoip:TELEGRAM
geoip:CLOUDFLARE
```

The exact configuration syntax depends on the client or application using
the databases.

## Build process

The databases are built using GitHub Actions.

### GeoIP

GeoIP aggregation is performed using:

- https://github.com/v2fly/geoip

### GeoSite

GeoSite databases are decoded, merged and encoded using the protobuf
definitions from:

- https://github.com/v2fly/v2ray-core

The custom merger used by this repository is located at:

```text
scripts/merge-geosite.go
```

## Updates

New databases are generated through GitHub Actions.

Each successful build creates a new GitHub Release with a version in the
following format:

```text
YYYY.MM.DD-N
```

For example:

```text
2026.08.25-1
2026.08.25-2
2026.08.26-1
```

Applications and update scripts should normally use the permanent
`releases/latest/download/...` URLs instead of a specific release version.

## Integrity verification

SHA256 checksum files are published alongside both databases.

Example verification on Linux:

```bash
sha256sum -c geoip.dat.sha256sum
sha256sum -c geosite.dat.sha256sum
```

## Purpose

This repository is maintained for non-commercial, technical and educational
use.

Its purpose is to provide convenient aggregated routing databases for
personal VPN and proxy configurations.

## Licensing and third-party data

This repository does not claim ownership of third-party GeoIP or GeoSite
datasets.

All third-party data remains subject to the licenses, terms and usage
restrictions of the respective upstream projects.

Please refer to each upstream repository for its current licensing and usage
conditions:

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-ip
- https://github.com/jameszeroX/zkeen-domains
- https://github.com/v2fly/geoip
- https://github.com/v2fly/v2ray-core

## Disclaimer

The generated databases are provided as-is.

Upstream projects may change their data, categories, formats or availability
at any time. A successful build does not guarantee that every routing category
is present in every release.