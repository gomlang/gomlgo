package nativebridge

import (
	"errors"
	"reflect"
	"runtime"
	"testing"
)

func TestRuntimeFaultValues(t *testing.T) {
	const message = "runtime error: integer divide by zero"
	fault := NewRuntimeErrorValue(message).(reflect.Value)
	if value, ok := fault.Interface().(runtime.Error); !ok || value.Error() != message {
		t.Fatalf("runtime fault %T: %v", fault.Interface(), fault.Interface())
	}
	nilPanic := NewPanicNilValue().(reflect.Value)
	if value, ok := nilPanic.Interface().(*runtime.PanicNilError); !ok || value.Error() != "panic called with nil argument" {
		t.Fatalf("nil panic %T: %v", nilPanic.Interface(), nilPanic.Interface())
	}
}

func TestPanicValueTypes(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  string
	}{
		{NewRuntimeErrorValue("fault"), "runtime.Error"},
		{NewPanicNilValue(), "*runtime.PanicNilError"},
		{reflect.ValueOf(errors.New("ordinary")), "error"},
		{reflect.ValueOf("text"), "string"},
		{reflect.ValueOf(42), "int"},
		{reflect.Value{}, ""},
	} {
		if got := PanicValueType(tc.value); got != tc.want {
			t.Errorf("panic type %q, want %q", got, tc.want)
		}
	}
}
