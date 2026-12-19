# yeh v1.0.0: maintained YAML highlighter and splitter

**Status:** ready-for-agent

## Problem Statement

I pipe `kubectl`, `helm template` and `kustomize build` output into `yh` to read YAML in color, but the tool has been unmaintained since 2020 and is not trustworthy. It moves blank lines to the top, prints comment lines as empty lines, silently drops colons inside comments, greys out lines that follow any value containing `|` or `>`, stops at a line that reads `EOF`, and silently drops everything after a line longer than 64 KiB while still exiting 0. It forces color codes into files and pipes, ignores `NO_COLOR`, has a fixed theme, ships no ARM binaries and has no CI. Separately, I regularly need to split a stream of several documents into one file per document without losing the comments that belong to each document, and I have no tool for that.

## Solution

A maintained fork named `yeh` (see ADR-0001). Highlighting is rebuilt on the `goccy/go-yaml` lexer with our own renderer (see ADR-0002), and it guarantees fidelity: removing the color codes from the output gives back the input byte for byte. Color follows jq conventions (on for terminals, off for pipes, overridable by flag, config or `NO_COLOR`). The theme is configurable in a YAML config file, and the defaults are `yh`'s colors. A `yeh split` subcommand writes each document of a stream to its own split file as an exact copy of its original text, owned comments included. Releases are built by goreleaser for linux, darwin and windows on amd64 and arm64 and installed through mise. The dev tooling is pinned in `mise.toml` and used by CI too.

## User Stories

### Highlighting

1. As a kubectl user, I want to pipe `kubectl get … -o yaml` into `yeh` and see keys, strings, numbers, bools and nulls in distinct colors, so that I can scan documents quickly.
2. As a user, I want blank lines to stay exactly where they are in the input, so that the document structure I see matches the source.
3. As a user, I want comment-only lines shown in full in their own color, so that annotations in my documents are not lost.
4. As a user, I want trailing comments after a value shown in the comment color, not the value color, so that I can tell data from notes.
5. As a user, I want colons and spacing inside comments and values left untouched, so that what I read is what the file says.
6. As a user, I want a value containing `|` or `>` (like `cmd: a | b`) treated as an ordinary string, so that the lines after it are not greyed out.
7. As a user, I want block scalar content (after `|` or `>`) shown in its own style, so that embedded config files and scripts stand apart from structure.
8. As a user, I want a line reading `EOF` treated as ordinary content, so that highlighting never stops early.
9. As a kubectl user, I want very long lines (e.g. `last-applied-configuration` annotations) highlighted fully, so that nothing after them disappears.
10. As a user, I want `yeh` to exit non-zero with a message when it cannot read its input, so that failures are never silent.
11. As a user, I want invalid YAML still shown, with the invalid part flagged in its own style, so that I can find the mistake.
12. As a Kubernetes user, I want `managedFields` keys such as `f:metadata` and `k:{"type":"Available"}` highlighted as keys, so that server-side-apply output reads correctly.
13. As a user, I want image references, URLs and timestamps containing colons highlighted as whole strings, so that values are never split or mangled.
14. As a user, I want anchors, aliases and tags in their own colors, so that YAML references stand out.
15. As a user, I want directives-end markers, document-end markers and `%YAML` directives shown in their own style, so that document boundaries are visible.
16. As a user, I want indicators (`-`, `:`, `?`, `,`, brackets and braces, `|`, `>`) left uncolored by default but configurable, so that structure is quiet unless I want it.
17. As a Windows-line-endings user, I want CRLF input preserved exactly, so that fidelity holds for files from any platform.
18. As a user, I want input without a trailing newline to come back without one, so that fidelity holds exactly.
19. As a `kubectl get -w -o yaml` user, I want each document shown as soon as it is complete, so that I can watch live changes.
20. As a user, I want a crash inside the YAML lexer to fall back to printing the input uncolored with a warning on stderr, so that I always see my data.
21. As a user, I want to pass files as arguments (`yeh a.yaml b.yaml`), with `-` or no argument meaning stdin, so that I don't need `cat`.

### Color mode and theme

