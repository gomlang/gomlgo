package main

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func expandedFact(t *testing.T, table []any, value any) any {
	t.Helper()
	switch v := value.(type) {
	case map[string]any:
		if reference, found := v["type_ref"]; found {
			index, err := strconv.Atoi(reference.(json.Number).String())
			if err != nil || len(v) != 1 || index < 1 || index > len(table) {
				t.Fatalf("invalid type reference %v", v)
			}
			return table[index-1]
		}
		for key, element := range v {
			v[key] = expandedFact(t, table, element)
		}
	case []any:
		for index, element := range v {
			v[index] = expandedFact(t, table, element)
		}
	}
	return value
}

func compareIndexedCheck(t *testing.T, source string) (int, int) {
	t.Helper()
	input := encodedValue(t, typeCheckRequest{
		PackagePath: "example/p", GoVersion: "go1.26",
		Files:  []typeCheckFileInput{{Name: "你好.go", Source: source}},
		Config: typeCheckConfigInput{EnableAlias: true},
	})
	var output bytes.Buffer
	if err := writeIndexedCheck(json.NewEncoder(&output), input); err != nil {
		t.Fatal(err)
	}
	full := json.NewDecoder(bytes.NewReader(encodedValue(t, typeCheckPackage(input))))
	full.UseNumber()
	var expected map[string]any
	if err := full.Decode(&expected); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(&output)
	decoder.UseNumber()
	var actual map[string]any
	if err := decoder.Decode(&actual); err != nil || actual["mode"] != "type-check-indexed" {
		t.Fatalf("bad header %v %v", actual, err)
	}
	actual["mode"] = "type-check-package"
	var table []any
	if err := decoder.Decode(&table); err != nil {
		t.Fatal(err)
	}
	completed := map[string]bool{}
	batches := 0
	for {
		var batch struct {
			Section string `json:"section"`
			Final   bool   `json:"final"`
			Rows    []any  `json:"rows"`
		}
		if err := decoder.Decode(&batch); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		batches++
		if completed[batch.Section] || batch.Rows == nil || len(batch.Rows) > 2048 {
			t.Fatalf("invalid batch for %s", batch.Section)
		}
		completed[batch.Section] = batch.Final
		rows := actual[batch.Section].([]any)
		for _, row := range batch.Rows {
			rows = append(rows, expandedFact(t, table, row))
		}
		actual[batch.Section] = rows
	}
	if len(completed) != 12 {
		t.Fatalf("missing sections %v", completed)
	}
	for name, value := range expected {
		if done, found := completed[name]; found && !done {
			t.Fatalf("unterminated section %s", name)
		}
		if !reflect.DeepEqual(actual[name], value) {
			t.Fatalf("indexed and full %s differ", name)
		}
	}
	return batches, len(table)
}

func TestIndexedTypeInformationIsLossless(t *testing.T) {
	compareIndexedCheck(t, "package p\ntype N[T any] struct { Next *N[T]; X T }\nfunc (n N[T]) Get() T { return n.X }\nvar x N[string]\nvar m = x.Get\nvar f = N[string].Get\nconst y = 1<<100\n")
	compareIndexedCheck(t, "package p\nvar x = missing\nfunc f(){ var a int; a = \"bad\" }\n")
	batches, size := compareIndexedCheck(t, "package p\nfunc f(){ var a int;"+strings.Repeat("a += 2\n", 1100)+"}\n")
	if batches <= 12 || size > 80 {
		t.Fatalf("expected batched information with shared types, got %d batches and %d types", batches, size)
	}
}

func TestIndexedTypesHaveStableReferences(t *testing.T) {
	input := encodedValue(t, typeCheckRequest{
		PackagePath: "example/p", GoVersion: "go1.26",
		Files: []typeCheckFileInput{{Name: "p.go", Source: `package p
func mapValues[K comparable, V any](a map[K]V) []V {
    var values []V
    for _, v := range a {
        values = append(values, v)
    }
    return values
}
func use(){
    _ = mapValues(map[string]int32{"a":1})
    _ = mapValues(map[uint64]struct{X byte}{})
    _ = mapValues(map[int][]float64{1:{2,3}})
}`}},
		Config: typeCheckConfigInput{EnableAlias: true},
	})
	var first bytes.Buffer
	if err := writeIndexedCheck(json.NewEncoder(&first), input); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		var next bytes.Buffer
		if err := writeIndexedCheck(json.NewEncoder(&next), input); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first.Bytes(), next.Bytes()) {
			t.Fatal("type reference numbers changed")
		}
	}
}
