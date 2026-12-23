package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func sourceResultName(file *ast.File, fset *token.FileSet, line, index int) (string, bool) {
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Type.Results == nil {
			continue
		}
		slot := index
		for _, field := range function.Type.Results.List {
			if slot >= max(1, len(field.Names)) {
				slot -= max(1, len(field.Names))
				continue
			}
			position, name := field.Pos(), ""
			if len(field.Names) > 0 {
				position, name = field.Names[slot].Pos(), field.Names[slot].Name
			}
			if fset.PositionFor(position, false).Line == line && (name == "" || name == "_") {
				return name, true
			}
			break
		}
	}
	return "", false
}

func (normalizer *typeNormalizer) sourceResults(results *types.Tuple) *types.Tuple {
	if results.Len() == 0 || normalizer.importFiles == nil {
		return results
	}
	if cached := normalizer.importResults[results]; cached != nil {
		return cached
	}
	var variables []*types.Var
	var file *ast.File
	var filename string
	var fset *token.FileSet
	for index := 0; index < results.Len(); index++ {
		variable := results.At(index)
		if !strings.HasPrefix(variable.Name(), "#rv") || variable.Name() != "#rv"+strconv.Itoa(index+1) ||
			variable.Pkg() == nil || variable.Pkg().Path() == normalizer.packagePath {
			continue
		}
		position := normalizer.importFiles.PositionFor(variable.Pos(), false)
		path, ok := strings.CutPrefix(filepath.ToSlash(position.Filename), "$GOROOT/src/")
		if !ok || !filepath.IsLocal(path) {
			continue
		}
		if file == nil || filename != path {
			fset = token.NewFileSet()
			filename = path
			var err error
			file, err = parser.ParseFile(fset, filepath.Join(runtime.GOROOT(), "src", path), nil, parser.SkipObjectResolution)
			if err != nil {
				return results
			}
		}
		if name, found := sourceResultName(file, fset, position.Line, index); found {
			if variables == nil {
				variables = make([]*types.Var, results.Len())
				for i := range variables {
					variables[i] = results.At(i)
				}
			}
			variables[index] = types.NewVar(variable.Pos(), variable.Pkg(), name, variable.Type())
		}
	}
	if variables == nil {
		return results
	}
	if normalizer.importResults == nil {
		normalizer.importResults = make(map[*types.Tuple]*types.Tuple)
	}
	restored := types.NewTuple(variables...)
	normalizer.importResults[results] = restored
	return restored
}

func sourceSignatureText(text string, original, restored *types.Tuple) string {
	if prefix, ok := strings.CutSuffix(text, types.TypeString(original, nil)); ok {
		if restored.Len() == 1 && restored.At(0).Name() == "" {
			return prefix + types.TypeString(restored.At(0).Type(), nil)
		}
		return prefix + types.TypeString(restored, nil)
	}
	return text
}
