package nativebridge

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/maphash"
	"io"
	"io/fs"
	"math"
	"os"
	"path"
	"reflect"
	"runtime"
	"runtime/metrics"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unicode/utf8"
)

func ImageCacheFieldsHash(fields []string) string {
	digest := sha256.New()
	var buffer [32 << 10]byte
	for _, field := range fields {
		prefix := strconv.AppendInt(buffer[:0], int64(len(field)), 10)
		digest.Write(append(prefix, ':'))
		for len(field) != 0 {
			n := copy(buffer[:], field)
			digest.Write(buffer[:n])
			field = field[n:]
		}
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func ImageSourceText(content []byte) (string, bool) {
	if !utf8.Valid(content) {
		return "", false
	}
	return string(content), true
}

func LockImageBuild(path string) (int, string) {
	file, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return -1, err.Error()
	}
	for {
		err = syscall.Flock(file, syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		syscall.Close(file)
		return -1, err.Error()
	}
	return file, ""
}

func UnlockImageBuild(file int) {
	syscall.Close(file)
}

func ReplaceProcess(program string, arguments []string, environmentKey string, environmentValue string) string {
	previous, present := os.LookupEnv(environmentKey)
	if err := os.Setenv(environmentKey, environmentValue); err != nil {
		return err.Error()
	}
	err := syscall.Exec(program, arguments, os.Environ())
	if present {
		_ = os.Setenv(environmentKey, previous)
	} else {
		_ = os.Unsetenv(environmentKey)
	}
	return err.Error()
}

type CallID uint32

type ValueRef = reflect.Value

type Binding struct {
	id       CallID
	function reflect.Value
}

type Registry struct {
	functions map[CallID]reflect.Value
	names     map[CallID]string
}

type Invocation struct {
	id        CallID
	function  ValueRef
	slice     bool
	arguments []ValueRef
	result    CallResult
	done      chan struct{}
	start     sync.Once
}

type CallResult struct {
	Values     []ValueRef
	PanicValue any
	Err        error
	Panicked   bool
	Exited     bool
	ExitCode   int
}

type exitSignal struct {
	code int
}

type nativeNil struct{}

var defaultRegistry struct {
	sync.RWMutex
	value *Registry
}

var nativeGlobals struct {
	sync.RWMutex
	values map[int]reflect.Value
}

func RegisterNativeGlobal(id int, value any) error {
	return registerNativeGlobal(id, reflect.ValueOf(value))
}

func RegisterNativeGlobalAddress(id int, address any) error {
	ref := reflect.ValueOf(address)
	if ref.Kind() != reflect.Pointer || ref.IsNil() {
		return fmt.Errorf("native global %d has no address", id)
	}
	return registerNativeGlobal(id, ref.Elem())
}

func registerNativeGlobal(id int, ref reflect.Value) error {
	if id < 0 {
		return fmt.Errorf("native global ID is negative")
	}
	if !ref.IsValid() {
		return fmt.Errorf("native global %d is invalid", id)
	}
	nativeGlobals.Lock()
	defer nativeGlobals.Unlock()
	if nativeGlobals.values == nil {
		nativeGlobals.values = make(map[int]reflect.Value)
	}
	if current, exists := nativeGlobals.values[id]; exists && current.Type() != ref.Type() {
		return fmt.Errorf("native global %d is registered with conflicting types", id)
	}
	nativeGlobals.values[id] = ref
	return nil
}

func NativeGlobalValue(id int) any {
	nativeGlobals.RLock()
	value := nativeGlobals.values[id]
	nativeGlobals.RUnlock()
	return Clone(value)
}

func ValueOf(value any) ValueRef {
	return reflect.ValueOf(value)
}

func CloneValue(value any) any {
	ref, ok := value.(reflect.Value)
	if !ok {
		return reflect.Value{}
	}
	return Clone(ref)
}

func ValidValue(value any) bool {
	ref, ok := value.(reflect.Value)
	return ok && ref.IsValid()
}

func NilValue(value any) bool {
	ref, ok := value.(reflect.Value)
	if !ok || !ref.IsValid() {
		return true
	}
	switch ref.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return ref.IsNil()
	default:
		return false
	}
}

var nativeMapSeed = maphash.MakeSeed()

func HashString(value string) uint64 {
	return maphash.String(nativeMapSeed, value)
}

func NilKeyKind(value any) string {
	ref, ok := reflectedValue(value)
	if !ok {
		return ""
	}
	current := indirectInterface(ref)
	switch current.Kind() {
	case reflect.Interface:
		return "interface"
	case reflect.Pointer:
		if current.IsNil() {
			return "pointer"
		}
	case reflect.Chan:
		if current.IsNil() {
			return "channel"
		}
	}
	return ""
}

func DynamicValue(value any) any {
	ref, ok := reflectedValue(value)
	if !ok {
		return reflect.Value{}
	}
	current := indirectInterface(ref)
	if current.Kind() == reflect.Interface {
		return reflect.Value{}
	}
	return current
}

func DynamicType(value any) (string, string) {
	ref, ok := reflectedValue(value)
	if !ok {
		return "", ""
	}
	t := ref.Type()
	if t.Kind() == reflect.Pointer && t.Name() == "" && t.Elem().Name() != "" {
		return t.Elem().PkgPath(), "*" + t.Elem().Name()
	}
	if t.Kind() == reflect.Slice && t.Name() == "" && t.Elem().PkgPath() == "" && t.Elem().Name() != "" {
		return "", "[]" + t.Elem().Name()
	}
	if t.Kind() == reflect.Chan && t.Name() == "" {
		element := t.Elem()
		if element.Name() != "" || element == reflect.TypeFor[struct{}]() || element == reflect.TypeFor[any]() {
			return element.PkgPath(), t.String()
		}
	}
	return t.PkgPath(), t.Name()
}

func ImplementsError(value any) bool {
	ref, ok := reflectedValue(value)
	if !ok || !ref.CanInterface() {
		return false
	}
	_, ok = ref.Interface().(error)
	return ok
}

func captureNativeKeyPanic(message *string) {
	if failure := recover(); failure != nil {
		*message = fmt.Sprint(failure)
	}
}

func EqualValues(left, right any) (equal bool, message string) {
	a, validA := reflectedValue(left)
	b, validB := reflectedValue(right)
	if !validA || !validB || !a.CanInterface() || !b.CanInterface() {
		return false, "invalid native comparison"
	}
	defer captureNativeKeyPanic(&message)
	return a.Interface() == b.Interface(), ""
}

func HashValue(value any) (hash uint64, message string) {
	ref, ok := reflectedValue(value)
	if !ok || !ref.CanInterface() {
		return 0, "invalid native map key"
	}
	defer captureNativeKeyPanic(&message)
	key := ref.Interface()
	if current := indirectInterface(ref); current.Kind() == reflect.Chan {
		key = current.Pointer()
	}
	hash = maphash.Comparable(nativeMapSeed, key)
	if key != key {
		return 0, ""
	}
	if hash == 0 {
		hash = 1
	}
	return hash, ""
}

func ValueType(value any) string {
	ref, ok := value.(reflect.Value)
	if !ok || !ref.IsValid() {
		return ""
	}
	return ref.Type().String()
}

func ValueText(value any) string {
	ref, ok := value.(reflect.Value)
	if !ok || !ref.IsValid() {
		return "<nil>"
	}
	return fmt.Sprint(ref.Interface())
}

func Values(values ...any) []ValueRef {
	result := make([]ValueRef, len(values))
	for index, value := range values {
		result[index] = ValueOf(value)
	}
	return result
}

func Clone(value ValueRef) ValueRef {
	if !value.IsValid() {
		return value
	}
	cloned := reflect.New(value.Type()).Elem()
	cloned.Set(value)
	return cloned
}

func NewNilValue() any {
	return reflect.ValueOf(nativeNil{})
}

func ProgramArgsValue() any {
	arguments := []string{os.Args[0]}
	for index, value := range os.Args {
		if value == "--" {
			arguments = append(arguments, os.Args[index+1:]...)
			break
		}
	}
	return reflect.ValueOf(arguments)
}

func Bind(id CallID, function any) Binding {
	return Binding{id: id, function: reflect.ValueOf(function)}
}

func BindValue(id CallID, function ValueRef) Binding {
	return Binding{id: id, function: function}
}

func ExitBinding(id CallID) Binding {
	return Bind(id, exitAdapter)
}

func Install(bindings ...Binding) (*Registry, error) {
	functions := make(map[CallID]reflect.Value, len(bindings))
	for _, binding := range bindings {
		if !binding.function.IsValid() {
			return nil, fmt.Errorf("native call %d has no function", binding.id)
		}
		if binding.function.Kind() != reflect.Func {
			return nil, fmt.Errorf("native call %d is %s, not func", binding.id, binding.function.Kind())
		}
		if binding.function.IsNil() {
			return nil, fmt.Errorf("native call %d has a nil function", binding.id)
		}
		if _, exists := functions[binding.id]; exists {
			return nil, fmt.Errorf("native call %d is registered more than once", binding.id)
		}
		functions[binding.id] = binding.function
	}
	return &Registry{functions: functions}, nil
}

func InstallDefault(bindings ...Binding) (*Registry, error) {
	registry, err := Install(bindings...)
	if err != nil {
		return nil, err
	}
	defaultRegistry.Lock()
	defaultRegistry.value = registry
	defaultRegistry.Unlock()
	return registry, nil
}

func DefaultRegistry() *Registry {
	defaultRegistry.RLock()
	registry := defaultRegistry.value
	defaultRegistry.RUnlock()
	return registry
}

func DefaultCall(id CallID, arguments []ValueRef) CallResult {
	return DefaultRegistry().Call(id, arguments)
}

func NewInvocation(id int, slice bool) any {
	return reflect.ValueOf(&Invocation{id: CallID(id), slice: slice, done: make(chan struct{})})
}

func NewValueInvocation(function any, slice bool) any {
	ref, ok := function.(reflect.Value)
	if !ok {
		ref = reflect.Value{}
	}
	return reflect.ValueOf(&Invocation{function: ref, slice: slice, done: make(chan struct{})})
}

func MethodValue(receiver any, name string) any {
	value, ok := receiver.(reflect.Value)
	if !ok || !value.IsValid() {
		return reflect.Value{}
	}
	return value.MethodByName(name)
}

func InvocationAppend(invocation any, value any) {
	call, err := invocationValue(invocation)
	if err != nil {
		return
	}
	ref, ok := value.(reflect.Value)
	if !ok {
		call.result.Err = fmt.Errorf("native call %s argument %d is not a reflected value", nativeCallName(call), len(call.arguments))
		return
	}
	if !ref.IsValid() {
		call.result.Err = fmt.Errorf("native call %s argument %d is invalid", nativeCallName(call), len(call.arguments))
		return
	}
	call.arguments = append(call.arguments, ref)
}

func nativeCallName(call *Invocation) string {
	if call.function.IsValid() {
		return call.function.Type().String()
	}
	registry := DefaultRegistry()
	if registry != nil {
		if name := registry.names[call.id]; name != "" {
			return fmt.Sprintf("%d (%s)", call.id, name)
		}
	}
	return fmt.Sprint(call.id)
}

func InvocationRun(invocation any) {
	call, err := invocationValue(invocation)
	if err != nil {
		return
	}
	if call.result.Err != nil {
		return
	}
	function := call.function
	if !function.IsValid() {
		registry := DefaultRegistry()
		if registry == nil {
			call.result.Err = fmt.Errorf("native registry is not installed")
			return
		}
		function, err = registry.lookup(call.id)
		if err != nil {
			call.result.Err = err
			return
		}
	}
	arguments, err := convertedArguments(function.Type(), call.arguments, call.slice)
	if err != nil {
		call.result.Err = fmt.Errorf("native call %d: %w", call.id, err)
		return
	}
	call.result = invoke(function, arguments, call.slice)
}

func InvocationUseRuntimeStack(invocation any, goroutine uint64) bool {
	call, err := invocationValue(invocation)
	if err != nil {
		return false
	}
	call.function = reflect.ValueOf(func(buffer []byte, all bool) int {
		if all {
			return runtime.Stack(buffer, all)
		}
		return copy(buffer, fmt.Sprintf("goroutine %d [running]:\n", goroutine))
	})
	return true
}

func InvocationStart(invocation any) bool {
	call, err := invocationValue(invocation)
	if err != nil {
		return false
	}
	started := false
	call.start.Do(func() {
		started = true
		go func() {
			InvocationRun(reflect.ValueOf(call))
			close(call.done)
		}()
	})
	return started
}

func InvocationReady(invocation any) bool {
	call, err := invocationValue(invocation)
	if err != nil {
		return false
	}
	select {
	case <-call.done:
		return true
	default:
		return false
	}
}

func InvocationWait(invocation any) {
	call, err := invocationValue(invocation)
	if err != nil {
		return
	}
	<-call.done
}

func InvocationError(invocation any) string {
	call, err := invocationValue(invocation)
	if err != nil {
		return err.Error()
	}
	if call.result.Err == nil {
		return ""
	}
	return call.result.Err.Error()
}

func InvocationPanicked(invocation any) bool {
	call, err := invocationValue(invocation)
	return err == nil && call.result.Panicked
}

func InvocationExited(invocation any) bool {
	call, err := invocationValue(invocation)
	return err == nil && call.result.Exited
}

func InvocationExitCode(invocation any) int {
	call, err := invocationValue(invocation)
	if err != nil {
		return 0
	}
	return call.result.ExitCode
}

func InvocationResultCount(invocation any) int {
	call, err := invocationValue(invocation)
	if err != nil {
		return 0
	}
	return len(call.result.Values)
}

func InvocationResult(invocation any, index int) any {
	call, err := invocationValue(invocation)
	if err != nil || index < 0 || index >= len(call.result.Values) {
		return reflect.Value{}
	}
	return call.result.Values[index]
}

func InvocationArgument(invocation any, index int) any {
	call, err := invocationValue(invocation)
	if err != nil || index < 0 || index >= len(call.arguments) {
		return reflect.Value{}
	}
	return call.arguments[index]
}

func InvocationPanic(invocation any) any {
	call, err := invocationValue(invocation)
	if err != nil || !call.result.Panicked {
		return reflect.Value{}
	}
	return reflect.ValueOf(call.result.PanicValue)
}

func NewIntegerValue(typeKey string, bits uint64) any {
	value, err := newValue(typeKey)
	if err != nil {
		return reflect.Value{}
	}
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value.SetInt(int64(bits))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		value.SetUint(bits)
	default:
		return reflect.Value{}
	}
	return value
}

