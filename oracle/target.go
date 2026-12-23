package main

import (
	"fmt"
	"go/build"
	"go/importer"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func targetLookup(request typeCheckRequest) importer.Lookup {
	ctx := build.Default
	if request.GOOS == ctx.GOOS && request.GOARCH == ctx.GOARCH {
		return nil
	}
	ctx.GOOS = request.GOOS
	ctx.GOARCH = request.GOARCH
	ctx.CgoEnabled = request.Config.FakeImportC
	root := runtime.GOROOT()
	dir := filepath.Dir(request.Files[0].Name)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, "src")
	}
	return func(path string) (io.ReadCloser, error) {
		if !filepath.IsLocal(path) || build.IsLocalImport(path) || strings.Contains(path, "...") {
			return nil, fmt.Errorf("invalid target import %q", path)
		}
		pkg, err := ctx.Import(path, dir, build.FindOnly|build.AllowBinary)
		if err != nil {
			return nil, err
		}
		if !pkg.Goroot {
			return nil, fmt.Errorf("package %q is not in GOROOT", path)
		}
		cmd := exec.Command(filepath.Join(root, "bin", "go"), "list", "-export", "-f", "{{.Export}}", pkg.Dir)
		cmd.Dir = root
		cgo := "0"
		if ctx.CgoEnabled {
			cgo = "1"
		}
		cmd.Env = append(cmd.Environ(), "GOOS="+ctx.GOOS, "GOARCH="+ctx.GOARCH, "CGO_ENABLED="+cgo, "GOROOT="+root, "GOFLAGS=", "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off")
		data, err := cmd.Output()
		if err != nil {
			if failure, ok := err.(*exec.ExitError); ok && len(failure.Stderr) > 0 {
				return nil, fmt.Errorf("go list %s: %s", path, strings.TrimSpace(string(failure.Stderr)))
			}
			return nil, err
		}
		return os.Open(strings.TrimSpace(string(data)))
	}
}
