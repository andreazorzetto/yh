# yeh

A terminal tool that colors YAML for reading and splits a **Stream** into one file per **Document**.

## Input

**Stream**:
The whole YAML input yeh reads, from files or stdin, holding one or more **Documents**.
_Avoid_: multi-doc YAML, file

**Document**:
One YAML document inside a **Stream**, bounded by **Directives-end markers** and **Document-end markers** or by the edges of the **Stream**.
_Avoid_: manifest, resource, object

**Directives-end marker**:
The `---` line that starts a **Document**.
_Avoid_: separator, divider, document header

**Document-end marker**:
The `...` line that explicitly ends a **Document**.

**Block scalar**:
A multi-line string introduced by `|` (literal style, keeps newlines) or `>` (folded style, joins lines), whose content is delimited by indentation.
_Avoid_: multiline, multiline comment, heredoc

**Comment**:
Text from `#` to the end of the line that carries no data.

## Highlighting

**Highlighting**:
Writing the **Stream** back out with each **Element** wrapped in its **Style**.
_Avoid_: coloring, syntax highlighting

**Fidelity**:
The guarantee that output with every **Style** removed is byte-for-byte identical to the input.
_Avoid_: round-trip, lossless

**Element**:
A category of YAML syntax that gets its own **Style**, such as key, string, number, bool, null, **Comment**, anchor, alias, tag, document, indicator, **Block scalar** or invalid.
_Avoid_: token type, syntax group

**Style**:
The foreground color, background color and text attributes (bold, italic, underline) applied to one **Element**.

**Theme**:
The mapping from every **Element** to its **Style**.
_Avoid_: color scheme, palette

**Color mode**:
Whether **Highlighting** applies **Styles**: `auto` (only when writing to a terminal), `always`, or `never`.
_Avoid_: color setting

## Splitting

**Splitting**:
Writing each **Document** of a **Stream** to its own **Split file**, as an exact copy of its original text.
_Avoid_: exploding, chunking

**Split file**:
A file produced by **Splitting** that holds exactly one **Document** and its **Owned comments**.
_Avoid_: output file, chunk

**Owned comment**:
A **Comment** that belongs to a **Document** when **Splitting**, including a block of **Comments** written directly above that **Document**'s **Directives-end marker**.

**Index**:
The position of a **Document** in the **Stream**, which prefixes every **Split file** name.
_Avoid_: counter, sequence number