func NewBoolValue(value bool) any {
	return reflect.ValueOf(value)
}

func WidenFloat32(value float32) float64 { return float64(value) }

func NarrowFloat64(value float64) float32 { return float32(value) }

func Float32Extreme(a, b float32, minimum bool) float32 {
	if minimum {
		return min(a, b)
	}
	return max(a, b)
}

func Float64Extreme(a, b float64, minimum bool) float64 {
	if minimum {
		return min(a, b)
	}
	return max(a, b)
}

func NewFloatValue(typeKey string, bits uint64) any {
	value, err := newValue(typeKey)
	if err != nil {
		return reflect.Value{}
	}
	if value.Kind() == reflect.Float32 {
		value.Set(reflect.ValueOf(math.Float32frombits(uint32(bits))).Convert(value.Type()))
	} else if value.Kind() == reflect.Float64 {
		value.SetFloat(math.Float64frombits(bits))
	} else {
		return reflect.Value{}
	}
	return value
}

func ComplexQuotient(a, b, c, d float64) (float64, float64) {
	value := complex(a, b) / complex(c, d)
	return real(value), imag(value)
}

func NewComplexValue(typeKey string, realBits uint64, imaginaryBits uint64) any {
	value, err := newValue(typeKey)
	if err != nil {
		return reflect.Value{}
	}
	if value.Kind() == reflect.Complex64 {
		z := complex(math.Float32frombits(uint32(realBits)), math.Float32frombits(uint32(imaginaryBits)))
		value.Set(convertScalarValue(reflect.ValueOf(z), value.Type()))
	} else if value.Kind() == reflect.Complex128 {
		value.SetComplex(complex(math.Float64frombits(realBits), math.Float64frombits(imaginaryBits)))
	} else {
		return reflect.Value{}
	}
	return value
}

