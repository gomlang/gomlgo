package main

type scoped int

func original() any { return scoped(3) }

type count int
type other int
type source interface{ Read() int }
type target interface {
	Read() int
	Write(int)
}
type writer interface{ Write(string) }

func (count) Read() int    { return 2 }
func (other) Read() int    { return 3 }
func (count) Write(string) {}
func trap(f func()) {
	defer func() {
		if v := recover(); v != nil {
			println(v.(error).Error())
		}
	}()
	f()
}
func check[T any](x any) { _ = x.(T) }
func main() {
	type scoped int
	trap(func() { _ = original().(scoped) })
	var pointer any = (*scoped)(nil)
	trap(func() { _ = pointer.(int) })
	var empty any
	var v any = count(2)
	var named source = count(4)
	var nilNamed source
	var plain any = []byte("ok")
	trap(func() { _ = empty.(int) })
	trap(func() { _ = empty.(target) })
	trap(func() { _ = v.(int) })
	trap(func() { _ = v.(target) })
	trap(func() {
		_ = v.(interface {
			Read() int
			Write(int)
		})
	})
	trap(func() { _ = named.(other) })
	trap(func() { _ = named.(target) })
	trap(func() { _ = nilNamed.(other) })
	trap(func() { _ = nilNamed.(target) })
	trap(func() { _ = plain.(string) })
	trap(func() { check[[]rune](plain) })
	trap(func() { check[target](count(3)) })
	_, ok := v.(target)
	_, ok2 := v.(writer)
	println("checks", ok, ok2)
}
