package moduledeps

import "testing"

func TestEmbeddedFilesystemsAcrossPackages(t *testing.T) {
	f := newEmbedFixture(t)
	for _, pkg := range []string{"left", "right"} {
		f.write(pkg+"/entry.go", "package "+pkg+"\nimport \"embed\"\n"+
			"//go:embed config.json all:assets payload.go ignored_windows.s ignored_windows.syso\nvar Files embed.FS\n"+
			"var Snapshot,_=Files.ReadFile(\"config.json\")\nfunc init(){println(string(Snapshot))}\n")
		f.write(pkg+"/config.json", pkg)
		f.write(pkg+"/assets/你好", pkg+" space")
		f.write(pkg+"/assets/.raw", "\xff\x00\x80"+pkg)
		f.write(pkg+"/payload.go", "//go:build force_exposure\n\npackage "+pkg+"\nfunc init(){panic(\"executed embedded source\")}\n")
		f.write(pkg+"/ignored_windows.s", "not assembly "+pkg)
		f.write(pkg+"/ignored_windows.syso", "not object "+pkg)
	}
	main := "package main\nimport (\"embed\"; \"example.org/entry/left\"; \"example.org/entry/right\")\n" +
		"func dump(f embed.FS){\n" +
		"b,e:=f.ReadFile(\"config.json\");println(string(b),e==nil)\n" +
		"d,e:=f.ReadDir(\"assets\");println(len(d),e==nil);for _,item:=range d{println(item.Name())}\n" +
		"b,e=f.ReadFile(\"assets/.raw\");println(b[0],b[1],b[2],len(b),e==nil)\n" +
		"b,e=f.ReadFile(\"payload.go\");println(len(b),e==nil)\n" +
		"b,e=f.ReadFile(\"ignored_windows.s\");println(string(b),e==nil)\n" +
		"b,e=f.ReadFile(\"ignored_windows.syso\");println(string(b),e==nil)\n}\n" +
		"func main(){dump(left.Files);dump(right.Files)}\n"
	f.write("main.go", main)
	f.compare(".")
	f.write("right/config.json", "updated")
	f.compare(".")
	f.write("left/assets/new name", "")
	f.compare(".")
}

func TestEmbeddedFileAndDirectoryAcrossModules(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("go.mod", "module example.org/entry\n\ngo 1.26\nrequire example.org/resource v0.0.0\nreplace example.org/resource => ./resource\n")
	f.write("resource/go.mod", "module example.org/resource\n\ngo 1.26\n")
	f.write("resource/entry.go", "package resource\nimport \"embed\"\n//go:embed data\nvar Files embed.FS\n")
	f.write("resource/data/nested", "nested")
	f.write("data", "flat")
	f.write("main.go", "package main\nimport (\"embed\"; \"example.org/resource\")\n//go:embed data\nvar Files embed.FS\n"+
		"func main(){b,e:=Files.ReadFile(\"data\");println(string(b),e==nil);b,e=resource.Files.ReadFile(\"data/nested\");println(string(b),e==nil)}\n")
	f.reject("only supports imports from the entry module", ".")
	f.compare("--allow-deps", ".")
	f.write("resource/entry.go", "package resource\nimport \"embed\"\n//go:embed data go.mod\nvar Files embed.FS\n")
	f.reject("reserved or invalid path", "--allow-deps", ".")
}
