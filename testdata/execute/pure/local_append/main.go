package main

type vector []int

func snapshot(x vector) {
	println(len(x), x[0], x[len(x)-1])
}

func overwrite(s *vector) int {
	*s = vector{99}
	return 6
}

func main() {
	s := make(vector, 1, 3)
	s[0] = 19
	original := s
	ptr := &s
	for i := 1; i < 5; i++ {
		s = append(s, i)
	}
	first := s
	defer snapshot(s)
	read := func() { snapshot(s) }
	var bs []byte
	var flags []bool
	for i := 0; i < 3; i++ {
		s = append(s, i+7, i+9)
		bs = append(bs, byte(i), byte(i+1))
		flags = append(flags, i > 0)
	}
	read()
	snapshot(first)
	println(len(*ptr), len(original), original[:3][2], len(bs), bs[5], flags[2])
	for i := 0; i < 2; i++ {
		bs = append(bs, "Hi"...)
		s = append(s, s...)
	}
	println(len(s), len(bs), string(bs[6:]))
	for i := 0; i < 2; i++ {
		s = append(s, overwrite(&s))
		snapshot(s)
	}
	s = append(s, 42)
	snapshot(*ptr)
}
