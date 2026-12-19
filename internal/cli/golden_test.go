package cli_test

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files from current output")

var styleCode = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripStyles(s string) string { return styleCode.ReplaceAllString(s, "") }

// markup is the inverse of styled, so golden files stay readable.
func markup(output string) string {
	pairs := []string{reset, "⟧"}
	for _, s := range styleCodes {
		pairs = append(pairs, s.code, "⟦"+s.name+"|")
	}
	return strings.NewReplacer(pairs...).Replace(output)
}

// TestGoldenCorpus highlights every testdata/golden/NAME.yaml and compares the
// output, written as markup, with NAME.golden.
func TestGoldenCorpus(t *testing.T) {
	inputs, err := filepath.Glob(filepath.Join("testdata", "golden", "*.yaml"))
	if err != nil || len(inputs) == 0 {
		t.Fatalf("no golden inputs found (err %v)", err)
	}
	for _, input := range inputs {
		t.Run(strings.TrimSuffix(filepath.Base(input), ".yaml"), func(t *testing.T) {
			src, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}

			got := run(t, string(src))

			if got.code != 0 || got.stderr != "" {
				t.Fatalf("got exit %d and stderr %q, want exit 0 and no stderr", got.code, got.stderr)
			}
			if stripStyles(got.stdout) != string(src) {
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
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			assertSameLines(t, gotMarkup, string(want))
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