22. As a user, I want colors only when stdout is a terminal by default, so that redirecting to a file or another tool gives clean text.
23. As a `less -R` user, I want `-C`/`--color-output` to force color, so that I can page colored output.
24. As a user, I want `-M`/`--monochrome-output` to disable color, so that I can get plain text even in a terminal.
25. As a user, I want `NO_COLOR` respected, so that `yeh` follows my global preference.
26. As a user, I want a `color: auto|always|never` setting in my config file that beats `NO_COLOR` but loses to flags, so that precedence follows no-color.org.
27. As a user, I want to set each element's foreground, background, bold, italic and underline in a config file, so that the colors suit my terminal theme.
28. As a user, I want colors given as names (`bright-red`), 256-color numbers or `#rrggbb`, so that I can be as precise as my terminal allows.
29. As a user, I want elements I don't mention in the config to keep their default style, so that I only configure what I care about.
30. As a user, I want the config read from `$XDG_CONFIG_HOME/yeh/config.yaml`, falling back to `~/.config/yeh/config.yaml`, so that it lives where my other tools' configs live.
31. As a user, I want `--config PATH` and `YEH_CONFIG` to point at another config file, so that I can keep per-project or per-machine themes.
32. As a user, I want a clear error and non-zero exit when the config file is invalid or names an unknown element or color, so that typos don't fail silently.
33. As a user with no config file, I want `yh`'s familiar colors, so that switching to `yeh` changes nothing visually.

### Command line

34. As a user, I want `-h`/`--help` to describe usage, flags and the `split` subcommand, so that I can learn the tool from the terminal.
35. As a user, I want `--version` to print the release version even for `go install` builds, so that I can report issues accurately.
36. As a user, I want unknown flags to fail with a usage message and non-zero exit, so that mistakes are obvious.

### Splitting

