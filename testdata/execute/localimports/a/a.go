package a

import (
	"example.com/localimports/shared"
	"example.com/localimports/z"
	"strings"
)

var Value = z.Value + shared.Record("a-var;")

func init() { shared.Record("a-init;") }

type Number int

func (n Number) Double() Number { return n * 2 }
func Identity[T any](v T) T     { return v }
func Upper(v string) string     { return strings.ToUpper(v) }

var Transform = Identity[int]
var Seed = Transform(3)
