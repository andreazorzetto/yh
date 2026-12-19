# Maintain the fork as `yeh`, a separate tool

Upstream `andreazorzetto/yh` has been dormant since November 2020 with real bugs open, and homebrew-core still ships a `yh` built from it. We maintain this fork as an independent tool named `yeh`, with module path `github.com/isindir/yeh`, starting at `v1.0.0`, rather than upstreaming fixes or keeping the `yh` name, which would collide with the existing binary and confuse users about which one they have.

## Consequences

- Breaking command-line changes against `yh` are allowed: the `help` and `version` subcommands are gone in favor of flags, and color is no longer forced when output is not a terminal.
- All Go code except a thin `main` lives under `internal/`, so the `v1` stability promise covers only the command line and the config file, not a Go API. `yh`'s exported `highlight` package is not carried over.
- Distribution is through GitHub release binaries installed with mise, not Homebrew.
