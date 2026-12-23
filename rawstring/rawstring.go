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

func Runes(text string) []int32 {
	return []rune(text)
}

func FromRunes(data []int32) string {
	return string(data)
}
