package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const reset = "\x1b[0m"

// styleCodes maps each markup name to the escape code of the default theme in
// the spec. Number, bool and null share blue; anchor and alias share cyan.
var styleCodes = []struct{ name, code string }{
	{"key", "\x1b[91m"},
	{"str", "\x1b[33m"},
	{"blue", "\x1b[34m"},
	{"comment", "\x1b[38;5;245m"},
	{"block", "\x1b[38;5;251m"},
	{"cyan", "\x1b[36m"},
	{"tag", "\x1b[35m"},
	{"doc", "\x1b[38;5;240m"},
	{"invalid", "\x1b[30;101m"},
}

var (
	styleCode  = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	styledSpan = regexp.MustCompile(`\x1b\[[0-9;]+m([^\x1b]*)` + regexp.QuoteMeta(reset))
)

// styled turns markup such as "⟦key|foo⟧: ⟦str|bar⟧" into the escape codes
// yeh writes.
func styled(markup string) string {
	pairs := []string{"⟧", reset}
	for _, s := range styleCodes {
		pairs = append(pairs, "⟦"+s.name+"|", s.code)
	}
	return strings.NewReplacer(pairs...).Replace(markup)
}

// markup is the inverse of styled, so golden files stay readable.
func markup(output string) string {
	pairs := []string{reset, "⟧"}
	for _, s := range styleCodes {
		pairs = append(pairs, s.code, "⟦"+s.name+"|")
	}
	return strings.NewReplacer(pairs...).Replace(output)
}

func stripStyles(s string) string { return styleCode.ReplaceAllString(s, "") }

// goldenInputs returns the path of every input in the golden corpus.
func goldenInputs(tb testing.TB) []string {
	tb.Helper()
	inputs, err := filepath.Glob(filepath.Join("testdata", "golden", "*.yaml"))
	if err != nil || len(inputs) == 0 {
		tb.Fatalf("no golden inputs found (err %v)", err)
	}
	return inputs
}

func readFile(tb testing.TB, path string) string {
	tb.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	return string(b)
}
