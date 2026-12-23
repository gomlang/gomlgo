package nativebridge

import (
	"reflect"
	"runtime"
	"testing"
)

func TestCallbackPanicOwnership(t *testing.T) {
	queue := reflect.ValueOf(new(CallbackQueue))
	other := reflect.ValueOf(new(CallbackQueue))
	value := NewCallbackPanicValue(queue, 7)
	reference := CallbackPanicReference(value)
	runtime.GC()
	if !CallbackPanicActive(reference) || CallbackPanicSlot(queue, value) != 7 {
		t.Fatal("lost live callback panic")
	}
	if CallbackPanicSlot(other, value) != -1 || CallbackPanicSlot(queue, reflect.ValueOf(7)) != -1 {
		t.Fatal("accepted an unrelated callback panic")
	}
	if CallbackPanicActive(CallbackPanicReference(nil)) || CallbackPanicActive(nil) {
		t.Fatal("invalid panic reference is active")
	}
	if CallbackPanicSlot(queue, NewCallbackPanicValue(queue, -1)) != -1 || CallbackPanicSlot(queue, NewCallbackPanicValue(nil, 0)) != -1 {
		t.Fatal("accepted an invalid callback panic")
	}
	runtime.KeepAlive(value)
}
