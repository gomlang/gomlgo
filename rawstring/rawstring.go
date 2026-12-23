package rawstring

func FromBytes(value []byte) string {
	return string(value)
}

func Slice(value string, start, end int) string {
	return value[start:end]
}

func Copy(destination []byte, source string) int {
	return copy(destination, source)
}
