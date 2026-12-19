package cli_test

import (
	"strings"
	"testing"

	"github.com/isindir/yeh/internal/cli"
)

// FuzzHighlighting checks for any input that highlighting succeeds, keeps
// fidelity and never wraps whitespace in a style.
func FuzzHighlighting(f *testing.F) {
	for _, input := range goldenInputs(f) {
		f.Add(readFile(f, input))
	}
	f.Add("a: \"x\r\n  y\"\r\n? [a, {b: &c *d}]\n: !t |-2\n   z\n...\n%TAG !e! tag:e,2000:\n--- >\n\tq\n")

	f.Fuzz(func(t *testing.T, input string) {
		if strings.Contains(input, "\x1b") {
			t.Skip("input escape codes cannot be told apart from yeh's")
		}

		got := runWith(t, func(p *cli.Process) {
			p.Stdin = strings.NewReader(input)
			p.Dir = "."
		})

		if got.code != 0 || got.stderr != "" {
			t.Fatalf("got exit %d and stderr %q, want exit 0 and no stderr", got.code, got.stderr)
		}
		if plain := stripStyles(got.stdout); plain != input {
			t.Fatalf("output with styles removed is %q, want the input %q", plain, input)
		}
		for _, span := range styledSpan.FindAllStringSubmatch(got.stdout, -1) {
			text := span[1]
			if text == "" || strings.ContainsAny(text, "\r\n") || strings.Trim(text, " \t\ufeff") != text {
				t.Fatalf("style wraps %q, want visible text only", text)
			}
		}
	})
}