type runtimeErrorString string

func (e runtimeErrorString) Error() string { return string(e) }

func (runtimeErrorString) RuntimeError() {}

func NewRuntimeErrorValue(message string) any {
	return reflect.ValueOf(runtimeErrorString(message))
}

func NewPanicNilValue() any {
	return reflect.ValueOf(new(runtime.PanicNilError))
}

func PanicValueType(value any) string {
	ref, ok := value.(reflect.Value)
	if !ok || !ref.IsValid() || !ref.CanInterface() {
		return ""
	}
	switch ref.Interface().(type) {
	case *runtime.PanicNilError:
		return "*runtime.PanicNilError"
	case runtime.Error:
		return "runtime.Error"
	case error:
		return "error"
	}
	return ref.Type().String()
}

func NewStringValue(value string) any {
	return reflect.ValueOf(value)
}

func makeStorage[T any](length int) (values []T) {
	defer func() {
		if recover() != nil {
			values = nil
		}
	}()
	return make([]T, length)
}

var allocationClasses = sync.OnceValue(func() []float64 {
	samples := []metrics.Sample{{Name: "/gc/heap/allocs-by-size:bytes"}}
	metrics.Read(samples)
	return samples[0].Value.Float64Histogram().Buckets
})

func SliceAllocationSize(size int, pointers bool) int {
	if size < 0 || size > math.MaxInt-8191 {
		return -1
	}
	if size == 0 {
		return 0
	}
	if size > 32768-8 {
		return (size + 8191) &^ 8191
	}
	header := 0
	if pointers && size > 512 {
		header = 8
	}
	classes := allocationClasses()
	index := sort.Search(len(classes), func(i int) bool { return classes[i] > float64(size+header) })
	return int(classes[index]) - 1 - header
}

