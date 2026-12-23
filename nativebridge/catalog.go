package nativebridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"math"
	"net/netip"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type catalogPointer struct {
	value byte
}

type catalogLockerProxy struct {
	token *CallbackToken
}

type catalogReaderProxy struct {
	token *CallbackToken
}

type catalogWriterProxy struct {
	token *CallbackToken
}

var catalogPointers struct {
	sync.Mutex
	values map[string]*catalogPointer
}

var programExecutable struct {
	sync.RWMutex
	value string
}

func SetProgramExecutable(value string) {
	programExecutable.Lock()
	programExecutable.value = value
	programExecutable.Unlock()
}

func ProgramExecutable() (string, error) {
	programExecutable.RLock()
	value := programExecutable.value
	programExecutable.RUnlock()
	if value != "" {
		return value, nil
	}
	return os.Executable()
}

func ResetCatalog() {
	defaultRegistry.Lock()
	defaultRegistry.value = &Registry{
		functions: make(map[CallID]reflect.Value),
		names:     make(map[CallID]string),
	}
	defaultRegistry.Unlock()
	nativeGlobals.Lock()
	nativeGlobals.values = nil
	nativeGlobals.Unlock()
	nativeTypes.Lock()
	nativeTypes.values = nil
	nativeTypes.Unlock()
	aggregateTypes.Lock()
	aggregateTypes.values = nil
	aggregateTypes.Unlock()
	interfaceProxies.Lock()
	interfaceProxies.values = nil
	interfaceProxies.Unlock()
	catalogPointers.Lock()
	catalogPointers.values = nil
	catalogPointers.Unlock()
}

func NewPointerIdentity(root int, projection string) any {
	if root < 0 {
		return reflect.ValueOf((*catalogPointer)(nil))
	}
	key := strconv.Itoa(root) + ":" + projection
	catalogPointers.Lock()
	defer catalogPointers.Unlock()
	if catalogPointers.values == nil {
		catalogPointers.values = make(map[string]*catalogPointer)
	}
	value := catalogPointers.values[key]
	if value == nil {
		value = &catalogPointer{}
		catalogPointers.values[key] = value
	}
	return reflect.ValueOf(value)
}

func (value *catalogLockerProxy) Lock() {
	InvokeCallback(value.token, "Lock", nil, nil)
}

func (value *catalogLockerProxy) Unlock() {
	InvokeCallback(value.token, "Unlock", nil, nil)
}

func (value *catalogReaderProxy) Read(buffer []byte) (int, error) {
	results := InvokeCallback(
		value.token,
		"Read",
		Values(buffer),
		[]reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[error]()},
	)
	return CallbackValue[int](results, 0), CallbackValue[error](results, 1)
}

func (value *catalogWriterProxy) Write(buffer []byte) (int, error) {
	results := InvokeCallback(
		value.token,
		"Write",
		Values(buffer),
		[]reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[error]()},
	)
	return CallbackValue[int](results, 0), CallbackValue[error](results, 1)
}

func CatalogRegisterProxy(importPath string, name string) bool {
	switch importPath + "\x00" + name {
	case "io\x00Reader":
		return RegisterInterfaceProxy((*io.Reader)(nil), func(token *CallbackToken) (ValueRef, error) {
			return reflect.ValueOf(&catalogReaderProxy{token: token}), nil
		}) == nil
	case "io\x00Writer":
		return RegisterInterfaceProxy((*io.Writer)(nil), func(token *CallbackToken) (ValueRef, error) {
			return reflect.ValueOf(&catalogWriterProxy{token: token}), nil
		}) == nil
	case "sync\x00Locker":
		return RegisterInterfaceProxy((*sync.Locker)(nil), func(token *CallbackToken) (ValueRef, error) {
			return reflect.ValueOf(&catalogLockerProxy{token: token}), nil
		}) == nil
	default:
		return false
	}
}

