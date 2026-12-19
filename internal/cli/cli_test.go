package cli_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/isindir/yeh/internal/cli"
)

const testVersion = "v1.2.3"

type result struct {
	stdout string
	stderr string
	code   int
}

func run(t *testing.T, stdin string, args ...string) result {
	t.Helper()
	return runWith(t, func(p *cli.Process) { p.Stdin = strings.NewReader(stdin) }, args...)
}

func runIn(t *testing.T, dir, stdin string, args ...string) result {
	t.Helper()
	return runWith(t, func(p *cli.Process) {
		p.Dir = dir
		p.Stdin = strings.NewReader(stdin)
	}, args...)
}

func runWith(t *testing.T, adjust func(*cli.Process), args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	p := cli.Process{
		Args:      args,
		Stdin:     strings.NewReader(""),
		Stdout:    &stdout,
		Stderr:    &stderr,
		LookupEnv: func(string) (string, bool) { return "", false },
		Version:   testVersion,
	}
	adjust(&p)
	if p.Dir == "" {
		p.Dir = t.TempDir()
	}
	code := cli.Run(p)
	return result{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

func assertOutput(t *testing.T, got result, want string) {
	t.Helper()
	if got.code != 0 || got.stdout != want || got.stderr != "" {
		t.Errorf("got stdout %q (exit %d, stderr %q), want %q and exit 0", got.stdout, got.code, got.stderr, want)
	}
}

func assertUsageError(t *testing.T, got result, mention string) {
	t.Helper()
	if got.code != 2 || got.stdout != "" {
		t.Errorf("got %+v, want exit 2 and empty stdout", got)
	}
	for _, want := range []string{mention, "Usage: yeh"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr is missing %q:\n%s", want, got.stderr)
		}
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestHighlightsStdin(t *testing.T) {
	assertOutput(t, run(t, "foo: bar\n"), styled("⟦key|foo⟧: ⟦str|bar⟧\n"))
}

func TestHighlightsFileArgumentsInOrder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "a: 1\n")
	writeFile(t, dir, "b.yaml", "b: x\n")

	got := runIn(t, dir, "ignored: stdin\n", "b.yaml", "a.yaml")

	assertOutput(t, got, styled("⟦key|b⟧: ⟦str|x⟧\n⟦key|a⟧: ⟦blue|1⟧\n"))
}

func TestHighlightsAbsoluteFilePath(t *testing.T) {
	elsewhere := t.TempDir()
	writeFile(t, elsewhere, "a.yaml", "a: 1\n")

	got := run(t, "", filepath.Join(elsewhere, "a.yaml"))

	assertOutput(t, got, styled("⟦key|a⟧: ⟦blue|1⟧\n"))
}

func TestDashReadsStdinAtItsPosition(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "a: 1\n")

	got := runIn(t, dir, "s: y\n", "-", "a.yaml")

	assertOutput(t, got, styled("⟦key|s⟧: ⟦str|y⟧\n⟦key|a⟧: ⟦blue|1⟧\n"))
}

func TestUnreadableFileReportsErrorAndContinues(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "a: 1\n")

	got := runIn(t, dir, "", "missing.yaml", "a.yaml")

	want := styled("⟦key|a⟧: ⟦blue|1⟧\n")
	if got.code != 1 || got.stdout != want {
		t.Errorf("got %+v, want stdout %q and exit 1", got, want)
	}
	if !strings.HasPrefix(got.stderr, "yeh: ") || !strings.Contains(got.stderr, "missing.yaml") {
		t.Errorf("stderr %q should name the unreadable file", got.stderr)
	}
}

func TestDirectoryArgumentReportsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "conf.d"), 0o700); err != nil {
		t.Fatal(err)
	}

	got := runIn(t, dir, "", "conf.d")

	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "conf.d") {
		t.Errorf("got %+v, want exit 1 with an error naming conf.d", got)
	}
}

func TestHighlightsLinesLongerThan64KiB(t *testing.T) {
	long := strings.Repeat("x", 100*1024)

	got := run(t, "a: "+long+"\nb: y\n")

	assertOutput(t, got, styled("⟦key|a⟧: ⟦str|"+long+"⟧\n⟦key|b⟧: ⟦str|y⟧\n"))
}

func TestSyntaxErrorsAreNotLookedForInMappingsTooLargeToParseInLinearTime(t *testing.T) {
	var input, want strings.Builder
	for i := range 50_000 {
		fmt.Fprintf(&input, "k%d: v\n", i)
		fmt.Fprintf(&want, "⟦key|k%d⟧: ⟦str|v⟧\n", i)
	}
	input.WriteString("a: b: c\n")
	want.WriteString("⟦key|a⟧: ⟦key|b⟧: ⟦str|c⟧\n")

	assertOutput(t, run(t, input.String()), styled(want.String()))
}

func TestReadErrorReportsAndFails(t *testing.T) {
	failing := io.MultiReader(strings.NewReader("a: 1\n"), iotest.ErrReader(errors.New("disk on fire")))

	got := runWith(t, func(p *cli.Process) { p.Stdin = failing })

	if got.code != 1 || got.stderr != "yeh: -: disk on fire\n" {
		t.Errorf("got %+v, want exit 1 and the read error on stderr", got)
	}
}

func TestVersionFlagPrintsBuildVersion(t *testing.T) {
	assertOutput(t, run(t, "", "--version"), testVersion+"\n")
}

func TestVersionFlagFallsBackToBuildInfo(t *testing.T) {
	got := runWith(t, func(p *cli.Process) { p.Version = "" }, "--version")

	// Test binaries carry build info whose main module version is "(devel)".
	assertOutput(t, got, "(devel)\n")
}

func TestHelpFlagsPrintUsage(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		t.Run(flag, func(t *testing.T) {
			got := run(t, "", flag)

			if got.code != 0 || got.stderr != "" {
				t.Fatalf("got %+v, want exit 0 and empty stderr", got)
			}
			for _, want := range []string{"Usage: yeh [flags] [FILE...]", "-h, --help", "--version", "stdin", "split"} {
				if !strings.Contains(got.stdout, want) {
					t.Errorf("usage is missing %q:\n%s", want, got.stdout)
				}
			}
		})
	}
}

func TestUnknownFlagPrintsUsageToStderrAndFails(t *testing.T) {
	assertUsageError(t, run(t, "a: 1\n", "--bogus"), "bogus")
}

func TestFlagsAreRecognizedAfterFileArguments(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "a: 1\n")

	assertOutput(t, runIn(t, dir, "", "a.yaml", "--version"), testVersion+"\n")
	assertUsageError(t, runIn(t, dir, "", "a.yaml", "--bogus"), "bogus")
}

func TestDoubleDashEndsFlags(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "--version", "a: 1\n")

	got := runIn(t, dir, "", "--", "--version")

	assertOutput(t, got, styled("⟦key|a⟧: ⟦blue|1⟧\n"))
}

func TestOldSubcommandsAreTreatedAsFiles(t *testing.T) {
	for _, arg := range []string{"help", "version"} {
		t.Run(arg, func(t *testing.T) {
			got := run(t, "", arg)

			if got.code == 0 || got.stdout != "" || !strings.Contains(got.stderr, arg) {
				t.Errorf("got %+v, want a non-zero exit with an error naming %q", got, arg)
			}
		})
	}
}