func MakeByteStorage(length int) []byte {
	return makeStorage[byte](length)
}

func MakeUint16Storage(length int) []uint16 {
	return makeStorage[uint16](length)
}

func MakeInt32Storage(length int) []int32 {
	return makeStorage[int32](length)
}

func MakeUint64Storage(length int) []uint64 {
	return makeStorage[uint64](length)
}

func MakeStringStorage(length int) []string {
	return makeStorage[string](length)
}

func MakeBoolStorage(length int) []bool {
	return makeStorage[bool](length)
}

func NewByteSliceValue(storage []byte, length int) any {
	if length < 0 || length > len(storage) {
		return reflect.Value{}
	}
	if storage == nil {
		storage = []byte{}
	}
	return reflect.ValueOf(storage[:length:len(storage)])
}

func ByteSliceStorage(value any) []byte {
	ref, ok := reflectedValue(value)
	if !ok || ref.Kind() != reflect.Slice || ref.Type().Elem().Kind() != reflect.Uint8 {
		return nil
	}
	return ref.Bytes()[:ref.Cap()]
}

func ByteSliceAddress(storage []byte, index int) uint64 {
	return StorageAddress(storage, index)
}

type storageWord interface {
	bool | byte | uint16 | int32 | uint64 | string
}

func numericKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func scalarSliceView(source reflect.Value, target reflect.Type, capacity int) reflect.Value {
	if !source.IsValid() || source.Kind() != reflect.Slice || !source.CanInterface() ||
		capacity < 0 || capacity > source.Cap() || target == nil || target.Kind() != reflect.Slice {
		return reflect.Value{}
	}
	from, to := source.Type().Elem(), target.Elem()
	matching := from.Kind() == to.Kind() && (from.Kind() == reflect.Bool || from.Kind() == reflect.String)
	if matching || numericKind(from.Kind()) && numericKind(to.Kind()) {
		if from.Size() != to.Size() || from.Align() != to.Align() {
			return reflect.Value{}
		}
		if capacity == 0 {
			return reflect.MakeSlice(target, 0, 0)
		}
		if source.Type() == target {
			return source.Slice3(0, capacity, capacity)
		}
		return reflect.SliceAt(to, source.UnsafePointer(), capacity)
	}
	return reflect.Value{}
}

