# 09: Release pipeline and README

**What to build:** Pushing a `v*` tag publishes a GitHub release with `yeh` binaries for linux, darwin and windows on amd64 and arm64, along with checksums and build provenance. Users install with `mise use github:isindir/yeh` and learn from the README how to configure the theme and use `split`. Delivers upstream #18.

**Blocked by:** 05 (Config file and theme), 06 (Per-document streaming and crash safety), 08 (Split file names from Kubernetes metadata and `--name` templates)

**Status:** ready-for-agent

- [ ] goreleaser builds linux, darwin and windows for amd64 and arm64, with the version set at build time; archives are tar.gz (zip on Windows) and include checksums
- [ ] A tag-triggered workflow installs tools through the mise GitHub Action, runs test, lint and vuln, then goreleaser, and publishes GitHub build provenance attestations
- [ ] `mise run` has a task for a local snapshot release that passes
- [ ] README covers: what yeh is, `mise use github:isindir/yeh` install, highlighting usage and color mode, config file location and a theme example with every element, `split` usage with naming and `--force`, and credit to upstream `yh` under Apache-2.0
- [ ] README states that the maintainer renames the GitHub repo to `isindir/yeh` before tagging `v1.0.0`
- [ ] No Homebrew tap is configured
