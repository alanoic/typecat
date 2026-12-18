package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var testBuild = BuildInfo{Version: "v1.2.3", Commit: "abc123", Date: "2026-01-01"}

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut, testBuild)
	return code, out.String(), errOut.String()
}

func TestRunTransformsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(path, []byte("the dog\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := run(t, path)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if stdout != "TEH DOG\n" {
		t.Errorf("stdout = %q, want %q", stdout, "TEH DOG\n")
	}
}

func TestRunVersion(t *testing.T) {
	code, stdout, _ := run(t, "--version")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	want := "typecat v1.2.3 (commit abc123, built 2026-01-01)\n"
	if stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
}

func TestRunHelp(t *testing.T) {
	code, _, stderr := run(t, "-h")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr, "Usage: typecat") {
		t.Errorf("stderr = %q, want usage text", stderr)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	code, _, _ := run(t, "--nope")
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

// The cases below pin down the current error behaviour (message on stdout,
// exit code 0). They are expected to change when error handling is fixed.
func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no file", nil, "File not specified"},
		{"blank path", []string{"   "}, "File path cannot be empty or whitespace"},
		{"missing file", []string{filepath.Join(dir, "missing.txt")}, "File does not exist at"},
		{"directory", []string{dir}, "is a directory, not a file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, _ := run(t, tt.args...)
			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
			if !strings.Contains(stdout, tt.want) {
				t.Errorf("stdout = %q, want it to contain %q", stdout, tt.want)
			}
		})
	}
}