var catalogFunctions = map[string]map[string]any{
	"bytes": {
		"Compare":         bytes.Compare,
		"Contains":        bytes.Contains,
		"Count":           bytes.Count,
		"Equal":           bytes.Equal,
		"FieldsFuncSeq":   bytes.FieldsFuncSeq,
		"FieldsSeq":       bytes.FieldsSeq,
		"HasPrefix":       bytes.HasPrefix,
		"HasSuffix":       bytes.HasSuffix,
		"Index":           bytes.Index,
		"IndexByte":       bytes.IndexByte,
		"Join":            bytes.Join,
		"Lines":           bytes.Lines,
		"NewBuffer":       bytes.NewBuffer,
		"NewBufferString": bytes.NewBufferString,
		"NewReader":       bytes.NewReader,
		"Repeat":          bytes.Repeat,
		"ReplaceAll":      bytes.ReplaceAll,
		"Split":           bytes.Split,
		"SplitAfterSeq":   bytes.SplitAfterSeq,
		"SplitSeq":        bytes.SplitSeq,
		"TrimSpace":       bytes.TrimSpace,
	},
	"context": {
		"Background":      context.Background,
		"Cause":           context.Cause,
		"TODO":            context.TODO,
		"WithCancel":      context.WithCancel,
		"WithCancelCause": context.WithCancelCause,
		"WithDeadline":    context.WithDeadline,
		"WithTimeout":     context.WithTimeout,
		"WithValue":       context.WithValue,
	},
	"crypto/sha256": {
		"New": sha256.New,
	},
	"embed": nil,
	"errors": {
		"As":     errors.As,
		"Is":     errors.Is,
		"Join":   errors.Join,
		"New":    errors.New,
		"Unwrap": errors.Unwrap,
	},
	"fmt": {
		"Errorf":   fmt.Errorf,
		"Fprint":   fmt.Fprint,
		"Fprintf":  fmt.Fprintf,
		"Fprintln": fmt.Fprintln,
		"Print":    fmt.Print,
		"Printf":   fmt.Printf,
		"Println":  fmt.Println,
		"Sprint":   fmt.Sprint,
		"Sprintf":  fmt.Sprintf,
		"Sprintln": fmt.Sprintln,
	},
	"hash": nil,
	"io": {
		"Copy":        io.Copy,
		"CopyN":       io.CopyN,
		"ReadAll":     io.ReadAll,
		"ReadFull":    io.ReadFull,
		"WriteString": io.WriteString,
	},
	"io/fs": nil,
	"iter":  nil,
	"maps":  nil,
	"math": {
		"Abs":             math.Abs,
		"Ceil":            math.Ceil,
		"Copysign":        math.Copysign,
		"Cos":             math.Cos,
		"Exp":             math.Exp,
		"Float32bits":     math.Float32bits,
		"Float32frombits": math.Float32frombits,
		"Float64bits":     math.Float64bits,
		"Float64frombits": math.Float64frombits,
		"Floor":           math.Floor,
		"Hypot":           math.Hypot,
		"Inf":             math.Inf,
		"IsInf":           math.IsInf,
		"IsNaN":           math.IsNaN,
		"Log":             math.Log,
		"Log10":           math.Log10,
		"Log2":            math.Log2,
		"Max":             math.Max,
		"Min":             math.Min,
		"Mod":             math.Mod,
		"NaN":             math.NaN,
		"Pow":             math.Pow,
		"Round":           math.Round,
		"RoundToEven":     math.RoundToEven,
		"Sin":             math.Sin,
		"Sqrt":            math.Sqrt,
		"Tan":             math.Tan,
		"Trunc":           math.Trunc,
	},
	"net/netip": {
		"MustParseAddr": netip.MustParseAddr,
	},
	"os": {
		"Environ":      os.Environ,
		"Executable":   ProgramExecutable,
		"Getenv":       os.Getenv,
		"Getpid":       os.Getpid,
		"Getwd":        os.Getwd,
		"IsExist":      os.IsExist,
		"IsNotExist":   os.IsNotExist,
		"IsPermission": os.IsPermission,
		"IsTimeout":    os.IsTimeout,
		"Link":         os.Link,
		"LookupEnv":    os.LookupEnv,
		"Mkdir":        os.Mkdir,
		"MkdirAll":     os.MkdirAll,
		"Open":         os.Open,
		"ReadDir":      os.ReadDir,
		"ReadFile":     os.ReadFile,
		"Remove":       os.Remove,
		"RemoveAll":    os.RemoveAll,
		"Rename":       os.Rename,
		"Stat":         os.Stat,
		"Symlink":      os.Symlink,
		"TempDir":      os.TempDir,
		"WriteFile":    os.WriteFile,
	},
	"os/exec": {
		"Command":        exec.Command,
		"CommandContext": exec.CommandContext,
		"LookPath":       exec.LookPath,
	},
	"path": {
		"Base":  path.Base,
		"Clean": path.Clean,
		"Dir":   path.Dir,
		"Ext":   path.Ext,
		"IsAbs": path.IsAbs,
		"Join":  path.Join,
		"Match": path.Match,
		"Split": path.Split,
	},
	"path/filepath": {
		"Abs":          filepath.Abs,
		"Base":         filepath.Base,
		"Clean":        filepath.Clean,
		"Dir":          filepath.Dir,
		"EvalSymlinks": filepath.EvalSymlinks,
		"Ext":          filepath.Ext,
		"IsAbs":        filepath.IsAbs,
		"Join":         filepath.Join,
	},
	"reflect": {
		"ValueOf": reflect.ValueOf,
	},
	"runtime": {
		"Gosched": runtime.Gosched,
		"Stack":   runtime.Stack,
	},
	"slices": nil,
	"strconv": {
		"Atoi":        strconv.Atoi,
		"FormatBool":  strconv.FormatBool,
		"FormatFloat": strconv.FormatFloat,
		"FormatInt":   strconv.FormatInt,
		"FormatUint":  strconv.FormatUint,
		"Itoa":        strconv.Itoa,
		"ParseBool":   strconv.ParseBool,
		"ParseFloat":  strconv.ParseFloat,
		"ParseInt":    strconv.ParseInt,
		"ParseUint":   strconv.ParseUint,
		"Quote":       strconv.Quote,
		"Unquote":     strconv.Unquote,
	},
	"strings": {
		"Compare":       strings.Compare,
		"Contains":      strings.Contains,
		"ContainsAny":   strings.ContainsAny,
		"ContainsRune":  strings.ContainsRune,
		"Count":         strings.Count,
		"Cut":           strings.Cut,
		"CutPrefix":     strings.CutPrefix,
		"CutSuffix":     strings.CutSuffix,
		"EqualFold":     strings.EqualFold,
		"Fields":        strings.Fields,
		"FieldsFunc":    strings.FieldsFunc,
		"FieldsFuncSeq": strings.FieldsFuncSeq,
		"FieldsSeq":     strings.FieldsSeq,
		"HasPrefix":     strings.HasPrefix,
		"HasSuffix":     strings.HasSuffix,
		"Index":         strings.Index,
		"IndexAny":      strings.IndexAny,
		"IndexByte":     strings.IndexByte,
		"IndexFunc":     strings.IndexFunc,
		"IndexRune":     strings.IndexRune,
		"Join":          strings.Join,
		"LastIndex":     strings.LastIndex,
		"Lines":         strings.Lines,
		"Map":           strings.Map,
		"NewReader":     strings.NewReader,
		"Repeat":        strings.Repeat,
		"Replace":       strings.Replace,
		"ReplaceAll":    strings.ReplaceAll,
		"Split":         strings.Split,
		"SplitAfterSeq": strings.SplitAfterSeq,
		"SplitN":        strings.SplitN,
		"SplitSeq":      strings.SplitSeq,
		"ToLower":       strings.ToLower,
		"ToUpper":       strings.ToUpper,
		"Trim":          strings.Trim,
		"TrimLeft":      strings.TrimLeft,
		"TrimPrefix":    strings.TrimPrefix,
		"TrimRight":     strings.TrimRight,
		"TrimSpace":     strings.TrimSpace,
		"TrimSuffix":    strings.TrimSuffix,
	},
	"sync": {
		"NewCond": sync.NewCond,
	},
	"sync/atomic": nil,
	"syscall": {
		"Kill": syscall.Kill,
	},
	"time": {
		"After":         time.After,
		"Now":           time.Now,
		"ParseDuration": time.ParseDuration,
		"Unix":          time.Unix,
		"Since":         time.Since,
		"Sleep":         time.Sleep,
		"Until":         time.Until,
	},
}

