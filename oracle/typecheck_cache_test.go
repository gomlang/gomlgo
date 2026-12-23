package main

import (
	"bytes"
	"reflect"
	"testing"
)

func TestRepeatedTypeReferences(t *testing.T) {
	input := typeCheckInput(`[{"name":"a.go","source":"package p\ntype S struct{}\nfunc (S) M() {}\nvar A, B S\nvar F = S.M\nvar G = A.M\nfunc H() { A.M(); A.M() }\n"}]`)
	response := typeCheckPackage(input)
	if !response.OK || len(response.Selections) != 4 {
		t.Fatalf("method selections: %v, diagnostics: %v", response.Selections, response.Diagnostics)
	}
	a, b := response.PackageScope[0], response.PackageScope[1]
	if a.Name != "A" || b.Name != "B" || a.Type != b.Type || a.Type.Name != "S" || a.Type.Kind != "Named" {
		t.Fatalf("unexpected package variables: %v %v", a, b)
	}
	var uses int
	for _, fact := range response.Uses {
		if fact.Object != nil && fact.Object.Name == "A" {
			uses++
			if fact.Object.Type != a.Type || !reflect.DeepEqual(*fact.Object, a) {
				t.Fatal("use lost the original variable or its type")
			}
		}
	}
	if uses != 3 || response.Selections[0].Kind != "MethodExpr" || response.Selections[1].Kind != "MethodVal" {
		t.Fatal("method kinds or repeated uses changed")
	}
}

func TestAcceptanceDiagnosticsMatchFullCheck(t *testing.T) {
	input := typeCheckInput(`[{"name":"a.go","source":"package p\ntype N[T any] struct{ Next *N[T] }\nvar n N[int]\nfunc f(){ x := n; n.Next = 3; missing() }\n"}]`)
	full := typeCheckPackage(input)
	acceptance := typeCheckPackage(bytes.Replace(input, []byte(`"enable_alias":true`), []byte(`"enable_alias":true,"collect_info":false`), 1))
	if full.OK || acceptance.OK || len(full.Diagnostics) < 2 || !reflect.DeepEqual(acceptance.Diagnostics, full.Diagnostics) {
		t.Fatalf("diagnostics with and without facts: %v %v", full.Diagnostics, acceptance.Diagnostics)
	}
	if len(acceptance.Types)+len(acceptance.Defs)+len(acceptance.Scopes) != 0 {
		t.Fatal("acceptance produced type information")
	}
}
