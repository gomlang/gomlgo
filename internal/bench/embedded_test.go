package bench

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkEmbeddedGlobals(b *testing.B) {
	for _, tc := range []struct {
		name, kind             string
		files, variables, size int
	}{
		{"string", "string", 1, 1, 1 << 20},
		{"shared_bytes", "[]byte", 1, 8, 1 << 20},
		{"many_files", "string", 256, 256, 16},
	} {
		b.Run(tc.name, func(b *testing.B) {
			dir, err := os.MkdirTemp(filepath.Join("..", "..", "_artifact"), "embedded-")
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() {
				if err := os.RemoveAll(dir); err != nil {
					b.Error(err)
				}
			})
			data := bytes.Repeat([]byte{0, 255, 128, 42}, tc.size/4)
			for i := range tc.files {
				data[0] = byte(i)
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%d", i)), data, 0600); err != nil {
					b.Fatal(err)
				}
			}
			var source strings.Builder
			source.WriteString("package main\nimport _ \"embed\"\n")
			for i := range tc.variables {
				fmt.Fprintf(&source, "//go:embed file%d\nvar v%d %s\n", i%tc.files, i, tc.kind)
			}
			source.WriteString("func main(){\n")
			if tc.kind == "[]byte" {
				source.WriteString("v0[0]=42\n")
			}
			fmt.Fprintf(&source, "println(len(v0), v0[0], v%d[0])\n}\n", tc.variables-1)
			file := filepath.Join(dir, "main.go")
			if err := os.WriteFile(file, []byte(source.String()), 0600); err != nil {
				b.Fatal(err)
			}
			benchmarkFile(b, file)
		})
	}
}