func CatalogSupportsPackage(importPath string) bool {
	_, ok := catalogFunctions[importPath]
	return ok
}

func CatalogBind(
	id uint32,
	importPath string,
	symbol string,
	receiverName string,
	receiverPointer bool,
	typeArguments string,
	exit bool,
) bool {
	if typeArguments != "" {
		return false
	}
	var function any
	if exit {
		if importPath != "os" || symbol != "Exit" || receiverName != "" {
			return false
		}
		function = exitAdapter
	} else if receiverName == "" {
		function = catalogFunctions[importPath][symbol]
	} else {
		function = catalogMethod(importPath, receiverName, receiverPointer, symbol)
	}
	if function == nil {
		return false
	}
	value := reflect.ValueOf(function)
	defaultRegistry.Lock()
	defer defaultRegistry.Unlock()
	if defaultRegistry.value == nil {
		defaultRegistry.value = &Registry{
			functions: make(map[CallID]reflect.Value),
			names:     make(map[CallID]string),
		}
	}
	if defaultRegistry.value.functions == nil {
		defaultRegistry.value.functions = make(map[CallID]reflect.Value)
	}
	if defaultRegistry.value.names == nil {
		defaultRegistry.value.names = make(map[CallID]string)
	}
	callID := CallID(id)
	if _, exists := defaultRegistry.value.functions[callID]; exists {
		return false
	}
	defaultRegistry.value.functions[callID] = value
	receiver := ""
	if receiverName != "" {
		receiver = receiverName + "."
	}
	defaultRegistry.value.names[callID] = importPath + "." + receiver + symbol
	return true
}

