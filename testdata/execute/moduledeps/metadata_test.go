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
	write("replacement.txt", "package main\nfunc main() { println(37) }\n")
	if out, err := run("./main.go"); err != nil || string(out) != "37\n" {
		t.Fatalf("persisted source overlay: %v\n%s", err, out)
	}
	write("relative overlay.json", `{"Replace":{"./main.go":"./replacement.txt"}}`)
	t.Setenv("GOFLAGS", `-overlay=ignored.json '-tags=one two' "--overlay=relative overlay.json"`)
	if out, err := run("./main.go"); err != nil || string(out) != "37\n" {
		t.Fatalf("quoted source overlay: %v\n%s", err, out)
	}
	write("replacement.txt", "package main\nfunc main() { println(unknown) }\n")
	if out, err := run("./main.go"); err == nil || !strings.Contains(string(out), main+":") || !strings.Contains(string(out), "undefined: unknown") {
		t.Fatalf("source overlay diagnostic: %v\n%s", err, out)
	}
}

func TestImportFreeToolchainVersion(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":  "module example.org/entry\n\ngo 1.26\n",
		"main.go": "package main\nfunc main() { println(42) }\n",
		"old-go":  "#!/bin/sh\n[ \"$GOTOOLCHAIN\" = local ] && [ \"$1\" = env ] || exit 2\necho '{\"GOVERSION\":\"go1.25.9\"}'\n",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOMLGO_GO", filepath.Join(root, "old-go"))
	t.Setenv("GOTOOLCHAIN", "auto")
	for _, path := range []string{"./main.go", "."} {
		cmd := exec.Command(os.Getenv("GOMLGO_TEST_CLI"), "run", path)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "requires Go 1.26.x, found go1.25.9") {
			t.Fatalf("toolchain version for %s: %v\n%s", path, err, out)
		}
	}
}
