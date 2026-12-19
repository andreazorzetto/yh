// Package cli is yeh's single entry point: it parses arguments and runs a
// command against the standard input, output and error, environment and
// working directory it is given.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/isindir/yeh/internal/render"
	"github.com/isindir/yeh/internal/theme"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

// stdinName is the file argument that means standard input.
const stdinName = "-"

const usage = `Usage: yeh [flags] [FILE...]

Highlight YAML from each FILE in order, or from stdin when no FILE is given
or FILE is -.

Flags:
  -h, --help     show this help
      --version  print the version

Commands:
  split          split a stream into one file per document (not yet available)
`

// Process is everything a run may touch.
type Process struct {
	Args      []string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	LookupEnv func(key string) (string, bool)
	// Dir is the working directory; relative paths resolve against it.
	Dir string
	// Version is the release version set at build time.
	Version string
}

func (p Process) resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(p.Dir, path)
}

// Run executes yeh and returns its exit code.
func Run(p Process) int {
	flags := flag.NewFlagSet("yeh", flag.ContinueOnError)
	flags.SetOutput(p.Stderr)
	flags.Usage = func() { _, _ = fmt.Fprint(p.Stderr, usage) }
	var showHelp bool
	flags.BoolVar(&showHelp, "h", false, "")
	flags.BoolVar(&showHelp, "help", false, "")
	showVersion := flags.Bool("version", false, "")

	inputs, err := parseInterspersed(flags, p.Args)
	if err != nil {
		return exitUsage
	}

	if showHelp {
		return writeOrFail(p, usage)
	}
	if *showVersion {
		return writeOrFail(p, resolveVersion(p.Version)+"\n")
	}

	if len(inputs) == 0 {
		inputs = []string{stdinName}
	}
	code := exitOK
	for _, name := range inputs {
		if err := highlightInput(p, name); err != nil {
			reportError(p, err)
			code = exitFailure
		}
	}
	return code
}

// parseInterspersed lets flags appear before, between and after file
// arguments; everything after "--" is a file argument.
func parseInterspersed(flags *flag.FlagSet, args []string) ([]string, error) {
	var files []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		rest := flags.Args()
		if len(rest) == 0 {
			return files, nil
		}
		if consumed := len(args) - len(rest); consumed > 0 && args[consumed-1] == "--" {
			return append(files, rest...), nil
		}
		files = append(files, rest[0])
		args = rest[1:]
	}
}

func highlightInput(p Process, name string) error {
	r := p.Stdin
	if name != stdinName {
		f, err := os.Open(p.resolve(name))
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	src, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return render.Render(p.Stdout, string(src), theme.Default())
}

func writeOrFail(p Process, s string) int {
	if _, err := io.WriteString(p.Stdout, s); err != nil {
		reportError(p, err)
		return exitFailure
	}
	return exitOK
}

func reportError(p Process, err error) {
	_, _ = fmt.Fprintln(p.Stderr, "yeh:", err)
}

// resolveVersion prefers the build-time version; `go install` builds have
// none, so it falls back to the module version Go embeds in the binary.
func resolveVersion(buildVersion string) string {
	if buildVersion != "" {
		return buildVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
}