func NewStorageSlice[T storageWord](storage []T, length int, key string) any {
	if length < 0 || length > len(storage) {
		return reflect.Value{}
	}
	target, err := typeForKey(key)
	if err != nil {
		return reflect.Value{}
	}
	view := scalarSliceView(reflect.ValueOf(storage), target, len(storage))
	if !view.IsValid() {
		return reflect.Value{}
	}
	return view.Slice(0, length)
}

func sliceStorage[T storageWord](value any) []T {
	source, ok := reflectedValue(value)
	if !ok {
		return nil
	}
	source = indirectInterface(source)
	if source.Kind() != reflect.Slice || source.IsNil() {
		return nil
	}
	view := scalarSliceView(source, reflect.TypeFor[[]T](), source.Cap())
	if !view.IsValid() {
		return nil
	}
	return view.Interface().([]T)
}

func StringSliceStorage(value any) []string {
	return sliceStorage[string](value)
}

func BoolSliceStorage(value any) []bool {
	return sliceStorage[bool](value)
}

func Int8SliceStorage(value any) []byte {
	return sliceStorage[byte](value)
}

func Uint16SliceStorage(value any) []uint16 {
	return sliceStorage[uint16](value)
}

func Int32SliceStorage(value any) []int32 {
	return sliceStorage[int32](value)
}

func Uint64SliceStorage(value any) []uint64 {
	return sliceStorage[uint64](value)
}

type complexWord interface {
	int32 | uint64
}

func complexSliceLayout[T complexWord](typ reflect.Type) bool {
	if typ == nil || typ.Kind() != reflect.Slice {
		return false
	}
	element := typ.Elem()
	word := reflect.TypeFor[T]()
	return (element.Kind() == reflect.Complex64 || element.Kind() == reflect.Complex128) &&
		element.Size() == 2*word.Size() && element.Align() == word.Align()
}

func NewComplexStorageSlice[T complexWord](storage []T, length int, key string) any {
	if length < 0 || length > len(storage)/2 || len(storage)%2 != 0 {
		return reflect.Value{}
	}
	target, err := typeForKey(key)
	if err != nil || !complexSliceLayout[T](target) {
		return reflect.Value{}
	}
	if len(storage) == 0 {
		return reflect.MakeSlice(target, 0, 0)
	}
	view := reflect.SliceAt(target.Elem(), reflect.ValueOf(storage).UnsafePointer(), len(storage)/2)
	return view.Slice(0, length)
}

func complexSliceWords[T complexWord](value any) []T {
	source, ok := reflectedValue(value)
	if !ok {
		return nil
	}
	source = indirectInterface(source)
	if !source.IsValid() || !source.CanInterface() || !complexSliceLayout[T](source.Type()) || source.IsNil() || source.Cap() > int(^uint(0)>>1)/2 {
		return nil
	}
	if source.Cap() == 0 {
		return []T{}
	}
	return reflect.SliceAt(reflect.TypeFor[T](), source.UnsafePointer(), source.Cap()*2).Interface().([]T)
}

func Complex64SliceStorage(value any) []int32   { return complexSliceWords[int32](value) }
func Complex128SliceStorage(value any) []uint64 { return complexSliceWords[uint64](value) }

func StorageAddress[T storageWord](storage []T, index int) uint64 {
	if index < 0 || index >= len(storage) {
		return 0
	}
	return uint64(reflect.ValueOf(&storage[index]).Pointer())
}

func SharedSlice(value any, address uint64, capacity int) bool {
	ref, ok := reflectedValue(value)
	if !ok {
		return false
	}
	ref = indirectInterface(ref)
	return ref.Kind() == reflect.Slice && ref.Cap() == capacity && (capacity == 0 || address != 0 && address == uint64(ref.Pointer()))
}

func NewSliceValue(typeKey string, length int, nilValue bool) any {
	typeValue, err := typeForKey(typeKey)
	if err != nil || typeValue.Kind() != reflect.Slice || length < 0 {
		return reflect.Value{}
	}
	if nilValue {
		return reflect.Zero(typeValue)
	}
	return reflect.MakeSlice(typeValue, length, length)
}

