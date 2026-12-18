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

// BuildInfo describes the build of the running binary.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

func (b BuildInfo) String() string {
	return fmt.Sprintf("typecat %s (commit %s, built %s)", b.Version, b.Commit, b.Date)
}

// Run executes typecat with args (excluding the program name) and
// returns the process exit code. Output goes to stdout; errors go to
// stderr with exit code 1 (or 2 for invalid flags).
func Run(args []string, stdout, stderr io.Writer, build BuildInfo) int {
	fs := flag.NewFlagSet("typecat", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "print version information and exit")
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "Usage: typecat [options] <path-to-file>\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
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
