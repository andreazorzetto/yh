# 03: Tokenizer renderer with fidelity

**What to build:** Highlighting is rebuilt on the `goccy/go-yaml` lexer with our own renderer (ADR-0002). Every element gets its default style from the spec's theme table, and highlighting keeps fidelity: output with styles removed is byte-for-byte the input. All of `yh`'s reported and newly found highlighting bugs are fixed. Styles are always applied at this stage (color mode arrives in 04).

**Blocked by:** 02 (`yeh` identity, flags and the test entry point)

**Status:** ready-for-agent

- [x] `aurora` and the line heuristics are removed; `goccy/go-yaml` is the only runtime dependency
- [x] Each element (key, string, number, bool, null, comment, block-scalar, anchor, alias, tag, document, indicator, invalid) renders in its default style from the spec
- [x] Styles wrap only visible text, never surrounding whitespace or newlines
- [x] Blank lines stay in place (upstream #20); comment-only lines render in full (#24); trailing comments use the comment style (#23)
- [x] Colons and spacing in comments and values are untouched; `cmd: a | b` does not affect following lines; a line reading `EOF` is ordinary content
- [x] Lines over 64 KiB are highlighted fully; a read error reports to stderr and exits non-zero
- [x] Golden corpus covers every element and every bug in the spec's problem statement, plus `managedFields`, CRLF, missing final newline, invalid YAML, anchors, tags, and real kubectl, helm and kustomize output
- [x] A fuzz test asserts fidelity and no panics for arbitrary input
