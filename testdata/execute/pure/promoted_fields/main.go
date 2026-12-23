package main

type leaf struct{ x, y int }
type mid struct{ *leaf }
type outer struct{ mid }
type chain struct{ *outer }
type value struct{ leaf }
type nested struct{ value }
type slot[T any] struct{ field T }
type generic[T any] struct{ *slot[T] }

func (x *leaf) bump()         { x.x++ }
func (x leaf) sum() int       { return x.x + x.y }
func (x *value) set(i int)    { x.x = i }
func makeOuter(p *leaf) outer { return outer{mid{p}} }
func give(p *leaf) outer      { println("give"); return makeOuter(p) }
func replace(x *outer) int    { x.leaf = &leaf{81, 82}; return 77 }
func rhs() int                { println("rhs"); return 42 }
func catch(f func()) {
	defer func() {
		if v := recover(); v != nil {
			println(v.(error).Error())
		}
	}()
	f()
}

func fields() {
	l := &leaf{3, 4}
	o := makeOuter(l)
	addr := &o.x
	println(addr == &l.x, o.sum())
	o.x++
	o.y = 2 * o.x
	c := chain{&o}
	c.y++
	c.bump()
	println(l.x, l.y, *addr, &c.x == addr)
	m := map[int]outer{0: o}
	m[0].x += 3
	give(l).x++
	give(l).bump()
	println(l.x, m[0].sum(), &give(l).y == &l.y)
	o.x = replace(&o)
	println(l.x, o.x, *addr)
	*addr = 17
	println(l.x, o.x)
	var b nested
	b.set(6)
	b.y = b.x + 4
	println(b.sum(), &b.x == &b.leaf.x)
	var g generic[int]
	g.slot = new(slot[int])
	g.field = 13
	g.field += 4
	println(g.field, &g.field == &g.slot.field)
	r := generic[string]{&slot[string]{"old"}}
	p := &r.field
	r.field = "hello"
	println(*p)
}

func main() {
	fields()
	var h outer
	catch(func() { h.x = rhs() })
	catch(func() { h.y++ })
	catch(func() { println(h.x) })
	catch(func() { _ = &h.y })
	catch(func() { h.bump() })
	catch(func() { println(h.sum()) })
	var z chain
	catch(func() { z.y = rhs() })
	catch(func() { z.x++ })
}
