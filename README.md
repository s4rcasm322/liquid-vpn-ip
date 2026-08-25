# Liquid VPN RULES

Aggregated GeoIP database for V2Ray/Xray-compatible routing.

The database is built automatically from multiple upstream GeoIP sources
and published as a single `geoip.dat`.

## Download

Latest version:

https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat

SHA256:

https://github.com/s4rcasm322/liquid-vpn-rules/releases/latest/download/geoip.dat.sha256sum

## Sources

Currently included:

- https://github.com/Loyalsoldier/v2ray-rules-dat
- https://github.com/jameszeroX/zkeen-ip

## Purpose

This repository is intended for non-commercial use.

All third-party datasets remain subject to the terms and licenses
of their respective upstream projects.

## Build

The final `geoip.dat` is generated with:

- https://github.com/v2fly/geoip

The upstream databases are downloaded during GitHub Actions builds
and merged into a single V2Ray/Xray-compatible GeoIP database.

## Disclaimer

This repository does not claim ownership of third-party IP datasets.
Please refer to each upstream project for licensing and usage terms.