# 07: `yeh split` core

**What to build:** `yeh split [-o DIR] [--force] [FILE...]` writes each document of a stream to its own split file, named `NNN.yaml` by index. Each split file is an exact copy of its document's original text, including its owned comments, and nothing is re-serialized. The run never overwrites existing files unless `--force` is given, and written paths are printed for scripts. Kubernetes-aware names come in 08.

**Blocked by:** 02 (`yeh` identity, flags and the test entry point)

**Status:** ready-for-agent

- [ ] `split` subcommand with `-o`/`--output-dir` (default current directory, created if missing), `--force`, and file arguments or stdin
- [ ] Each split file is a byte slice of the original input; document boundaries come from the lexer
- [ ] Owned comments follow the spec's adjacency rule: comments before the first marker go with document 1; comments after a marker go with that document; a comment block directly above a marker goes with the next document; comments separated from the marker by a blank line stay with the previous one
- [ ] `%YAML`/`%TAG` directives go with the next document
- [ ] Bare `---` and `...` lines are dropped; a `---` line with content (`--- |`, `--- !tag`, `--- # note`) is kept as is
- [ ] Whitespace-only documents are skipped; comment-only documents are written
- [ ] Index is zero-padded to at least 3 digits (wider when needed) and continuous across multiple input files
- [ ] All target paths are checked first; if any exists without `--force`, the run fails listing every clash and writes nothing
- [ ] Written paths are printed to stdout, one per line
- [ ] ADR-0003 records copying text rather than re-serializing, and why (comments and formatting survive)
- [ ] Tests through the entry point cover every comment-ownership scenario, directives, directives-end markers with content, empty and comment-only documents, index width, multiple inputs, the existing-file failure with nothing written, and `--force`
