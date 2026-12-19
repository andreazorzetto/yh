# 05: Config file and theme

**What to build:** A user writes a YAML config file to set the color mode and restyle any element. Elements left out keep `yh`'s default style, and mistakes are reported clearly instead of being ignored. Delivers upstream #14.

**Blocked by:** 04 (Color mode from flags, `NO_COLOR` and terminal detection)

**Status:** ready-for-agent

- [ ] Config location resolves in order: `--config PATH`, `YEH_CONFIG`, `$XDG_CONFIG_HOME/yeh/config.yaml`, `~/.config/yeh/config.yaml`
- [ ] A missing file at a default location is silently ignored; a missing file named by `--config` or `YEH_CONFIG` is an error
- [ ] Top-level `color: auto|always|never` sits in the precedence: flags, then config, then `NO_COLOR`, then terminal detection
- [ ] `theme` maps element names to styles with `fg`, `bg`, `bold`, `italic` and `underline`; colors accept names (including `bright-*`), 0–255 and `#rrggbb`
- [ ] Partial themes merge over the defaults
- [ ] Unknown top-level keys, element names, style keys or colors fail with a message naming the problem and a non-zero exit
- [ ] Tests cover location resolution, precedence with config, every color form, partial themes and each invalid-config error
