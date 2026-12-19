package cli_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files from current output")

// TestGoldenCorpus highlights every testdata/golden/NAME.yaml and compares the
// output, written as markup, with NAME.golden.
func TestGoldenCorpus(t *testing.T) {
	for _, input := range goldenInputs(t) {
		t.Run(strings.TrimSuffix(filepath.Base(input), ".yaml"), func(t *testing.T) {
			src := readFile(t, input)

			got := run(t, src)

			if got.code != 0 || got.stderr != "" {
				t.Fatalf("got exit %d and stderr %q, want exit 0 and no stderr", got.code, got.stderr)
			}
			if stripStyles(got.stdout) != src {
				t.Errorf("output with styles removed differs from the input")
			}
			gotMarkup := markup(got.stdout)
			if strings.Contains(gotMarkup, "\x1b") {
				t.Errorf("output has escape codes outside the default theme:\n%q", gotMarkup)
			}
			golden := strings.TrimSuffix(input, ".yaml") + ".golden"
			if *update {
				if err := os.WriteFile(golden, []byte(gotMarkup), 0o600); err != nil {
					t.Fatal(err)
				}
				return
			}
			assertSameLines(t, gotMarkup, readFile(t, golden))
		})
	}
}

func assertSameLines(t *testing.T, got, want string) {
	t.Helper()
	gotLines, wantLines := strings.SplitAfter(got, "\n"), strings.SplitAfter(want, "\n")
	for i := range max(len(gotLines), len(wantLines)) {
		var g, w string
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Fatalf("line %d differs:\n got  %q\n want %q", i+1, g, w)
		}
	}
}
