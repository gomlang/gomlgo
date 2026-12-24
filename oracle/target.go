package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type targetImports struct {
	packages map[string]string
	compiler types.Importer
}

func (t targetImports) Import(path string) (*types.Package, error) {
	if canonical, ok := t.packages[path]; ok {
		path = canonical
	}
	return t.compiler.Import(path)
}

func exportDirs(ctx build.Context, dirs []string) (map[string]string, error) {
	args := []string{"list", "-export", "-f", "{{.Dir}}\t{{.Export}}"}
	cmd := exec.Command(filepath.Join(ctx.GOROOT, "bin", "go"), append(args, dirs...)...)
	cmd.Dir = ctx.GOROOT
	cgo := "0"
	if ctx.CgoEnabled {
		cgo = "1"
	}
	cmd.Env = append(cmd.Environ(), "GOOS="+ctx.GOOS, "GOARCH="+ctx.GOARCH,
		"CGO_ENABLED="+cgo, "GOROOT="+ctx.GOROOT, "GOFLAGS=", "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off")
	data, err := cmd.Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok && len(failure.Stderr) > 0 {
			return nil, fmt.Errorf("%s", strings.TrimSpace(string(failure.Stderr)))
		}
		return nil, err
	}
	exports := make(map[string]string, len(dirs))
	for line := range strings.Lines(string(data)) {
		dir, file, ok := strings.Cut(strings.TrimRight(line, "\r\n"), "\t")
		if ok && file != "" {
			exports[dir] = file
		}
	}
	return exports, nil
}

func targetPackage(ctx build.Context, path, dir string) (*build.Package, error) {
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
	return pkg, nil
}

func targetImporter(request typeCheckRequest, files []*ast.File, fset *token.FileSet) types.Importer {
	ctx := build.Default
	host := request.GOOS == ctx.GOOS && request.GOARCH == ctx.GOARCH
	ctx.GOOS = request.GOOS
	ctx.GOARCH = request.GOARCH
	if !host {
		ctx.CgoEnabled = request.Config.FakeImportC
	}
	dir := filepath.Dir(request.Files[0].Name)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(ctx.GOROOT, "src")
	}
	paths := map[string]string{}
	failures := map[string]error{}
	locations := map[string]string{}
	dirs := []string{}
	for _, file := range files {
		for _, spec := range file.Imports {
			if spec.Path == nil {
				continue
			}
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil || path == "unsafe" || path == "C" || paths[path] != "" {
				continue
			}
			pkg, err := targetPackage(ctx, path, dir)
			if err != nil {
				if host {
					return importer.ForCompiler(fset, runtime.Compiler, nil)
				}
				failures[path] = err
				continue
			}
			paths[path] = pkg.ImportPath
			if locations[pkg.ImportPath] == "" {
				dirs = append(dirs, pkg.Dir)
				locations[pkg.ImportPath] = pkg.Dir
			}
		}
	}
	if host && len(dirs) < 2 {
		return importer.ForCompiler(fset, runtime.Compiler, nil)
	}
	var exports map[string]string
	if len(dirs) > 0 {
		var err error
		exports, err = exportDirs(ctx, dirs)
		if host && (err != nil || len(exports) != len(dirs)) {
			return importer.ForCompiler(fset, runtime.Compiler, nil)
		}
	}
	lookup := func(path string) (io.ReadCloser, error) {
		if err := failures[path]; err != nil {
			return nil, err
		}
		dir, ok := locations[path]
		if !ok {
			return nil, fmt.Errorf("package %q is not in GOROOT", path)
		}
		file := exports[dir]
		if file == "" {
			single, err := exportDirs(ctx, []string{dir})
			if err != nil {
				return nil, fmt.Errorf("go list %s: %w", path, err)
			}
			file = single[dir]
			if file == "" {
				return nil, fmt.Errorf("go list %s: missing export data", path)
			}
		}
		return os.Open(file)
	}
	return targetImports{paths, importer.ForCompiler(fset, runtime.Compiler, lookup)}
}
