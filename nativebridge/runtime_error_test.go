package nativebridge

import (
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
