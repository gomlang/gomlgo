package shared

var Events string

func init() { Events += "shared;" }

type Number int

func (n Number) Double() Number { return n * 2 }
