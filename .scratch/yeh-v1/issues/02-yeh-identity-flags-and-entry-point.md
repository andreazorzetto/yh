# 02: `yeh` identity, flags and the test entry point

**What to build:** The tool is `yeh`: `go install github.com/isindir/yeh@latest` produces a `yeh` binary. `yeh -h`/`--help` explains usage, `yeh --version` prints the version even for `go install` builds, unknown flags fail with usage and a non-zero exit, and `yeh a.yaml b.yaml` or `yeh -` reads files or stdin. Highlighting itself still uses the existing line-based code. Behind the thin `main`, everything runs through a single in-process entry point that is the only test seam for the rest of the effort (see spec, Testing Decisions).

**Blocked by:** 01 (Pinned toolchain and CI)

**Status:** ready-for-agent

- [x] Module path is `github.com/isindir/yeh`; the binary is named `yeh`
- [x] All non-`main` code lives under `internal/`; the exported `highlight` package is gone
- [x] A single entry point takes arguments, an input reader, output and error writers, an environment lookup and a filesystem root, and returns an exit code; `main` only wires real process values into it
- [x] `-h`/`--help` prints usage (flags, file arguments, and a placeholder mention of `split`) and exits 0
- [x] `--version` prints a build-time version, falling back to Go build info, and exits 0
- [x] The `yh` subcommands `help` and `version` are gone; unknown flags or arguments print usage to stderr and exit non-zero
- [x] File arguments are highlighted in order; no argument or `-` reads stdin; an unreadable file reports an error and exits non-zero
- [x] The existing `yh` unit-test cases are moved to drive the entry point