func SetSliceValue(slice any, index int, element any) bool {
	sliceValue, ok := slice.(reflect.Value)
	if !ok || !sliceValue.IsValid() || sliceValue.Kind() != reflect.Slice || index < 0 || index >= sliceValue.Len() {
		return false
	}
	elementValue, ok := element.(reflect.Value)
	if !ok || !elementValue.IsValid() {
		return false
	}
	converted, err := convertedValue(elementValue, sliceValue.Type().Elem(), index)
	if err != nil {
		return false
	}
	sliceValue.Index(index).Set(converted)
	return true
}

func ValueBool(value any) bool {
	ref, ok := reflectedValue(value)
	return ok && ref.Kind() == reflect.Bool && ref.Bool()
}

func ValueIntegerBits(value any) uint64 {
	ref, ok := reflectedValue(value)
	if !ok {
		return 0
	}
	switch ref.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return uint64(ref.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return ref.Uint()
	default:
		return 0
	}
}

func ValueFloatBits(value any) uint64 {
	ref, ok := reflectedValue(value)
	if !ok {
		return 0
	}
	if ref.Kind() == reflect.Float32 {
		if ref.CanInterface() {
			x := ref.Convert(reflect.TypeFor[float32]()).Interface().(float32)
			return uint64(math.Float32bits(x))
		}
		return uint64(math.Float32bits(float32(ref.Float())))
	}
	if ref.Kind() == reflect.Float64 {
		return math.Float64bits(ref.Float())
	}
	return 0
}

func complex64Value(value reflect.Value) complex64 {
	if value.CanInterface() {
		return convertScalarValue(value, reflect.TypeFor[complex64]()).Interface().(complex64)
	}
	return complex64(value.Complex())
}

func ValueComplexRealBits(value any) uint64 {
	ref, ok := reflectedValue(value)
	if !ok {
		return 0
	}
	if ref.Kind() == reflect.Complex64 {
		return uint64(math.Float32bits(real(complex64Value(ref))))
	}
	if ref.Kind() == reflect.Complex128 {
		return math.Float64bits(real(ref.Complex()))
	}
	return 0
}

func ValueComplexImaginaryBits(value any) uint64 {
	ref, ok := reflectedValue(value)
	if !ok {
		return 0
	}
	if ref.Kind() == reflect.Complex64 {
		return uint64(math.Float32bits(imag(complex64Value(ref))))
	}
	if ref.Kind() == reflect.Complex128 {
		return math.Float64bits(imag(ref.Complex()))
	}
	return 0
}

func ValueStringText(value any) string {
	ref, ok := reflectedValue(value)
	if !ok || ref.Kind() != reflect.String {
		return ""
	}
	return ref.String()
}

func ValueLength(value any) int {
	ref, ok := reflectedValue(value)
	if !ok || (ref.Kind() != reflect.Slice && ref.Kind() != reflect.Chan) {
		return 0
	}
	return ref.Len()
}

func ValueCapacity(value any) int {
	ref, ok := reflectedValue(value)
	if !ok || (ref.Kind() != reflect.Slice && ref.Kind() != reflect.Chan) {
		return 0
	}
	return ref.Cap()
}

func ValueIndex(value any, index int) any {
	ref, ok := reflectedValue(value)
	if !ok || ref.Kind() != reflect.Slice || index < 0 || index >= ref.Len() {
		return reflect.Value{}
	}
	return Clone(ref.Index(index))
}

func (registry *Registry) Call(id CallID, arguments []ValueRef) CallResult {
	function, err := registry.lookup(id)
	if err != nil {
		return CallResult{Err: err}
	}
	if err := validateCall(function.Type(), arguments, false); err != nil {
		return CallResult{Err: fmt.Errorf("native call %d: %w", id, err)}
	}
	return invoke(function, arguments, false)
}

func (registry *Registry) CallSlice(id CallID, arguments []ValueRef) CallResult {
	function, err := registry.lookup(id)
	if err != nil {
		return CallResult{Err: err}
	}
	if err := validateCall(function.Type(), arguments, true); err != nil {
		return CallResult{Err: fmt.Errorf("native call %d: %w", id, err)}
	}
	return invoke(function, arguments, true)
}

func CallMethod(receiver ValueRef, name string, arguments []ValueRef) CallResult {
	method, err := lookupMethod(receiver, name)
	if err != nil {
		return CallResult{Err: err}
	}
	if err := validateCall(method.Type(), arguments, false); err != nil {
		return CallResult{Err: fmt.Errorf("native method %s: %w", name, err)}
	}
	return invoke(method, arguments, false)
}

func CallMethodSlice(receiver ValueRef, name string, arguments []ValueRef) CallResult {
	method, err := lookupMethod(receiver, name)
	if err != nil {
		return CallResult{Err: err}
	}
	if err := validateCall(method.Type(), arguments, true); err != nil {
		return CallResult{Err: fmt.Errorf("native method %s: %w", name, err)}
	}
	return invoke(method, arguments, true)
}

