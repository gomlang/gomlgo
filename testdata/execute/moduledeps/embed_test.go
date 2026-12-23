package moduledeps

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type embedFixture struct {
	t                *testing.T
	dir, cli, goTool string
}

func newEmbedFixture(t *testing.T) embedFixture {
	t.Helper()
	root, err := filepath.Abs("../../../_artifact")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "embed-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	f := embedFixture{t, dir, os.Getenv("GOMLGO_TEST_CLI"), filepath.Join(runtime.GOROOT(), "bin/go")}
	t.Setenv("GOMLGO_GO", f.goTool)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOENV", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("CGO_ENABLED", "0")
	f.write("go.mod", "module example.org/entry\n\ngo 1.26\n")
	return f
}

func (f embedFixture) write(name, data string) {
	f.t.Helper()
	path := filepath.Join(f.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f embedFixture) run(binary string, args ...string) (string, error) {
	cmd := exec.Command(binary, append([]string{"run"}, args...)...)
	cmd.Dir = f.dir
	result, err := cmd.CombinedOutput()
	return string(result), err
}

func (f embedFixture) compare(args ...string) {
	f.t.Helper()
	goArgs := args
	if args[0] == "--allow-deps" {
		goArgs = goArgs[1:]
	}
	want, err := f.run(f.goTool, append([]string{"-mod=readonly"}, goArgs...)...)
	if err != nil {
		f.t.Fatalf("go run %v: %v\n%s", args, err, want)
	}
	got, err := f.run(f.cli, args...)
	if err != nil || got != want {
		f.t.Fatalf("gomlgo run %v: %v\ngot %q\nwant %q", args, err, got, want)
	}
}

func (f embedFixture) reject(message string, args ...string) {
	f.t.Helper()
	got, err := f.run(f.cli, args...)
	if err == nil || !strings.Contains(got, message) {
		f.t.Fatalf("gomlgo run %v: %v\ngot %q\nwant error containing %q", args, err, got, message)
	}
}

func TestEmbeddedVariables(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("file 2.txt", "hello")
	f.write("data/raw.bin", "\xff\x00a\x80")
	f.write("data/.hidden", "hidden")
	f.write("zero", "")
	f.write("entry.go", "package main\nimport _ \"embed\"\n"+
		"type Text string\ntype Char uint8\ntype Buffer []Char\n"+
		"var Snapshot = Data[0]\n"+
		"var (\n//go:embed data\nData Buffer\n//go:embed data/.hidden\nSecret Text\n)\n"+
		"//go:embed data/r*.bin data/[a-z]aw.bin\n//go:embed data/raw.bin\nvar Other []byte\n"+
		"//go:embed `file 2.txt`\nvar Name Text\n"+
		"//go:embed \"file\\x202.txt\"\nvar Label string\n"+
		"//go:embed zero\nvar Empty []byte\n"+
		"func init(){println(Name, Label, Secret, Snapshot);Data[0]=1}\n")
	f.write("main.go", "package main\nimport _ \"embed\"\n//go:embed data/raw.bin\nvar TextBytes string\n"+
		"func main(){println(len(Data),cap(Data),Data[0],Data[1],Data[2],Data[3],Other[0],TextBytes[0],Empty==nil,cap(Empty))}\n")
	f.write("excluded.go", "//go:build missing\n\npackage main\nimport _ \"embed\"\n//go:embed missing\nvar Missing string\n")
	f.compare(".")
	f.compare("main.go", "entry.go")
	f.reject("no matching files", "--tags", "missing", ".")
}

func TestEmbeddedModulesAndLanguageVersion(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("go.mod", "module example.org/entry\n\ngo 1.26\nrequire example.org/resources v0.0.0\nreplace example.org/resources => ./resources\n")
	f.write("main.go", "package main\nimport \"example.org/resources\"\nfunc main(){ println(resources.Value,resources.Snapshot) }\n")
	f.write("resources/go.mod", "module example.org/resources\n\ngo 1.16\n")
	f.write("resources/source.go", "package resources\nimport _ \"embed\"\n//go:embed name\nvar Value string\nvar Snapshot = Value\nfunc init(){Value+=\"!\"}\n")
	f.write("resources/name", "one")
	f.reject("only supports imports from the entry module", ".")
	f.compare("--allow-deps", ".")
	f.write("resources/name", "two")
	f.write("go.work", "go 1.26\nuse (\n.\n./resources\n)\n")
	f.t.Setenv("GOWORK", filepath.Join(f.dir, "go.work"))
	f.compare("--allow-deps", ".")
	f.t.Setenv("GOWORK", "off")
	f.write("resources/go.mod", "module example.org/resources\n\ngo 1.15\n")
	f.reject("requires go1.16", "--allow-deps", ".")
	f.write("go.mod", "module example.org/entry\n\ngo 1.15\n")
	f.write("main.go", "//go:build go1.26\n\npackage main\nimport _ \"embed\"\n//go:embed resources.txt\nvar Value string\nfunc main(){println(Value)}\n")
	f.write("resources.txt", "embedded")
	f.reject("requires go1.16", ".")
	f.compare("main.go")
}

func TestEmbeddedOverlays(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("main.go", "package main\nfunc main(){println(42)}\n")
	f.write("replace.src", "package main\nimport _ \"embed\"\n//go:embed virtual.txt\nvar x string\nfunc main(){println(x)}\n")
	f.write("asset", "current")
	f.write("overlay.json", `{"Replace":{"main.go":"replace.src","virtual.txt":"asset"}}`)
	t.Setenv("GOFLAGS", "-overlay=overlay.json")
	f.compare("main.go")
	if out, err := f.run(f.cli, "."); err != nil || out != "42\n" {
		t.Fatalf("directory overlay: %v\n%s", err, out)
	}
	f.write("overlay.json", `{"Replace":{"main.go":"replace.src","virtual.txt":"../../README.md"}}`)
	f.reject("outside package directory", "main.go")
}

func TestInvalidEmbeddedDeclarations(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("data/x", "x")
	f.write("data/.extra", "hidden")
	for _, tc := range []struct{ source, message string }{
		{"//go:embed data/x\nvar x string", "requires import \"embed\""},
		{"import _ \"embed\"\n//go:embed data/x\nvar x,y string", "multiple vars"},
		{"import _ \"embed\"\n//go:embed data/x\nvar x = 1", "with initializer"},
		{"import _ \"embed\"\n//go:embed data/x\nvar x int", "cannot apply to var of type int"},
		{"import _ \"embed\"\n//go:embed all:data\nvar x string", "multiple files"},
		{"import _ \"embed\"\n//go:embed data/x\nvar (x string)", "misplaced go:embed"},
		{"import _ \"embed\"\nfunc f(){\n//go:embed data/x\nvar x []byte;println(x)\n}", "inside func"},
		{"import _ \"embed\"\n//go:embed ../x\nvar x string", "invalid pattern"},
	} {
		f.write("main.go", "package main\n"+tc.source+"\nfunc main(){}\n")
		f.reject(tc.message, ".")
	}
	f.write("main.go", "package main\nvar s = `\n//go:embed data/x\n`\nfunc main(){println(s)}\n")
	f.compare(".")
}

func TestEmbeddedFilesystem(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("assets/current.txt", "one")
	f.write("assets/copy file", "space")
	f.write("assets/nested/raw.bin", "\xff\x00\x80")
	f.write("assets/.hidden", "hidden")
	f.write("assets/a[b].txt", "brackets")
	f.write("main.go", "package main\nimport (\"embed\"; \"io/fs\")\ntype Files = embed.FS\n"+
		"//go:embed assets\nvar Public Files\n"+
		"//go:embed all:assets\nvar Whole embed.FS\n"+
		"var Snapshot,_ = Public.ReadFile(\"assets/current.txt\")\n"+
		"func init(){ println(string(Snapshot)) }\n"+
		"func main(){\n"+
		"b,e:=Public.ReadFile(\"assets/nested/raw.bin\"); println(b[0],b[1],b[2],e==nil); b[0]=0\n"+
		"b,e=Whole.ReadFile(\"assets/nested/raw.bin\");println(b[0],e==nil)\n"+
		"_,e=Public.ReadFile(\"assets/.hidden\");println(e!=nil)\n"+
		"d,e:=Public.ReadDir(\"assets\");println(len(d),e==nil);for _,v:=range d{ println(v.Name(),v.IsDir()) }\n"+
		"f,e:=Whole.Open(\"assets/.hidden\");println(e==nil);if e==nil{i,err:=f.Stat();println(i.Name(),i.Size(),err==nil);f.Close()}\n"+
		"names,e:=fs.Glob(Whole,\"assets/*\");println(e==nil);for _,name:=range names{println(name)}\n"+
		"}\n")
	f.compare(".")
	f.write("assets/current.txt", "two")
	f.compare(".")
	if err := os.Rename(filepath.Join(f.dir, "assets/copy file"), filepath.Join(f.dir, "assets/new name")); err != nil {
		t.Fatal(err)
	}
	f.compare(".")
}

func TestEmbeddedSourceFilesAreData(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("payload.go", "package main\nfunc init(){panic(\"executed embedded source\")}\n")
	f.write("asset.s", "not assembly")
	f.write("main.go", "package main\nimport \"embed\"\n//go:embed payload.go asset.s\nvar Files embed.FS\nfunc main(){b,e:=Files.ReadFile(\"payload.go\");println(string(b),e==nil)}\n")
	f.compare("main.go")
	f.write("main.go", "package main\nimport \"embed\"\n//go:embed go.mod\nvar Files embed.FS\nfunc main(){}\n")
	f.reject("reserved or invalid path", "main.go")
}

func TestEmbeddedScalarWithCatalogCall(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("data", "hello")
	f.write("main.go", "package main\nimport (_ \"embed\"; \"fmt\")\n//go:embed data\nvar text string\nfunc main(){fmt.Println(text)}\n")
	t.Setenv("GOMLGO_IMAGE_SOURCE", filepath.Join(f.dir, "absent.go"))
	f.compare(".")
	f.compare("main.go")
}

func TestVirtualSourceFiles(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("main.src", "package main\nfunc main(){println(helper())}\n")
	f.write("helper.src", "package main\nfunc helper()string{return \"from overlay\"}\n")
	f.write("disk.go", "package main\nfunc helper()string{return \"from disk\"}\n")
	f.write("sub/disk.go", "package main\nfunc main(){println(\"disk target\")}\n")
	if err := os.Symlink("sub/disk.go", filepath.Join(f.dir, "alias.go")); err != nil {
		t.Fatal(err)
	}
	f.write("overlay.json", `{"Replace":{"virtual.go":"main.src","helper.go":"helper.src","alias.go":"main.src"}}`)
	t.Setenv("GOFLAGS", "-overlay=overlay.json")
	f.compare("virtual.go", "helper.go")
	f.compare("helper.go", "./virtual.go")
	f.compare("virtual.go", "disk.go")
	f.compare("disk.go", "virtual.go")
	f.compare("alias.go", "helper.go")
	f.reject("duplicate Go source file", "virtual.go", "./virtual.go")
	f.reject("same directory", "virtual.go", "sub/disk.go")
	f.write("main.src", "package main\nfunc main(){println(missing)}\n")
	f.reject(filepath.Join(f.dir, "virtual.go")+":33:33: undefined: missing", "virtual.go")
	f.write("sub/disk.go", "package sub\nconst Number=42\n")
	f.write("main.src", "package main\nimport \"example.org/entry/sub\"\nfunc main(){println(sub.Number)}\n")
	f.reject("does not support non-standard import", "virtual.go")
}

func TestVirtualSourcesWithEmbeddedFilesystem(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("sub/data", "payload")
	f.write("sub/entry.src", "package main\nimport \"embed\"\n//go:embed file.txt\nvar Files embed.FS\n"+
		"func main(){b,e:=Files.ReadFile(\"file.txt\");println(string(b),e==nil)}\n")
	f.write("overlay.json", `{"Replace":{"sub/virtual.go":"sub/entry.src","sub/file.txt":"sub/data"}}`)
	t.Setenv("GOFLAGS", "-overlay=overlay.json")
	f.compare("sub/virtual.go")
	f.write("sub/data", "modified")
	f.compare(filepath.Join(f.dir, "sub", "virtual.go"))
	f.write("overlay.json", `{"Replace":{"sub/virtual.go":"sub/entry.src","sub/file.txt":"go.mod"}}`)
	f.reject("outside package directory", "sub/virtual.go")
}
