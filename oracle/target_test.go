package main

import (
	"encoding/json"
	"strconv"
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
