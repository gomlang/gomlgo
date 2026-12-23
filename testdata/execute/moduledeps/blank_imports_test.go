package moduledeps

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBlankNativeImportRegistersDecoder(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("main.go", "package main\nimport (\"image\"; _ \"image/png\"; \"strings\")\n"+
		"func main(){ _,name,err:=image.DecodeConfig(strings.NewReader(\"\\x89PNG\\r\\n\\x1a\\n\")); println(name,err!=nil) }\n")
	f.compare(".")
}

func TestBlankImportAcrossPackages(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("main.go", "package main\nimport (_ \"fmt\"; _ \"example.org/entry/local\")\nfunc main(){println(42)}\n")
	f.write("local/entry.go", "package local\nimport \"fmt\"\nfunc init(){fmt.Println(21)}\n")
	f.compare(".")
	f.write("local/entry.go", "package local\nimport _ \"fmt\"\nfunc init(){println(missing)}\n")
	f.reject("undefined: missing", ".")
}

func TestBlankImportWithInvalidStandardOverlay(t *testing.T) {
	f := newEmbedFixture(t)
	f.write("main.go", "package main\nimport _ \"fmt\"\nfunc main(){}\n")
	f.write("bad.src", "package fmt\nvar Broken =\n")
	source := filepath.Join(runtime.GOROOT(), "src", "fmt", "print.go")
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {source: "bad.src"}})
	if err != nil {
		t.Fatal(err)
	}
	f.write("overlay.json", string(overlay))
	t.Setenv("GOFLAGS", "-overlay=overlay.json")
	f.reject("expected operand", "main.go")
}
