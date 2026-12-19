package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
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

func TestBuildInfoString(t *testing.T) {
	tests := []struct {
		name  string
		build BuildInfo
		want  string
	}{
		{"all known", BuildInfo{"v1.2.3", "abc123", "2026-01-01"}, "typecat v1.2.3 (commit abc123, built 2026-01-01)"},
		{"go install", BuildInfo{Version: "v1.2.3"}, "typecat v1.2.3"},
		{"commit only", BuildInfo{Version: "v1.2.3", Commit: "abc123"}, "typecat v1.2.3 (commit abc123)"},
		{"date only", BuildInfo{Version: "v1.2.3", Date: "2026-01-01"}, "typecat v1.2.3 (built 2026-01-01)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.build.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "-help", "--help"} {
		t.Run(arg, func(t *testing.T) {
			code, _, stderr := run(t, arg)
			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
			for _, want := range []string{"Usage: typecat", "-h, --help", "--version"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, want)
				}
			}
		})
	}
}

func TestRunUnknownFlag(t *testing.T) {
	code, _, _ := run(t, "--nope")
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no file", nil, "typecat: file not specified"},
		{"blank path", []string{"   "}, "typecat: file path cannot be empty or whitespace"},
		{"missing file", []string{filepath.Join(dir, "missing.txt")}, "typecat: file does not exist at"},
		{"directory", []string{dir}, "is a directory, not a file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := run(t, tt.args...)
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want it empty", stdout)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr, tt.want)
			}
		})
	}
}

// TestRunStatError covers os.Stat failing for a reason other than the file
// not existing. It used to cause a nil-pointer panic.
func TestRunStatError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a path through a regular file reports not-exist on Windows")
	}
	file := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(file, []byte("the dog\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Stat fails with ENOTDIR because in.txt is not a directory.
	code, stdout, stderr := run(t, filepath.Join(file, "child.txt"))
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want it empty", stdout)
	}
	if !strings.Contains(stderr, "typecat: cannot access file") {
		t.Errorf("stderr = %q, want it to report the access error", stderr)
	}
}

// TestRunPermissionDenied covers a file that exists but cannot be read.
func TestRunPermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions do not apply on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	dir := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "in.txt"), []byte("the dog\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	code, _, stderr := run(t, filepath.Join(dir, "in.txt"))
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "permission denied") {
		t.Errorf("stderr = %q, want it to mention permission denied", stderr)
	}
}
