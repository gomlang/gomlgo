package nativebridge

import (
	"errors"
	"math"
	"net/netip"
	"reflect"
	"testing"
	"time"
)

func TestNativeComparableValues(t *testing.T) {
	type record struct {
		Number int
		Key    any
	}
	stamp := time.Unix(1234, 567).UTC()
	addr := netip.MustParseAddr("fe80::1%eth0")
	errValue := errors.New("one")
	var nilInterface any
	var pointer *int
	var typedNil any = pointer
	negativeZero := math.Copysign(0, -1)
	for _, value := range []reflect.Value{
		ValueOf(stamp),
		ValueOf(addr),
		ValueOf([2]netip.Addr{addr, addr}),
		ValueOf(time.Second),
		ValueOf(record{Key: stamp}),
		ValueOf(record{Key: pointer}),
		ValueOf(errValue),
		ValueOf(pointer),
		reflect.ValueOf(&nilInterface).Elem(),
		reflect.ValueOf(&typedNil).Elem(),
	} {
		assertNativeEqualHash(t, value, Clone(value))
	}
	assertNativeEqualHash(t, ValueOf(0.0), ValueOf(negativeZero))
	assertNativeEqualHash(t, ValueOf(complex(negativeZero, 0)), ValueOf(complex(0, negativeZero)))
	assertNativeEqualHash(t, ValueOf(pointer), reflect.ValueOf(&typedNil).Elem())
	for _, pair := range [][2]reflect.Value{
		{ValueOf(stamp), ValueOf(stamp.In(time.FixedZone("offset", 0)))},
		{ValueOf(addr), ValueOf(addr.WithZone("eth1"))},
		{ValueOf(time.Second), ValueOf(int64(time.Second))},
		{ValueOf(errValue), ValueOf(errors.New("one"))},
		{reflect.ValueOf(&nilInterface).Elem(), reflect.ValueOf(&typedNil).Elem()},
		{ValueOf(record{Number: 1, Key: []int{1}}), ValueOf(record{Number: 2, Key: []int{1}})},
		{ValueOf([]int{1}), ValueOf([]string{"one"})},
	} {
		if equal, message := EqualValues(pair[0], pair[1]); equal || message != "" {
			t.Fatalf("distinct %v and %v compare as %v with %q", pair[0], pair[1], equal, message)
		}
	}
	ch := make(chan int)
	a, firstMessage := HashValue(ValueOf(ch))
	b, secondMessage := HashValue(ValueOf((<-chan int)(ch)))
	if firstMessage != "" || secondMessage != "" || a != b {
		t.Fatalf("channel hashes %v %q and %v %q", a, firstMessage, b, secondMessage)
	}
}

func assertNativeEqualHash(t *testing.T, a, b reflect.Value) {
	t.Helper()
	if equal, message := EqualValues(a, b); !equal || message != "" {
		t.Fatalf("equal %v and %v compare as %v with %q", a, b, equal, message)
	}
	first, firstMessage := HashValue(a)
	second, secondMessage := HashValue(b)
	if first == 0 || first != second || firstMessage != "" || secondMessage != "" {
		t.Fatalf("%v and %v hash as %v %q and %v %q", a, b, first, firstMessage, second, secondMessage)
	}
}

