# 06: Per-document streaming and crash safety

**What to build:** `kubectl get -w -o yaml | yeh` shows each document as soon as it is complete instead of waiting for input to end. If the lexer or renderer panics on some input, the user still sees that document, unstyled, with one warning on stderr, and the rest of the stream continues.

**Blocked by:** 03 (Tokenizer renderer with fidelity)

**Status:** ready-for-agent

- [ ] Input is cut into documents at column-0 directives-end and document-end markers; each document is rendered and flushed as soon as it completes
- [ ] Fidelity holds across document boundaries, including the markers themselves
- [ ] A test feeds documents through a pipe one at a time and observes output for each before the next is written
- [ ] A panic while rendering a document is recovered: that document is written unstyled, one warning goes to stderr, later documents render normally and the exit code is 0
- [ ] A test triggers the recovery path through the entry point (e.g. via an injectable failure) and checks output, stderr and exit code
