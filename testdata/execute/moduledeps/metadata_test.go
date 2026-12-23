package moduledeps

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExplicitFileOverlayImports(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) string {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("go.mod", "module example.org/entry\n\ngo 1.26\n")
	main := write("main.go", "package main\nfunc main() { println(42) }\n")
	if err := os.Mkdir(filepath.Join(root, "helper"), 0o700); err != nil {
		t.Fatal(err)
	}
	write("helper/helper.go", "package helper\n")
	replacement := write("replacement.txt", "package main\nimport _ \"example.org/entry/helper\"\nfunc main() {}\n")
	contents, err := json.Marshal(map[string]map[string]string{"Replace": {main: replacement}})
	if err != nil {
		t.Fatal(err)
	}
	overlay := write("overlay.json", string(contents))
	t.Setenv("GOMLGO_GO", filepath.Join(runtime.GOROOT(), "bin/go"))
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOENV", write("goenv", "GOFLAGS=-overlay="+overlay+"\n"))
	run := func(path string) ([]byte, error) {
		cmd := exec.Command(os.Getenv("GOMLGO_TEST_CLI"), "run", path)
		cmd.Dir = root
		return cmd.CombinedOutput()
	}
	if out, err := run("./main.go"); err == nil || !strings.Contains(string(out), "non-standard import example.org/entry/helper") {
		t.Fatalf("explicit file overlay: %v\n%s", err, out)
	}
	if out, err := run("."); err != nil || string(out) != "42\n" {
		t.Fatalf("directory should ignore GOFLAGS: %v\n%s", err, out)
	}
}
