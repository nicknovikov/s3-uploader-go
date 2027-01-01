// These tests cover command-line validation and file checks.
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRequiresFlags(t *testing.T) {
	_, err := Parse([]string{"--bucket", "b"})
	if err == nil || !strings.Contains(err.Error(), "--file") {
		t.Fatalf("expected missing --file error, got %v", err)
	}
}

func TestParseRejectsMissingFile(t *testing.T) {
	args := []string{"--file", filepath.Join(t.TempDir(), "missing"), "--bucket", "b", "--key", "k", "--endpoint", "https://s3.example.test", "--region", "r", "--access-key", "a", "--secret-key", "s"}
	_, err := Parse(args)
	if err == nil || !strings.Contains(err.Error(), "cannot read --file") {
		t.Fatalf("expected file error, got %v", err)
	}
}

func TestParseAcceptsValidArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--file", path, "--bucket", "b", "--key", "k", "--endpoint", "https://s3.example.test", "--region", "r", "--access-key", "a", "--secret-key", "s", "--path-style"}
	options, err := Parse(args)
	if err != nil {
		t.Fatal(err)
	}
	if !options.PathStyle || options.File != path {
		t.Fatalf("unexpected parsed options: %#v", options)
	}
}