func TestNativeUnhashableAndNonreflexiveValues(t *testing.T) {
	type record struct {
		Key any
	}
	for _, test := range []struct {
		key  any
		name string
	}{
		{[]int{1}, "[]int"},
		{map[int]int(nil), "map[int]int"},
		{(func())(nil), "func()"},
		{record{Key: []int(nil)}, "[]int"},
		{[1]record{{Key: map[int]int{}}}, "map[int]int"},
	} {
		value := ValueOf(test.key)
		if hash, message := HashValue(value); hash != 0 || message != "runtime error: hash of unhashable type "+test.name {
			t.Fatalf("hashing %T returned %d, %q", test.key, hash, message)
		}
		if equal, message := EqualValues(value, value); equal || message != "runtime error: comparing uncomparable type "+test.name {
			t.Fatalf("comparing %T returned %v, %q", test.key, equal, message)
		}
	}
	mixed := ValueOf([2]any{math.NaN(), []int{1}})
	if _, message := HashValue(mixed); message != "runtime error: hash of unhashable type []int" {
		t.Fatalf("hashing a NaN before an unhashable field returned %q", message)
	}
	if equal, message := EqualValues(mixed, mixed); equal || message != "" {
		t.Fatalf("comparison reached an uncomparable field after NaN: %v, %q", equal, message)
	}
	for _, key := range []any{math.NaN(), complex(0, math.NaN()), record{Key: math.NaN()}} {
		value := ValueOf(key)
		if hash, message := HashValue(value); hash != 0 || message != "" {
			t.Fatalf("hashing %T returned %v %q", key, hash, message)
		}
		if equal, message := EqualValues(value, value); equal || message != "" {
			t.Fatalf("comparing %T returned %v %q", key, equal, message)
		}
	}
	if _, message := HashValue(ValueOf(nil)); message == "" {
		t.Fatal("invalid native key accepted")
	}
	if _, message := EqualValues(nil, ValueOf(nil)); message == "" {
		t.Fatal("invalid native operands accepted")
	}
}

func TestNativeNilKeyKinds(t *testing.T) {
	for _, test := range []struct {
		key  any
		kind string
	}{
		{nil, "interface"},
		{(*int)(nil), "pointer"},
		{(<-chan struct{})(nil), "channel"},
		{new(int), ""},
		{make(chan struct{}), ""},
		{[]int(nil), ""},
		{map[int]int(nil), ""},
		{(func())(nil), ""},
	} {
		value := reflect.ValueOf(&test.key).Elem()
		if got := NilKeyKind(value); got != test.kind {
			t.Fatalf("boxed %T returned nil kind %q, want %q", test.key, got, test.kind)
		}
		if test.key != nil {
			if got := NilKeyKind(value.Elem()); got != test.kind {
				t.Fatalf("unboxed %T returned nil kind %q, want %q", test.key, got, test.kind)
			}
		}
	}
}

func TestNativeInterfaceValues(t *testing.T) {
	var empty any
	if ValidValue(DynamicValue(reflect.ValueOf(&empty).Elem())) {
		t.Fatal("nil interface retained a dynamic value")
	}
	var pointer *int
	for _, test := range []struct {
		key  any
		path string
		name string
	}{
		{pointer, "", "*int"},
		{17, "", "int"},
		{(<-chan struct{})(nil), "", "<-chan struct {}"},
		{(chan<- time.Time)(nil), "time", "chan<- time.Time"},
		{make(chan int), "", "chan int"},
		{make(chan any), "", "chan interface {}"},
		{time.Second, "time", "Duration"},
		{time.Time{}, "time", "Time"},
		{netip.Addr{}, "net/netip", "Addr"},
	} {
		boxed := reflect.ValueOf(&test.key).Elem()
		current, ok := DynamicValue(boxed).(reflect.Value)
		if !ok || !current.IsValid() || current.Type() != reflect.TypeOf(test.key) {
			t.Fatalf("unboxing %T yielded %v", test.key, current)
		}
		if path, name := DynamicType(current); path != test.path || name != test.name {
			t.Fatalf("unboxed %T as %q.%q", test.key, path, name)
		}
		assertNativeEqualHash(t, current, boxed)
	}
}

