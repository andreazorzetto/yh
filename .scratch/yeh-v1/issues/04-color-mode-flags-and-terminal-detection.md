# 04: Color mode from flags, `NO_COLOR` and terminal detection

**What to build:** Color mode works the way it does in jq. Piping `yeh` into a file or another tool gives plain text, a terminal gets styles, `-C`/`--color-output` forces styles (e.g. for `less -R`), `-M`/`--monochrome-output` disables them, and a non-empty `NO_COLOR` disables them unless a flag says otherwise. The config file's `color:` setting slots into this precedence in 05.

**Blocked by:** 03 (Tokenizer renderer with fidelity)

**Status:** ready-for-agent

- [ ] With no flags and no `NO_COLOR`, styles are applied only when stdout is a terminal (standard library detection, no new dependency)
- [ ] `-C`/`--color-output` forces styles; `-M`/`--monochrome-output` disables them; giving both is a usage error
- [ ] Non-empty `NO_COLOR` disables styles; flags beat `NO_COLOR`
- [ ] Terminal detection is injectable through the entry point so tests can cover both cases
- [ ] Tests cover every combination of flag, `NO_COLOR` and terminal state
- [ ] `--help` documents the flags and `NO_COLOR`
