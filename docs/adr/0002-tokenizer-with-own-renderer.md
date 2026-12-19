# Highlight from `goccy/go-yaml` tokens with our own renderer

`yh` classified each line with string heuristics, and that is where most of its bugs came from: reordered blank lines, swallowed comments, dropped colons, misdetected block scalars, and silent truncation after a 64 KiB line. We tokenize the stream with the `goccy/go-yaml` lexer, which never fails on invalid input, and render the tokens ourselves so that highlighting keeps fidelity: output with styles removed equals the input byte for byte.

## Considered Options

- **Harden the line heuristics.** Rejected: every YAML construct would need its own hand-written rule, and that approach is what produced the bugs.
- **Use goccy's built-in `printer.Printer`.** Rejected after prototyping. It drops the final newline, styles some plain values as keys, has no styles for null, document markers, indicators or tags, and lets styles run across surrounding whitespace and newlines.
- **Parse to an AST and print that.** Rejected: parsing fails on invalid or partial input, which yeh must still display.

## Consequences

Lexer bugs become our bugs. A panic during highlighting falls back to printing the input unstyled with a warning on stderr, and a fuzz test guards fidelity and freedom from panics.