func catalogMethod(importPath string, receiverName string, receiverPointer bool, symbol string) any {
	key := importPath + "\x00" + receiverName + "\x00" + symbol
	switch key {
	case "bytes\x00Buffer\x00Bytes":
		if receiverPointer {
			return (*bytes.Buffer).Bytes
		}
	case "context\x00Context\x00Done":
		if !receiverPointer {
			return context.Context.Done
		}
	case "context\x00Context\x00Err":
		if !receiverPointer {
			return context.Context.Err
		}
	case "hash\x00Hash\x00Sum":
		if !receiverPointer {
			return hash.Hash.Sum
		}
	case "io/fs\x00DirEntry\x00Name":
		if !receiverPointer {
			return fs.DirEntry.Name
		}
	case "io/fs\x00FileInfo\x00IsDir":
		if !receiverPointer {
			return fs.FileInfo.IsDir
		}
	case "io/fs\x00FileInfo\x00Mode":
		if !receiverPointer {
			return fs.FileInfo.Mode
		}
	case "io/fs\x00FileMode\x00IsRegular":
		if !receiverPointer {
			return fs.FileMode.IsRegular
		}
	case "os\x00File\x00Close":
		if receiverPointer {
			return (*os.File).Close
		}
	case "os\x00File\x00Name":
		if receiverPointer {
			return (*os.File).Name
		}
	case "os\x00File\x00Read":
		if receiverPointer {
			return (*os.File).Read
		}
	case "os\x00File\x00Stat":
		if receiverPointer {
			return (*os.File).Stat
		}
	case "os\x00File\x00Write":
		if receiverPointer {
			return (*os.File).Write
		}
	case "os\x00File\x00WriteString":
		if receiverPointer {
			return (*os.File).WriteString
		}
	case "os\x00ProcessState\x00ExitCode":
		if receiverPointer {
			return (*os.ProcessState).ExitCode
		}
	case "os/exec\x00Cmd\x00Run":
		if receiverPointer {
			return (*exec.Cmd).Run
		}
	case "reflect\x00Value\x00Pointer":
		if !receiverPointer {
			return reflect.Value.Pointer
		}
	case "sync\x00Cond\x00Broadcast":
		if receiverPointer {
			return (*sync.Cond).Broadcast
		}
	case "sync\x00Cond\x00Wait":
		if receiverPointer {
			return (*sync.Cond).Wait
		}
	case "sync\x00Locker\x00Lock":
		if !receiverPointer {
			return sync.Locker.Lock
		}
	case "sync\x00Locker\x00Unlock":
		if !receiverPointer {
			return sync.Locker.Unlock
		}
	case "sync\x00Mutex\x00Lock":
		if receiverPointer {
			return (*sync.Mutex).Lock
		}
	case "sync\x00Mutex\x00Unlock":
		if receiverPointer {
			return (*sync.Mutex).Unlock
		}
	case "sync\x00WaitGroup\x00Add":
		if receiverPointer {
			return (*sync.WaitGroup).Add
		}
	case "sync\x00WaitGroup\x00Done":
		if receiverPointer {
			return (*sync.WaitGroup).Done
		}
	case "sync\x00WaitGroup\x00Wait":
		if receiverPointer {
			return (*sync.WaitGroup).Wait
		}
	case "sync/atomic\x00Value\x00Load":
		if receiverPointer {
			return (*atomic.Value).Load
		}
	case "sync/atomic\x00Value\x00Store":
		if receiverPointer {
			return (*atomic.Value).Store
		}
	case "time\x00Time\x00UnixNano":
		if !receiverPointer {
			return time.Time.UnixNano
		}
	}
	return nil
}

