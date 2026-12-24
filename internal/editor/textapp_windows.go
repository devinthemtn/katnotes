package editor

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	shellExecuteEx = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW")
	coInitializeEx = syscall.NewLazyDLL("ole32.dll").NewProc("CoInitializeEx")
	coUninitialize = syscall.NewLazyDLL("ole32.dll").NewProc("CoUninitialize")
)

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	hwnd       uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instApp    uintptr
	idList     uintptr
	class      *uint16
	keyClass   uintptr
	hotKey     uint32
	icon       uintptr
	process    uintptr
}

const (
	seeMaskClassName = 0x1
	seeMaskNoAsync   = 0x100 // finish before returning: this thread has no message loop
	seeMaskNoUI      = 0x400 // return errors instead of showing them
	swShowNormal     = 1
	coInitApartment  = 0x2
	coInitNoOLE1DDE  = 0x4
)

// HasTextApp reports whether OpenAsText works on this system.
const HasTextApp = true

// OpenAsText opens path in the user's default app for .txt files, whatever
// path's own extension is (.toml often has no app).
func OpenAsText(path string) error {
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	class, err := syscall.UTF16PtrFromString(".txt")
	if err != nil {
		return err
	}
	// Some apps are started through COM, which is set up per thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := coInitializeEx.Call(0, coInitApartment|coInitNoOLE1DDE); int32(hr) >= 0 {
		defer coUninitialize.Call() //nolint:errcheck // no result
	}
	info := shellExecuteInfo{
		mask:  seeMaskClassName | seeMaskNoAsync | seeMaskNoUI,
		file:  file,
		show:  swShowNormal,
		class: class,
	}
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		return fmt.Errorf("opening %s in the default text app: %w", path, err)
	}
	return nil
}
