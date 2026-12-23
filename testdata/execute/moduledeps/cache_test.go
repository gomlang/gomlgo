package moduledeps

import (
	"archive/zip"
	"bytes"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCachedModule(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	proxy := filepath.Join(root, "proxy")
	versions := filepath.Join(proxy, "example.org/shared/@v")
	cache := filepath.Join(root, "cache")
	for _, dir := range []string{app, versions} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(name, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	for _, name := range []string{"go.mod", "shared.go"} {
		data, err := os.ReadFile(filepath.Join("shared", name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "go.mod" {
			write(filepath.Join(versions, "v1.0.0.mod"), data)
		}
		file, err := z.Create("example.org/shared@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(versions, "v1.0.0.zip"), archive.Bytes())
	write(filepath.Join(versions, "v1.0.0.info"), []byte(`{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`))
	write(filepath.Join(app, "go.mod"), []byte("module example.org/app\n\ngo 1.26\nrequire example.org/shared v1.0.0\n"))
	write(filepath.Join(app, "main.go"), []byte("package main\nimport \"example.org/shared\"\nfunc main() { println(shared.Events) }\n"))

	t.Setenv("GOMODCACHE", cache)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", (&url.URL{Scheme: "file", Path: proxy}).String())
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOSUMDB", "off")
	goBinary := filepath.Join(runtime.GOROOT(), "bin/go")
	t.Setenv("GOMLGO_GO", goBinary)
	seed := exec.Command(goBinary, "mod", "download", "-modcacherw", "example.org/shared")
	seed.Dir = app
	if out, err := seed.CombinedOutput(); err != nil {
		t.Fatalf("seed module cache: %v\n%s", err, out)
	}
	run := func() *exec.Cmd {
		return exec.Command(os.Getenv("GOMLGO_TEST_CLI"), "run", "--allow-deps", app)
	}
	t.Setenv("GOFLAGS", "-modfile=ignored.mod")
	t.Setenv("GOMODCACHE", filepath.Join(root, "empty"))
	if out, err := run().CombinedOutput(); err == nil || !strings.Contains(string(out), "GOPROXY=off") {
		t.Fatalf("empty cache: %v\n%s", err, out)
	}
	t.Setenv("GOMODCACHE", cache)
	if out, err := run().CombinedOutput(); err != nil || string(out) != "shared;\n" {
		t.Fatalf("cached dependency: %v\n%s", err, out)
	}
	work := filepath.Join(root, "go.work")
	write(work, []byte("go 1.26\n\nuse ./app\n"))
	t.Setenv("GOWORK", work)
	if err := os.Remove(filepath.Join(app, "go.sum")); err != nil {
		t.Fatal(err)
	}
	if out, err := run().CombinedOutput(); err == nil || !strings.Contains(string(out), "workspace checksum") {
		t.Fatalf("missing workspace checksum: %v\n%s", err, out)
	}
	if _, err := os.Stat(work + ".sum"); !os.IsNotExist(err) {
		t.Fatalf("unexpected workspace checksum file: %v", err)
	}
}