func CatalogRegisterType(key string, importPath string, name string) bool {
	prototype := catalogType(importPath, name)
	if prototype == nil {
		return false
	}
	return RegisterNativeType(key, prototype) == nil
}

func CatalogRegisterAggregate(key string, typeKeys string, tags string) bool {
	typeValues := strings.Split(typeKeys, "\n")
	tagValues := strings.Split(tags, "\n")
	if len(typeValues) == 0 || len(typeValues) != len(tagValues) {
		return false
	}
	fields := make([]reflect.StructField, len(typeValues))
	for index, typeKey := range typeValues {
		typeValue, err := typeForKey(typeKey)
		if err != nil {
			return false
		}
		fields[index] = reflect.StructField{
			Name: fmt.Sprintf("F%d", index),
			Type: typeValue,
			Tag:  reflect.StructTag(tagValues[index]),
		}
	}
	typeValue := reflect.StructOf(fields)
	return RegisterAggregateType(key, reflect.Zero(typeValue).Interface()) == nil
}

func catalogType(importPath string, name string) any {
	switch importPath + "\x00" + name {
	case "bytes\x00Buffer":
		return bytes.Buffer{}
	case "bytes\x00Reader":
		return bytes.Reader{}
	case "io/fs\x00FileMode":
		return fs.FileMode(0)
	case "net/netip\x00Addr":
		return netip.Addr{}
	case "os\x00File":
		return os.File{}
	case "os\x00LinkError":
		return os.LinkError{}
	case "os\x00PathError":
		return os.PathError{}
	case "os\x00ProcAttr":
		return os.ProcAttr{}
	case "os\x00Process":
		return os.Process{}
	case "os\x00ProcessState":
		return os.ProcessState{}
	case "os\x00Root":
		return os.Root{}
	case "os\x00SyscallError":
		return os.SyscallError{}
	case "os/exec\x00Cmd":
		return exec.Cmd{}
	case "reflect\x00MapIter":
		return reflect.MapIter{}
	case "reflect\x00Method":
		return reflect.Method{}
	case "reflect\x00SelectCase":
		return reflect.SelectCase{}
	case "reflect\x00SliceHeader":
		return reflect.SliceHeader{}
	case "reflect\x00StringHeader":
		return reflect.StringHeader{}
	case "reflect\x00StructField":
		return reflect.StructField{}
	case "reflect\x00Value":
		return reflect.Value{}
	case "reflect\x00ValueError":
		return reflect.ValueError{}
	case "runtime\x00BlockProfileRecord":
		return runtime.BlockProfileRecord{}
	case "runtime\x00Cleanup":
		return runtime.Cleanup{}
	case "runtime\x00Frame":
		return runtime.Frame{}
	case "runtime\x00Frames":
		return runtime.Frames{}
	case "runtime\x00Func":
		return runtime.Func{}
	case "runtime\x00MemProfileRecord":
		return runtime.MemProfileRecord{}
	case "runtime\x00MemStats":
		return runtime.MemStats{}
	case "runtime\x00PanicNilError":
		return runtime.PanicNilError{}
	case "runtime\x00Pinner":
		return runtime.Pinner{}
	case "runtime\x00StackRecord":
		return runtime.StackRecord{}
	case "runtime\x00TypeAssertionError":
		return runtime.TypeAssertionError{}
	case "strconv\x00NumError":
		return strconv.NumError{}
	case "strings\x00Builder":
		return strings.Builder{}
	case "strings\x00Reader":
		return strings.Reader{}
	case "strings\x00Replacer":
		return strings.Replacer{}
	case "sync\x00Cond":
		return sync.Cond{}
	case "sync\x00Map":
		return sync.Map{}
	case "sync\x00Mutex":
		return sync.Mutex{}
	case "sync\x00Once":
		return sync.Once{}
	case "sync\x00Pool":
		return sync.Pool{}
	case "sync\x00RWMutex":
		return sync.RWMutex{}
	case "sync\x00WaitGroup":
		return sync.WaitGroup{}
	case "sync/atomic\x00Value":
		return atomic.Value{}
	case "syscall\x00SysProcAttr":
		return syscall.SysProcAttr{}
	case "time\x00Duration":
		return time.Duration(0)
	case "time\x00Month":
		return time.Month(0)
	case "time\x00Weekday":
		return time.Weekday(0)
	case "time\x00Location":
		return time.Location{}
	case "time\x00Time":
		return time.Time{}
	default:
		return nil
	}
}

