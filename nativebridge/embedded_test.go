package nativebridge

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestEmbeddedFileMatching(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"a", "a", true},
		{"a", "a/x/y", true},
		{"a", "other/a", false},
		{"a", "a/.x/y", false},
		{"a", "a/x/_y", false},
		{"a/.x", "a/.x/y", true},
		{"a/*", "a/.x/y", true},
		{"a/*", "a/.x/_y", false},
		{"all:a", "a/.x/_y", true},
		{"a/*/x", "a/b/x/z", true},
		{"a/[a-z]?.txt", "a/b界.txt", true},
		{"a/[a-z]?.txt", "a/5c.txt", false},
		{"a/*", "other/x", false},
		{"a/[", "a/[", false},
	} {
		if got := MatchEmbeddedFile(tc.pattern, tc.name); got != tc.want {
			t.Fatalf("match %q with %q = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}

func TestReadEmbeddedFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "files"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"files/raw": "\xff\x00\x80", "empty": ""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if content, err := ReadEmbeddedFile(dir, name); err != "" || content != text {
			t.Fatalf("read %s = %q, %q", name, content, err)
		}
	}
	for name, target := range map[string]string{"link": "files/raw", "folder": "files", "escape": t.TempDir()} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "files", "missing", "link", "folder/raw", "escape/file", "pipe", "files/../empty", "../empty", filepath.Join(dir, "empty")} {
		if content, err := ReadEmbeddedFile(dir, name); err == "" || content != "" {
			t.Fatalf("unexpected read %q = %q, %q", name, content, err)
		}
	}
}