37. As a helm or kustomize user, I want `yeh split` to write each document of a stream to its own split file, so that I can review, diff or commit documents one by one.
38. As a user, I want each split file to be an exact copy of its document's original text, so that quoting, key order, spacing and comments survive.
39. As a user, I want comments after a directives-end marker to stay with that document, so that `# Source:` lines from helm stay with their document.
40. As a user, I want a block of comments directly above a directives-end marker (no blank line between) to go with the next document, so that section headers stay with what they introduce.
41. As a user, I want comments separated from the next directives-end marker by a blank line to stay with the previous document, so that trailing notes stay with what they describe.
42. As a user, I want comments before the first directives-end marker to belong to the first document, so that file headers are not lost.
43. As a user, I want `%YAML` and `%TAG` directives to go with the document they precede, so that each split file stays valid.
44. As a user, I want bare `---` and `...` lines dropped from split files, so that each file holds just its document.
45. As a user, I want a `---` line that carries content (`--- |`, `--- !tag`, `--- # note`) kept as it is, so that the document's meaning is unchanged.
46. As a user, I want split files named `NNN-<kind>-<namespace>-<name>.yaml` (lowercased, filesystem-safe, namespace only when present), so that I can tell documents apart at a glance.
47. As a user, I want documents without `kind` and `metadata.name` named `NNN.yaml`, so that every document is written.
48. As a user, I want the index zero-padded and in stream order, so that the files sort the way they appeared.
49. As a user, I want `--name` to template the part after the index from `.Kind`, `.Name`, `.Namespace` and `.APIVersion`, so that I can choose my own naming.
50. As a user, I want `.yaml` added unless my template already ends in `.yaml` or `.yml`, so that templates stay short.
51. As a user, I want split files written to the current directory by default and to `-o`/`--output-dir DIR` otherwise, creating it if missing, so that I control where they go.
52. As a user, I want the run to fail before writing anything if any split file already exists, so that I never overwrite work by accident.
53. As a user, I want `--force` to overwrite existing files, so that I can regenerate a directory deliberately.
54. As a user, I want documents containing only whitespace skipped, so that stray directives-end markers don't create empty files.
55. As a user, I want comment-only documents written, so that no comment is lost.
56. As a user, I want several input files split into one continuous index sequence, so that I can merge sources into one directory.
57. As a user, I want invalid YAML still split (named `NNN.yaml` when it can't be read for naming), so that broken input doesn't block me.
58. As a scripter, I want the written paths printed to stdout one per line, so that I can pipe them into other commands.

### Distribution and development

59. As an Apple Silicon or ARM Linux user, I want release binaries for arm64, so that I can install without building from source.
60. As a user, I want to install with `mise use github:isindir/yeh`, documented in the README along with where the config file lives, so that setup is one command.
61. As a user, I want release checksums and build provenance attestations, so that I can verify what I install.
62. As a contributor, I want `mise install` to provide the exact Go, golangci-lint, goreleaser and govulncheck versions, so that my environment matches CI.
63. As a contributor, I want `mise run test`, `lint`, `vuln` and `build` tasks, so that the commands are the same locally and in CI.
64. As a maintainer, I want CI on every pull request running the same mise tasks, so that regressions and vulnerable dependencies are caught before merge.
65. As a maintainer, I want pushing a `v*` tag to publish a release through goreleaser, installing its tools through mise, so that releasing is one step.
66. As a maintainer, I want the README to credit upstream `yh` under the Apache-2.0 license, so that attribution obligations are met.

## Implementation Decisions

- **Identity.** Binary and repo are `yeh`, and the module path is `github.com/isindir/yeh`. First release is `v1.0.0`, with tags in Go's `vMAJOR.MINOR.PATCH` form. The GitHub repo rename is done by the maintainer in repository settings, ideally before release.
- **Layout.** A thin `main` at the root calls a single in-process entry point. Everything else lives in internal packages: the renderer, theme, config and splitter. There is no public Go API.
- **Entry point (the single test seam).** It takes the arguments, an input reader, output and error writers, the environment (as a lookup, not the process environment), a working directory that relative input paths and `split` output resolve against, and the build-time version. It returns an exit code: 0 on success, 1 when an input or output fails, 2 for usage errors. Flags may appear anywhere among file arguments; `--` ends flags. `main` only wires real process values into it.
- **Dependencies.** `goccy/go-yaml` is the only runtime dependency. `aurora` is removed and the color codes are written directly. The YAML library is also used to read the config file and, read-only, to get `kind`, `metadata` and `apiVersion` for split file names.
- **Toolchain.** `mise.toml` pins Go 1.27.5 (fixing six standard-library vulnerability findings present in 1.27.4), golangci-lint 2.16.0, goreleaser 2.20.6 and govulncheck 1.11.0, and defines tasks for test, lint, vuln and build. `go.mod` moves from `go 1.15` to `go 1.27` with `toolchain go1.27.5`, so builds outside mise also get the patched toolchain. `mise.toml` sets `min_version` to the first mise release that can verify attestations on macOS. golangci-lint v2 runs the standard linters plus the `gofumpt` formatter.
- **Renderer.** Our own renderer walks goccy lexer tokens and wraps only the visible text of each element in its style. Whitespace and newlines are never inside a style, so colors never spill to the end of a line. It writes the original text of each token, which is what guarantees fidelity. Elements and their defaults:

  | Element | Default style |
  |---|---|
  | key (includes merge key `<<`) | bright-red |
  | string (plain and quoted) | yellow |
  | number | blue |
  | bool | blue |
  | null (`null`, `~`) | blue |
  | comment | 256-color 245 |
  | block-scalar (content) | 256-color 251 |
  | anchor, alias | cyan |
  | tag | magenta |
  | document (`---`, `...`, directives) | 256-color grey |
  | indicator | none |
  | invalid | black on bright-red |

- **Streaming.** Input is read line by line and cut into documents at directives-end and document-end markers in column 0. Each document is tokenized and written as soon as it is complete, and the output is flushed after each one. The line reader has no line-length limit.
- **Crash safety.** A panic while tokenizing or rendering a document is recovered. That document is written unstyled, a single warning goes to stderr, and processing continues. The exit code stays 0.
- **Color mode.** Precedence from highest to lowest:
  1. `-C`/`-M` flags.
  2. The config file's `color:` setting.
  3. `NO_COLOR` (any non-empty value means never).
  4. Terminal detection on stdout using the standard library.
- **Config.** YAML, with the location resolved in this order: `--config`, `YEH_CONFIG`, `$XDG_CONFIG_HOME/yeh/config.yaml`, `~/.config/yeh/config.yaml`. A missing file at a default location is not an error. A missing file given by flag or env var is an error. The schema has a top-level `color` and a `theme` mapping element names to styles. Each style has `fg`, `bg`, `bold`, `italic` and `underline`. Colors are names, 0–255, or `#rrggbb`. Unknown keys, elements or colors are errors. Partial themes merge over the defaults.
- **Command line.** `yeh [flags] [FILE...]` highlights. `yeh split [-o DIR] [--name TPL] [--force] [FILE...]` splits. Global flags: `-h/--help`, `--version`, `-C/--color-output`, `-M/--monochrome-output`, `--config PATH`. The `yh` subcommands `help` and `version` are removed. `--version` comes from a build-time setting, falling back to Go build info.
- **Splitting.**
  - Document boundaries come from the lexer, and each split file is a byte slice of the original input. Nothing is re-serialized (the ADR for this lands with the splitting ticket).
  - Comment ownership follows the adjacency rule in stories 39–43.
  - Directives-end and document-end marker lines are dropped unless they carry content.
  - Names follow stories 46–50. The index is always prepended outside the template and is unique per run, so names within a run cannot collide.
  - Every target path is checked before anything is written. If any exists and `--force` is absent, the run fails with all clashing paths listed.
  - Whitespace-only documents are skipped and comment-only documents are written. Index width is at least 3 digits, wider when the document count needs it.
  - Several input files share one index sequence. Written paths go to stdout.
- **Release.** goreleaser builds linux, darwin and windows on amd64 and arm64 with the version set at build time. Archives are tar.gz (zip on Windows), with checksums and GitHub build provenance attestations. A tag-triggered GitHub Actions workflow installs tools through the mise GitHub Action. The PR workflow runs the test, lint and vuln tasks the same way. No Homebrew tap.
- **Delivery.** One stacked PR per ticket in `issues/`, 01 to 09:
  1. Toolchain and CI.
  2. Identity, flags and entry point.
  3. Renderer and fidelity.
  4. Color mode.
  5. Config and theme.
  6. Streaming and crash safety.
  7. Split core.
  8. Split naming.
  9. Release and README.

  Each ticket's "Blocked by" line records its true dependencies.

## Testing Decisions

- **One seam.** Every test drives the in-process entry point: arguments, input and environment in; output, stderr, exit code and files written under a temporary directory out. No tests target internal packages directly, so the internals stay free to change.
- **Good tests check external behavior only:** what a user would see on the terminal or find on disk for a given input, flags, environment and config.
- **Golden tests.** A corpus of input YAML files, each with expected styled output, covering every bug in the problem statement and every element. The corpus includes real `kubectl`, `helm template` and `kustomize build` output, `managedFields`, CRLF, a missing final newline, lines over 64 KiB, invalid YAML, anchors, tags and streams of several documents.
- **Fidelity fuzz test.** For arbitrary input, output with styles removed equals the input, and nothing panics or hangs.
- **Color and config tests.** Every precedence combination of flags, the config `color` setting, `NO_COLOR` and terminal detection. Partial themes, every color form, and invalid configs with their error messages and exit codes.
- **Command-line tests.** Help, version, unknown flags, file arguments, `-`, unreadable files.
- **Splitting tests.** Comment ownership scenarios (header comments, `# Source:` comments, adjacent and blank-line-separated comment blocks), directives, directives-end markers with content, naming with and without kind, metadata and namespace, `--name` templates, index width, existing-file failure with nothing written, `--force`, whitespace-only and comment-only documents, multiple inputs, invalid YAML, and stdout path listing.
- **Process.** Test-first (red, green, refactor) per ticket.
- **Prior art.** The existing `yh` unit tests cover line classification helpers and will be replaced. Their cases are carried into the golden corpus as inputs.

## Out of Scope

- A kubectl plugin (upstream #10).
- A Homebrew tap or formula (mise is the supported installer).
- Windows legacy console handling; colors rely on terminals that understand ANSI codes, such as Windows Terminal.
- Re-serializing, reformatting or validating YAML. yeh never changes document content.
- Merging split files back into a stream.
- Named built-in themes beyond the default.
- Commenting on or closing upstream issues.

## Further Notes

Upstream issue disposition:
- Fixed by this spec: #20 (blank lines reordered), #24 (comment lines swallowed) and #23 (comment color).
- Delivered: #14 (configurable colors) and #18 (ARM builds).
- Declined: #10 (kubectl plugin).
- Not real issues: #22 (non-breaking space typed before `yh`), #25 (spam) and #11 (already in homebrew-core).

Bugs found in the fork's own analysis: a `bufio.Scanner` 64 KiB limit combined with the error check sitting inside the loop, an `EOF` sentinel line, block scalar detection via substring match, forced color, dropped comment colons, and unknown arguments exiting 0.

A throwaway prototype confirmed that goccy v1.19.2 tokenizes everything above, including invalid YAML, without errors, adds no further dependencies, and handles 200,000 lines in about 0.3 s.
