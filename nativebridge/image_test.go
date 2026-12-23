package nativebridge

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestImageBuildLockWorker(t *testing.T) {
	root := os.Getenv("GOMLGO_TEST_IMAGE_LOCK_ROOT")
	if root == "" {
		return
	}
	for range 20 {
		lock, message := LockImageBuild(filepath.Join(root, "image.lock"))
		if message != "" {
			t.Fatal(message)
		}
		func() {
			defer UnlockImageBuild(lock)
			file := filepath.Join(root, "counter")
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			count, err := strconv.Atoi(string(data))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(strconv.Itoa(count+1)), 0o600); err != nil {
				t.Fatal(err)
			}
		}()
	}
}

func TestImageBuildLockSerializesProcesses(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "counter")
	if err := os.WriteFile(file, []byte("0"), 0o600); err != nil {
		t.Fatal(err)
	}
	workers := make([]*exec.Cmd, 4)
	for index := range workers {
		worker := exec.Command(os.Args[0], "-test.run=^TestImageBuildLockWorker$")
		worker.Env = append(os.Environ(), "GOMLGO_TEST_IMAGE_LOCK_ROOT="+root)
		worker.Stdout = os.Stdout
		worker.Stderr = os.Stderr
		if err := worker.Start(); err != nil {
			t.Fatal(err)
		}
		workers[index] = worker
	}
	for _, worker := range workers {
		if err := worker.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "80" {
		t.Fatalf("counter = %s, want 80", data)
	}
}

func TestImageBuildLockReportsOpenFailure(t *testing.T) {
	lock, message := LockImageBuild(filepath.Join(t.TempDir(), "missing", "image.lock"))
	if lock >= 0 || message == "" {
		t.Fatalf("lock = %v, error = %q", lock, message)
	}
}

func TestImageCacheFieldsHash(t *testing.T) {
	for _, fields := range [][]string{
		nil,
		{""},
		{"abc", "d"},
		{"a", "bcd"},
		{"0:", "中:日", "\x00", ""},
		{strings.Repeat("x", (32<<10)-1), strings.Repeat("y", 32<<10), strings.Repeat("z", (32<<10)+1)},
	} {
		var original strings.Builder
		for _, field := range fields {
			fmt.Fprintf(&original, "%d:%s", len(field), field)
		}
		want := fmt.Sprintf("%x", sha256.Sum256([]byte(original.String())))
		if got := ImageCacheFieldsHash(fields); got != want {
			t.Fatalf("cache digest %s, want %s", got, want)
		}
	}
}

func TestImageSourceText(t *testing.T) {
	for _, source := range []string{"", "package main\n", "A\x00一🙂", "\xff", "\xe2\x82", "\xc0\xaf"} {
		data := []byte(source)
		value, valid := ImageSourceText(data)
		clear(data)
		if valid != (strings.ToValidUTF8(source, "") == source) || valid && value != source {
			t.Fatalf("unexpected source conversion %q, %t", value, valid)
		}
	}
}

func BenchmarkImageCacheFieldsHash(b *testing.B) {
	source := strings.Repeat("package main\n", 1<<20)
	fields := []string{"1", "main.go", source}
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	for b.Loop() {
		if len(ImageCacheFieldsHash(fields)) != 64 {
			b.Fatal("invalid source hash")
		}
	}
}
