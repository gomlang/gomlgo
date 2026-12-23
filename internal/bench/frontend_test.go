package bench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func benchmarkFrontendFile(b *testing.B, mode, file string, size int) {
	b.Helper()
	binary := benchmarkBinary()
	out, stderr, _ := output(b, binary, mode, file)
	if len(stderr) != 0 {
		b.Fatalf("unexpected diagnostics: %s", stderr)
	}
	if mode == "scan" {
		eof := fmt.Sprintf("EOF\t\t%d\t%d\tfalse\n", size, size)
		if !bytes.HasPrefix(out, []byte("package\tpackage\t0\t7\tfalse\n")) || !bytes.HasSuffix(out, []byte(eof)) {
			b.Fatal("incomplete token stream")
		}
	} else if !bytes.HasPrefix(out, []byte(`{"kind":"File",`)) || !json.Valid(out) {
		b.Fatal("invalid file AST")
	}
	b.SetBytes(int64(size))
	var cpu time.Duration
	for b.Loop() {
		cmd := exec.CommandContext(b.Context(), binary, mode, file)
		if err := cmd.Run(); err != nil {
			b.Fatal(err)
		}
		cpu += cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	}
	b.ReportMetric(float64(cpu.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

func BenchmarkFrontend(b *testing.B) {
	dir, err := os.MkdirTemp(filepath.Join("..", "..", "_artifact"), "frontend-")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			b.Error(err)
		}
	})
	for _, tc := range []struct {
		name   string
		source string
	}{
		{"Generated", "package p\nfunc F(x int) int {\n" + strings.Repeat("x = x + 17\n", 32768) + "return x\n}\n"},
		{"Unicode", "package p\nconst π = 3\nfunc 增加(值 int) int {\n" + strings.Repeat("值 += π\n", 32768) + "return 值\n}\n"},
		{"LongText", "package p\nconst X = \"" + strings.Repeat("こんにちは世界 😀 ", 65536) + "\"\n"},
		{"Deep", "package p\nvar X = 1" + strings.Repeat(" + 1", 4096) + "\n"},
	} {
		file := filepath.Join(dir, tc.name+".go")
		if err := os.WriteFile(file, []byte(tc.source), 0600); err != nil {
			b.Fatal(err)
		}
		for _, mode := range []string{"scan", "parse"} {
			b.Run(mode+"/"+tc.name, func(b *testing.B) {
				benchmarkFrontendFile(b, mode, file, len(tc.source))
			})
		}
	}
}
