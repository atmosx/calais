# Release

Calais follows [Semantic Versioning](https://semver.org/) (`vMAJOR.MINOR.PATCH`, with optional pre-release suffixes such as `v0.2.0-rc.1`).

Cutting a release:

```bash
# 1. Create and validate an annotated SemVer tag on a clean working tree
make release TAG=v0.1.0

# 2. Push the tag to trigger the GitHub Release workflow
git push origin v0.1.0
```

Pushing a `v*` tag triggers `.github/workflows/release.yaml`, which:
- Validates the tag against SemVer.
- Runs `go mod verify`, `go vet`, and `go test -race ./...`.
- Cross-compiles binaries for `linux/amd64`, `linux/arm64`, `darwin/amd64`, and `darwin/arm64` with version metadata injected (`calais -version`).
- Packages `calais_<version>_<os>_<arch>.tar.gz` archives and a `checksums.txt` (SHA-256) manifest.
- Publishes a GitHub Release with auto-generated release notes (configured in `.github/release.yml`), automatically marking tags with a `-` suffix (e.g. `v1.0.0-rc.1`) as pre-releases.

To build release archives locally without tagging:

```bash
make package VERSION=v0.1.0
```
