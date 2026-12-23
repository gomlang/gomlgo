package bench

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func output(b *testing.B, program string, args ...string) ([]byte, []byte) {
	b.Helper()
	cmd := exec.CommandContext(b.Context(), program, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		b.Fatalf("%v: %v\n%s%s", cmd.Args, err, stdout.Bytes(), stderr.Bytes())
	}
	return stdout.Bytes(), stderr.Bytes()
}

func BenchmarkRun(b *testing.B) {
	root := filepath.Join("..", "..")
	binary := os.Getenv("GOMLGO_BENCH_BINARY")
	if binary == "" {
		binary = filepath.Join(root, "_artifact", "gomlgo-build", "bin", "cmd", "gomlgo", "gomlgo")
	}
	files, err := filepath.Glob(filepath.Join("testdata", "*", "main.go"))
	if err != nil || len(files) == 0 {
		b.Fatalf("no benchmark inputs: %v", err)
	}
	for _, file := range files {
		b.Run(filepath.Base(filepath.Dir(file)), func(b *testing.B) {
			wantOut, wantErr := output(b, "bash", filepath.Join(root, "toolchain", "go.sh"), "run", file)
			for b.Loop() {
				gotOut, gotErr := output(b, binary, "run", "--max-steps", "-1", file)
				if !bytes.Equal(wantOut, gotOut) || !bytes.Equal(wantErr, gotErr) {
					b.Fatalf("got stdout %q stderr %q, want stdout %q stderr %q", gotOut, gotErr, wantOut, wantErr)
				}
			}
		})
	}
}
