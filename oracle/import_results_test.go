package main

import (
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestSourceResultNames(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", "package p\nfunc F() (int, error)\nfunc G[T any]() (rv1, _ T,\n_ error)\n", parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		line, index int
		name        string
		found       bool
	}{
		{2, 0, "", true}, {2, 1, "", true}, {2, 2, "", false}, {3, 0, "", false},
		{3, 1, "_", true}, {3, 2, "", false}, {4, 2, "_", true}, {5, 0, "", false},
	} {
		name, found := sourceResultName(file, fset, test.line, test.index)
		if name != test.name || found != test.found {
			t.Errorf("line %d result %d returned %q, %t", test.line, test.index, name, found)
		}
	}
}

func TestImportedSignatureResultText(t *testing.T) {
	pkg := types.NewPackage("example.org/p", "p")
	result := func(name string) *types.Var {
		return types.NewVar(token.NoPos, pkg, name, types.Typ[types.Int])
	}
	original := types.NewTuple(result("#rv1"))
	for _, test := range []struct {
		name, want string
	}{{"", "int"}, {"_", "(_ int)"}} {
		prefix := "func[T any](s struct{X string \"#rv1 int\"}, rv1 ...T) "
		got := sourceSignatureText(prefix+"(#rv1 int)", original, types.NewTuple(result(test.name)))
		if got != prefix+test.want {
			t.Errorf("signature text = %q", got)
		}
	}
	normalizer := &typeNormalizer{fset: token.NewFileSet(), importFiles: token.NewFileSet(), packagePath: "example.org/p"}
	if normalizer.sourceResults(original) != original {
		t.Fatal("modified local result")
	}
	normalizer.packagePath = "other"
	for _, name := range []string{"#rv1", "#rv2", "rv1", "_", ""} {
		tuple := types.NewTuple(result(name))
		if normalizer.sourceResults(tuple) != tuple {
			t.Errorf("modified %q without source data", name)
		}
	}
}

func TestImportPositionsDoNotChangeLocalDiagnostics(t *testing.T) {
	input := typeCheckInput(`[{"name":"p.go","source":"package p\nimport . \"reflect\"\ntype Value struct{}\n"}]`)
	response := typeCheckPackage(input)
	for _, diagnostic := range response.Diagnostics {
		if diagnostic.Secondary && diagnostic.Message == "\tother declaration of Value" {
			if diagnostic.File != "" || diagnostic.Start != 0 || diagnostic.End != 0 {
				t.Fatalf("import position escaped into diagnostics: %+v", diagnostic)
			}
			return
		}
	}
	t.Fatalf("missing secondary diagnostic: %+v", response.Diagnostics)
}
