# yeh

YAML highlighter and stream splitter for the terminal. Fork of [andreazorzetto/yh](https://github.com/andreazorzetto/yh).

## Development

Tools are pinned in `mise.toml`. Run `mise install`, then use `mise run <task>` for test, lint, vulnerability check and build. CI runs the same tasks.

PRs are squash-merged. When you finish implementing a ticket or other change, end your final message with a short Conventional Commits message for the squash commit of the whole PR (for example `feat: rename to yeh and add CLI entry point`), not just the last commit.

Never add `Co-authored-by:` trailers or other agent attribution to commit messages or PR descriptions. If your tooling adds one automatically, rewrite the commit message without it before pushing; GitHub copies every commit's trailers into the squash commit.

## Agent skills

### Issue tracker

Specs and tickets live as local markdown under `.scratch/<feature-slug>/`. See `docs/agents/issue-tracker.md`.

Do not read finished work: skip every `.scratch/<feature-slug>/` whose `spec.md` has `**Status:** done`, including all of its tickets. Inside an unfinished spec, read `**Status:** done` tickets only when the current ticket's "Blocked by" points at them.

### Triage labels

The five default triage roles plus `done`, recorded as a `**Status:**` line in each spec and ticket file. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
