package main

import (
	"encoding/json"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestTargetImportsAlternateBetweenPlatforms(t *testing.T) {
	for _, target := range []struct{ os, arch string }{{"windows", "386"}, {"linux", "arm64"}, {"linux", "amd64"}, {"windows", "386"}} {
		request := typeCheckRequest{
			PackagePath: "example/p", GoVersion: "go1.26", GOOS: target.os, GOARCH: target.arch,
			Files: []typeCheckFileInput{{Name: "p.go", Source: `package p
import (
 "internal/goarch"
 "internal/goos"
)
const Target = goos.GOOS + "/" + goarch.GOARCH
`}},
			Config: typeCheckConfigInput{EnableAlias: true},
		}
		data, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		result := typeCheckPackage(data)
		want := strconv.Quote(target.os + "/" + target.arch)
		if !result.OK || len(result.PackageScope) != 1 || result.PackageScope[0].Value == nil || result.PackageScope[0].Value.Exact != want {
			t.Fatalf("target %s: scope %+v diagnostics %+v", want, result.PackageScope, result.Diagnostics)
		}
	}
}

func TestBatchTargetImporter(t *testing.T) {
	const source = `package p
import "internal/goos"
import "internal/goarch"
import "unsafe"`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", source, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	ctx := build.Default
	request := typeCheckRequest{GOOS: ctx.GOOS, GOARCH: ctx.GOARCH, Files: []typeCheckFileInput{{Name: "p.go", Source: source}}}
	imports, ok := targetImporter(request, []*ast.File{file, file}, token.NewFileSet()).(targetImports)
	if !ok || len(imports.packages) != 2 {
		t.Fatalf("expected two batched packages, got %v", imports.packages)
	}
	for _, path := range []string{"internal/goos", "internal/goarch", "unsafe"} {
		first, err := imports.Import(path)
		if err != nil {
			t.Fatal(err)
		}
		second, err := imports.Import(path)
		if err != nil || first != second || first.Path() != path {
			t.Fatalf("import %q: %v %v %v", path, first, second, err)
		}
	}
}

func TestTargetImportFailuresAreIsolated(t *testing.T) {
	for _, missing := range []string{"./absent", "syscall/js", "internal/nonexistentgomlgo"} {
		source := `package p
import "internal/goos"
import "internal/goarch"
import _ "` + missing + `"
const Target = goos.GOOS + "/" + goarch.GOARCH`
		request := typeCheckRequest{PackagePath: "example/p", GoVersion: "go1.26", GOOS: "windows", GOARCH: "386", Files: []typeCheckFileInput{{Name: "p.go", Source: source}}, Config: typeCheckConfigInput{EnableAlias: true}}
		if build.Default.GOOS == request.GOOS && build.Default.GOARCH == request.GOARCH {
			request.GOOS = "linux"
		}
		result := typeCheckPackage(encodedValue(t, request))
		want := strconv.Quote(request.GOOS + "/386")
		if result.OK || len(result.Diagnostics) != 1 || !strings.Contains(result.Diagnostics[0].Message, missing) || len(result.PackageScope) != 1 || result.PackageScope[0].Value == nil || result.PackageScope[0].Value.Exact != want {
			t.Fatalf("target %s: scope %+v diagnostics %+v", want, result.PackageScope, result.Diagnostics)
		}
	}
}

func TestTargetImportUsesHostDiagnosticsForMissingPackage(t *testing.T) {
	const missing = "internal/nonexistentgomlgo"
	source := `package p
import "internal/goos"
import "internal/goarch"
import _ "` + missing + `"`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", source, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	request := typeCheckRequest{GOOS: build.Default.GOOS, GOARCH: build.Default.GOARCH, Files: []typeCheckFileInput{{Name: "p.go", Source: source}}}
	_, got := targetImporter(request, []*ast.File{file}, token.NewFileSet()).Import(missing)
	_, want := importer.ForCompiler(token.NewFileSet(), runtime.Compiler, nil).Import(missing)
	if got == nil || want == nil || got.Error() != want.Error() {
		t.Fatalf("got %v, want %v", got, want)
	}
}
