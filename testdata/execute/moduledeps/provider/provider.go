package provider

import (
	"example.org/shared"
	"strings"
)

var Label = strings.ToUpper("go")

func init() { shared.Events += "provider;" }

func Identity[T any](n T) T { return n }

var Value = shared.Number(21)

func Events() string { return shared.Events }
