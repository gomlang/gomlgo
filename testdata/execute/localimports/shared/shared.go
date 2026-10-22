package shared

var Events string
var Count int

func Record(s string) int { Events += s; Count++; return Count }
func init()               { Record("shared;") }