func (registry *Registry) lookup(id CallID) (reflect.Value, error) {
	if registry == nil {
		return reflect.Value{}, fmt.Errorf("native registry is nil")
	}
	function, exists := registry.functions[id]
	if !exists {
		return reflect.Value{}, fmt.Errorf("native call %d is not registered", id)
	}
	return function, nil
}

func lookupMethod(receiver ValueRef, name string) (reflect.Value, error) {
	if !receiver.IsValid() {
		return reflect.Value{}, fmt.Errorf("native method %s has an invalid receiver", name)
	}
	method := receiver.MethodByName(name)
	if !method.IsValid() {
		return reflect.Value{}, fmt.Errorf("native method %s is not available on %s", name, receiver.Type())
	}
	return method, nil
}

func invocationValue(value any) (*Invocation, error) {
	ref, ok := value.(reflect.Value)
	if !ok || !ref.IsValid() || ref.Kind() != reflect.Pointer || ref.IsNil() {
		return nil, fmt.Errorf("native invocation is invalid")
	}
	invocation, ok := ref.Interface().(*Invocation)
	if !ok {
		return nil, fmt.Errorf("native invocation has type %s", ref.Type())
	}
	return invocation, nil
}

func reflectedValue(value any) (reflect.Value, bool) {
	ref, ok := value.(reflect.Value)
	return ref, ok && ref.IsValid()
}

func newValue(typeKey string) (reflect.Value, error) {
	typeValue, err := typeForKey(typeKey)
	if err != nil {
		return reflect.Value{}, err
	}
	return reflect.New(typeValue).Elem(), nil
}

func typeForKey(typeKey string) (reflect.Type, error) {
	if len(typeKey) >= 2 && typeKey[:2] == "[]" {
		element, err := typeForKey(typeKey[2:])
		if err != nil {
			return nil, err
		}
		return reflect.SliceOf(element), nil
	}
	switch typeKey {
	case "bool":
		return reflect.TypeFor[bool](), nil
	case "int":
		return reflect.TypeFor[int](), nil
	case "int8":
		return reflect.TypeFor[int8](), nil
	case "int16":
		return reflect.TypeFor[int16](), nil
	case "int32":
		return reflect.TypeFor[int32](), nil
	case "int64":
		return reflect.TypeFor[int64](), nil
	case "uint":
		return reflect.TypeFor[uint](), nil
	case "uint8":
		return reflect.TypeFor[uint8](), nil
	case "uint16":
		return reflect.TypeFor[uint16](), nil
	case "uint32":
		return reflect.TypeFor[uint32](), nil
	case "uint64":
		return reflect.TypeFor[uint64](), nil
	case "uintptr":
		return reflect.TypeFor[uintptr](), nil
	case "float32":
		return reflect.TypeFor[float32](), nil
	case "float64":
		return reflect.TypeFor[float64](), nil
	case "complex64":
		return reflect.TypeFor[complex64](), nil
	case "complex128":
		return reflect.TypeFor[complex128](), nil
	case "string":
		return reflect.TypeFor[string](), nil
	case "interface":
		return reflect.TypeFor[any](), nil
	case "error":
		return reflect.TypeFor[error](), nil
	default:
		return nil, fmt.Errorf("unsupported native type %s", typeKey)
	}
}

func convertedValue(value reflect.Value, target reflect.Type, index int) (reflect.Value, error) {
	if value.IsValid() && value.Type() == reflect.TypeFor[nativeNil]() && nilableType(target) {
		return reflect.Zero(target), nil
	}
	if value.IsValid() && value.Type() == reflect.TypeFor[*CallbackToken]() && target.Kind() == reflect.Func {
		return MakeCallback(target, value.Interface().(*CallbackToken))
	}
	if value.IsValid() && value.Type() == reflect.TypeFor[*CallbackToken]() && target.Kind() == reflect.Interface {
		return MakeInterfaceProxy(target, value.Interface().(*CallbackToken))
	}
	if value.Type().AssignableTo(target) {
		return value, nil
	}
	if value.Type().ConvertibleTo(target) {
		return value.Convert(target), nil
	}
	return reflect.Value{}, fmt.Errorf("argument %d has type %s, want %s", index, value.Type(), target)
}

func nilableType(value reflect.Type) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return true
	default:
		return false
	}
}

