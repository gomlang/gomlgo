package bench

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func output(b *testing.B, program string, args ...string) ([]byte, []byte, *os.ProcessState) {
	b.Helper()
	cmd := exec.CommandContext(b.Context(), program, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		b.Fatalf("%v: %v\n%s%s", cmd.Args, err, stdout.Bytes(), stderr.Bytes())
	}
	return stdout.Bytes(), stderr.Bytes(), cmd.ProcessState
}

func benchmarkBinary() string {
	if binary := os.Getenv("GOMLGO_BENCH_BINARY"); binary != "" {
		return binary
	}
	return filepath.Join("..", "..", "_artifact", "gomlgo-build", "bin", "cmd", "gomlgo", "gomlgo")
}

func benchmarkFile(b *testing.B, file string) {
	b.Helper()
	binary := benchmarkBinary()
	wantOut, wantErr, _ := output(b, "bash", filepath.Join("..", "..", "toolchain", "go.sh"), "run", file)
	for b.Loop() {
		gotOut, gotErr, _ := output(b, binary, "run", "--max-steps", "-1", file)
		if !bytes.Equal(wantOut, gotOut) || !bytes.Equal(wantErr, gotErr) {
			b.Fatalf("got stdout %q stderr %q, want stdout %q stderr %q", gotOut, gotErr, wantOut, wantErr)
		}
	}
}

func BenchmarkRun(b *testing.B) {
	files, err := filepath.Glob(filepath.Join("testdata", "*", "main.go"))
	if err != nil || len(files) == 0 {
		b.Fatalf("no benchmark inputs: %v", err)
	}
	for _, file := range files {
		b.Run(filepath.Base(filepath.Dir(file)), func(b *testing.B) {
			benchmarkFile(b, file)
		})
	}
}

func BenchmarkLongFunction(b *testing.B) {
	dir, err := os.MkdirTemp(filepath.Join("..", "..", "_artifact"), "long-function-")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			b.Error(err)
		}
	})
	for _, n := range []int{500, 2000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			file := filepath.Join(dir, "main.go")
			source := "package main\nfunc main() {\nx:=0\nfor range 1 {\n" + strings.Repeat("x++\n", n) + "}\nprintln(x)\n}\n"
			if err := os.WriteFile(file, []byte(source), 0600); err != nil {
				b.Fatal(err)
			}
			benchmarkFile(b, file)
		})
	}
}
