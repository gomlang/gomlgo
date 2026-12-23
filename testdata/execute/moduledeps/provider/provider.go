package provider

import (
	"example.org/shared"
	"strings"
)

var Label = strings.ToUpper("go")

func init() { shared.Events += "provider;" }

func Identity[T any](n T) T { return n }