func convertedArguments(function reflect.Type, arguments []ValueRef, slice bool) ([]ValueRef, error) {
	if slice {
		if !function.IsVariadic() {
			return nil, fmt.Errorf("CallSlice requires a variadic function")
		}
		if len(arguments) != function.NumIn() {
			return nil, fmt.Errorf("got %d arguments, want %d", len(arguments), function.NumIn())
		}
	} else if !function.IsVariadic() && len(arguments) != function.NumIn() {
		return nil, fmt.Errorf("got %d arguments, want %d", len(arguments), function.NumIn())
	} else if function.IsVariadic() && len(arguments) < function.NumIn()-1 {
		return nil, fmt.Errorf("got %d arguments, want at least %d", len(arguments), function.NumIn()-1)
	}
	result := make([]ValueRef, len(arguments))
	for index, argument := range arguments {
		if !argument.IsValid() {
			return nil, fmt.Errorf("argument %d is invalid", index)
		}
		target := invocationArgumentType(function, index, slice)
		converted, err := convertedValue(argument, target, index)
		if err != nil {
			return nil, err
		}
		result[index] = converted
	}
	return result, nil
}

func invocationArgumentType(function reflect.Type, index int, slice bool) reflect.Type {
	if !slice && function.IsVariadic() && index >= function.NumIn()-1 {
		return function.In(function.NumIn() - 1).Elem()
	}
	return function.In(index)
}

func validateCall(function reflect.Type, arguments []ValueRef, slice bool) error {
	if slice {
		return validateSliceCall(function, arguments)
	}
	if !function.IsVariadic() {
		if len(arguments) != function.NumIn() {
			return fmt.Errorf("got %d arguments, want %d", len(arguments), function.NumIn())
		}
		for index, argument := range arguments {
			if err := validateArgument(argument, function.In(index), index); err != nil {
				return err
			}
		}
		return nil
	}
	minimum := function.NumIn() - 1
	if len(arguments) < minimum {
		return fmt.Errorf("got %d arguments, want at least %d", len(arguments), minimum)
	}
	for index := 0; index < minimum; index++ {
		if err := validateArgument(arguments[index], function.In(index), index); err != nil {
			return err
		}
	}
	element := function.In(function.NumIn() - 1).Elem()
	for index := minimum; index < len(arguments); index++ {
		if err := validateArgument(arguments[index], element, index); err != nil {
			return err
		}
	}
	return nil
}

func validateSliceCall(function reflect.Type, arguments []ValueRef) error {
	if !function.IsVariadic() {
		return fmt.Errorf("CallSlice requires a variadic function")
	}
	if len(arguments) != function.NumIn() {
		return fmt.Errorf("got %d arguments, want %d", len(arguments), function.NumIn())
	}
	for index, argument := range arguments {
		if err := validateArgument(argument, function.In(index), index); err != nil {
			return err
		}
	}
	return nil
}

func validateArgument(argument ValueRef, parameter reflect.Type, index int) error {
	if !argument.IsValid() {
		return fmt.Errorf("argument %d is invalid", index)
	}
	if !argument.Type().AssignableTo(parameter) {
		return fmt.Errorf("argument %d has type %s, want %s", index, argument.Type(), parameter)
	}
	return nil
}

func invoke(function reflect.Value, arguments []ValueRef, slice bool) (result CallResult) {
	completed := false
	defer func() {
		if completed {
			return
		}
		recovered := recover()
		if signal, ok := recovered.(exitSignal); ok {
			result.Exited = true
			result.ExitCode = signal.code
			return
		}
		result.Panicked = true
		result.PanicValue = recovered
	}()
	if slice {
		result.Values = function.CallSlice(arguments)
	} else {
		result.Values = function.Call(arguments)
	}
	completed = true
	return result
}

func exitAdapter(code int) {
	panic(exitSignal{code: code})
}

func MatchEmbeddedFile(pattern, name string) bool {
	pattern, all := strings.CutPrefix(pattern, "all:")
	for {
		if matched, _ := path.Match(pattern, name); matched {
			return true
		}
		last := strings.LastIndexByte(name, '/')
		if last < 0 || last+1 >= len(name) {
			return false
		}
		if !all && (name[last+1] == '.' || name[last+1] == '_') {
			return false
		}
		name = name[:last]
	}
}

func ReadEmbeddedFile(directory, name string) (string, string) {
	if !fs.ValidPath(name) || name == "." {
		return "", "invalid embedded file path outside package directory: " + name
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return "", err.Error()
	}
	defer root.Close()
	for current := name; current != "."; current = path.Dir(current) {
		info, err := root.Lstat(current)
		if err != nil {
			return "", err.Error()
		}
		if current == name && !info.Mode().IsRegular() || current != name && !info.IsDir() {
			return "", "cannot embed irregular file " + current
		}
	}
	file, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return "", err.Error()
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err.Error()
	}
	if !info.Mode().IsRegular() {
		return "", "cannot embed irregular file " + name
	}
	return readEmbeddedContents(file, info.Size())
}

func readEmbeddedContents(source io.Reader, size int64) (string, string) {
	if size >= 32<<10 {
		var output strings.Builder
		output.Grow(int(min(size, 64<<20)))
		if _, err := io.Copy(&output, source); err != nil {
			return "", err.Error()
		}
		return output.String(), ""
	}
	data, err := io.ReadAll(source)
	if err != nil {
		return "", err.Error()
	}
	return string(data), ""
}