var catalogGlobals = map[string]map[string]any{
	"bytes": {
		"ErrTooLarge": &bytes.ErrTooLarge,
	},
	"context": {
		"Canceled":         &context.Canceled,
		"DeadlineExceeded": &context.DeadlineExceeded,
	},
	"errors": {
		"ErrUnsupported": &errors.ErrUnsupported,
	},
	"io": {
		"Discard":          &io.Discard,
		"EOF":              &io.EOF,
		"ErrClosedPipe":    &io.ErrClosedPipe,
		"ErrNoProgress":    &io.ErrNoProgress,
		"ErrShortBuffer":   &io.ErrShortBuffer,
		"ErrShortWrite":    &io.ErrShortWrite,
		"ErrUnexpectedEOF": &io.ErrUnexpectedEOF,
	},
	"io/fs": {
		"ErrClosed":     &fs.ErrClosed,
		"ErrExist":      &fs.ErrExist,
		"ErrInvalid":    &fs.ErrInvalid,
		"ErrNotExist":   &fs.ErrNotExist,
		"ErrPermission": &fs.ErrPermission,
		"SkipAll":       &fs.SkipAll,
		"SkipDir":       &fs.SkipDir,
	},
	"os": {
		"Args":                &os.Args,
		"ErrClosed":           &os.ErrClosed,
		"ErrDeadlineExceeded": &os.ErrDeadlineExceeded,
		"ErrExist":            &os.ErrExist,
		"ErrInvalid":          &os.ErrInvalid,
		"ErrNoDeadline":       &os.ErrNoDeadline,
		"ErrNotExist":         &os.ErrNotExist,
		"ErrPermission":       &os.ErrPermission,
		"Interrupt":           &os.Interrupt,
		"Kill":                &os.Kill,
		"Stderr":              &os.Stderr,
		"Stdin":               &os.Stdin,
		"Stdout":              &os.Stdout,
	},
	"os/exec": {
		"ErrDot":       &exec.ErrDot,
		"ErrNotFound":  &exec.ErrNotFound,
		"ErrWaitDelay": &exec.ErrWaitDelay,
	},
	"path": {
		"ErrBadPattern": &path.ErrBadPattern,
	},
	"path/filepath": {
		"ErrBadPattern": &filepath.ErrBadPattern,
		"SkipAll":       &filepath.SkipAll,
		"SkipDir":       &filepath.SkipDir,
	},
	"strconv": {
		"ErrRange":  &strconv.ErrRange,
		"ErrSyntax": &strconv.ErrSyntax,
	},
	"time": {
		"Local": &time.Local,
		"UTC":   &time.UTC,
	},
}

func CatalogRegisterGlobal(id int, importPath string, name string) bool {
	address, ok := catalogGlobals[importPath][name]
	return ok && RegisterNativeGlobalAddress(id, address) == nil
}
