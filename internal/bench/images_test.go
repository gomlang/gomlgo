package bench

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkNativeImages(b *testing.B) {
	if os.Getenv("GOMLGO_BENCH_NATIVE") != "1" {
		b.Skip("set GOMLGO_BENCH_NATIVE=1 to measure native image compilation")
	}
	dir, err := os.MkdirTemp(filepath.Join("..", "..", "_artifact"), "native-images-")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			b.Error(err)
		}
	})
	cache, err := filepath.Abs(filepath.Join(dir, "cache"))
	if err != nil {
		b.Fatal(err)
	}
	b.Setenv("GOMLGO_NATIVE_CACHE", cache)
	binary := benchmarkBinary()
	type input struct {
		file        string
		out, stderr []byte
	}
	prepare := func(kind string) input {
		file := filepath.Join(dir, kind+".go")
		source := fmt.Sprintf("package main\nimport \"slices\"\nfunc main(){a:=slices.Clone([]%s{11,22,33});println(%q,a[1])}\n", kind, kind)
		if err := os.WriteFile(file, []byte(source), 0600); err != nil {
			b.Fatal(err)
		}
		out, stderr, _ := output(b, "bash", filepath.Join("..", "..", "toolchain", "go.sh"), "run", file)
		return input{file, out, stderr}
	}
	first, second := prepare("uint16"), prepare("uint32")
	stages := []struct {
		name      string
		program   input
		images    int
		wall, cpu time.Duration
	}{
		{name: "cold", program: first, images: 1},
		{name: "next", program: second, images: 2},
		{name: "hit", program: first, images: 2},
	}
	for b.Loop() {
		if err := os.RemoveAll(cache); err != nil {
			b.Fatal(err)
		}
		for i := range stages {
			stage := &stages[i]
			start := time.Now()
			out, stderr, state := output(b, binary, "run", stage.program.file)
			stage.wall += time.Since(start)
			stage.cpu += state.UserTime() + state.SystemTime()
			if !bytes.Equal(out, stage.program.out) || !bytes.Equal(stderr, stage.program.stderr) {
				b.Fatalf("%s output %q %q, want %q %q", stage.name, out, stderr, stage.program.out, stage.program.stderr)
			}
			images, err := filepath.Glob(filepath.Join(cache, "*", "complete"))
			if err != nil || len(images) != stage.images {
				b.Fatalf("%s images %v, want %d: %v", stage.name, images, stage.images, err)
			}
		}
	}
	scale := float64(b.N) * float64(time.Millisecond)
	for _, stage := range stages {
		b.ReportMetric(float64(stage.wall)/scale, stage.name+"-ms/op")
		b.ReportMetric(float64(stage.cpu)/scale, stage.name+"-cpu-ms/op")
	}
}