func TestNamedNativeScalars(t *testing.T) {
	type amount float32
	type pair complex64
	bits := uint32(0x7f808080)
	x := math.Float32frombits(bits)
	for key, value := range map[string]any{
		"test:duration":  time.Second,
		"test:float32":   amount(0),
		"test:complex64": pair(0),
	} {
		if err := RegisterNativeType(key, value); err != nil {
			t.Fatal(err)
		}
	}
	d := NativeScalarValue(ValueOf(int64(time.Second)), "test:duration").(reflect.Value)
	if d.Interface() != time.Second {
		t.Fatal("duration lost its type")
	}
	a := NativeScalarValue(ValueOf(x), "test:float32").(reflect.Value).Interface().(amount)
	b := NativeScalarValue(ValueOf(complex(x, -x)), "test:complex64").(reflect.Value).Interface().(pair)
	if math.Float32bits(float32(a)) != bits || math.Float32bits(real(b)) != bits || math.Float32bits(imag(b)) != bits|1<<31 {
		t.Fatal("conversion changed signaling NaN bits")
	}
	if ValidValue(NativeScalarValue(ValueOf(1), "test:duration")) || ValidValue(NativeScalarValue(ValueOf(1), "test:missing")) {
		t.Fatal("invalid scalar conversion succeeded")
	}
}

func TestNativeTypedNilPointers(t *testing.T) {
	if err := RegisterNativeType("test:key-time", time.Time{}); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]any{
		"int":           (*int)(nil),
		"test:key-time": (*time.Time)(nil),
	} {
		pointer := NewNilPointerValue(key).(reflect.Value)
		if !pointer.IsValid() || !pointer.IsNil() || pointer.Interface() != value {
			t.Fatalf("nil pointer for %q is %v", key, pointer)
		}
		assertNativeEqualHash(t, pointer, ValueOf(value))
	}
	if ValidValue(NewNilPointerValue("missing pointer element")) {
		t.Fatal("unexpected nil pointer for an unknown type")
	}
}

func TestNativeAggregateAssignment(t *testing.T) {
	first, second := time.Unix(123, 456), time.Unix(789, 123)
	target, source := Clone(ValueOf(first)), Clone(ValueOf(second))
	address := target.Addr().Interface().(*time.Time)
	if !AssignNativeAggregate(target, source) || *address != second {
		t.Fatal("native assignment lost the original address")
	}
	source.Set(ValueOf(first))
	if *address != second || target.Addr().Interface().(*time.Time) != address {
		t.Fatal("assigned native values share storage")
	}
	array := Clone(ValueOf([2]int{}))
	if !AssignNativeAggregate(array, ValueOf([2]int{1, 2})) || array.Interface() != [2]int{1, 2} {
		t.Fatal("native array assignment failed")
	}
	hidden := ValueOf(struct{ stamp time.Time }{first}).Field(0)
	if AssignNativeAggregate(target, hidden) || AssignNativeAggregate(target, array) ||
		AssignNativeAggregate(ValueOf(first), source) || AssignNativeAggregate(Clone(ValueOf(1)), ValueOf(2)) {
		t.Fatal("invalid native aggregate assignment succeeded")
	}
}

func TestNativeInterfaceTypeInformation(t *testing.T) {
	for _, test := range []struct {
		value any
		name  string
	}{
		{[]int{1}, "[]int"},
		{[]byte(nil), "[]uint8"},
		{[]string{"x"}, "[]string"},
		{[]time.Time{}, ""},
	} {
		path, name := DynamicType(ValueOf(test.value))
		if path != "" || name != test.name {
			t.Fatalf("native slice %T reported as %q.%q", test.value, path, name)
		}
	}
	var cause error = errors.New("marker")
	for _, current := range []reflect.Value{ValueOf(cause), reflect.ValueOf(&cause).Elem()} {
		if !ImplementsError(current) {
			t.Fatal("native error was not recognized")
		}
	}
	if ImplementsError(ValueOf("marker")) || ImplementsError(ValueOf(nil)) {
		t.Fatal("non-error native value reported as error")
	}
}

func BenchmarkNativeKeyHash(b *testing.B) {
	stamp := time.Unix(123, 456)
	for _, test := range []struct {
		name string
		key  any
	}{
		{"time", stamp},
		{"addr", netip.MustParseAddr("::1")},
		{"array", [8]time.Time{stamp}},
		{"pointer", &stamp},
	} {
		value := Clone(ValueOf(test.key))
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, message := HashValue(value); message != "" {
					b.Fatal(message)
				}
			}
		})
	}
}
