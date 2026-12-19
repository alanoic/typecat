// Package cli implements the typecat command-line interface.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/alanoic/typecat/internal/catspeak"
)

// BuildInfo describes the build of the running binary. Commit and Date
// are empty when unknown, e.g. for binaries built with `go install`.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// String formats the build info for --version, leaving out any parts
// that are unknown.
func (b BuildInfo) String() string {
	var details []string
	if b.Commit != "" {
		details = append(details, "commit "+b.Commit)
	}
	if b.Date != "" {
		details = append(details, "built "+b.Date)
	}
	if len(details) == 0 {
		return "typecat " + b.Version
	}
	return fmt.Sprintf("typecat %s (%s)", b.Version, strings.Join(details, ", "))
}

// Run executes typecat with args (excluding the program name) and
// returns the process exit code. Output goes to stdout; errors go to
// stderr with exit code 1 (or 2 for invalid flags).
func Run(args []string, stdout, stderr io.Writer, build BuildInfo) int {
	fs := flag.NewFlagSet("typecat", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "print version information and exit")
	var showHelp bool
	fs.BoolVar(&showHelp, "h", false, "show this help and exit")
	fs.BoolVar(&showHelp, "help", false, "show this help and exit")
	fs.Usage = func() { printUsage(stderr) }

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if showHelp {
		fs.Usage()
		return 0
	}

	if *showVersion {
		_, _ = fmt.Fprintln(stdout, build)
		return 0
	}

	path, err := parsePath(fs.Args())
	if err != nil {
		return fail(stderr, err)
	}

	content, err := readFile(path)
	if err != nil {
		return fail(stderr, err)
	}

	result, err := catspeak.Transform(content)
	if err != nil {
		return fail(stderr, err)
	}
	_, _ = fmt.Fprint(stdout, result)
	return 0
}

// printUsage writes the help text to w.
func printUsage(w io.Writer) {
	_, _ = fmt.Fprint(w, `Usage: typecat [options] <path-to-file>

Options:
  -h, --help   show this help and exit
  --version    print version information and exit
`)
}

// fail prints err to stderr and returns the exit code for a failed run.
func fail(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintf(stderr, "typecat: %v\n", err)
	return 1
}

// parsePath returns the file path from the positional arguments.
func parsePath(args []string) (string, error) {
	if len(args) < 1 {
		return "", errors.New("file not specified")
	}

	path := strings.TrimSpace(args[0])
	if path == "" {
		return "", errors.New("file path cannot be empty or whitespace")
	}
	return path, nil
}
