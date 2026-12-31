package win

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Shortcuts are made and read by one of Windows' COM objects, ShellLink. COM objects
// have no names for their methods, only a table with the address of each.

var procCoCreateInstance = ole32.NewProc("CoCreateInstance")

var (
	clsidShellLink  = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLink    = windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile  = windows.GUID{Data1: 0x0000010B, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	errAlreadyBegun = windows.Errno(windows.S_FALSE) // COM is already on for this thread, which is fine
)

const (
	clsctxInprocServer = 1
	slgpRawPath        = 4 // the path as it was saved, even if it's gone

	// Places in the tables. Every object has the first two.
	comQueryInterface = 0
	comRelease        = 2
	linkGetPath       = 3 // IShellLinkW
	linkSetPath       = 20
	fileLoad          = 5 // IPersistFile
	fileSave          = 6
)

// comObject points to a COM object, which isn't in Go's memory.
type comObject struct{ p unsafe.Pointer }

// call calls a method. The directive keeps what the arguments point to in place, as for
// the calls in x/sys/windows.
//
//go:uintptrescapes
func (o comObject) call(method int, args ...uintptr) error {
	table := *(*unsafe.Pointer)(o.p)
	address := *(*uintptr)(unsafe.Add(table, uintptr(method)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(address, append([]uintptr{uintptr(o.p)}, args...)...)
	if int32(r) < 0 {
		return windows.Errno(r)
	}
	return nil
}

// withCOM calls do with COM turned on.
func withCOM(do func() error) error {
	// It's turned on for one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && !errors.Is(err, errAlreadyBegun) {
		return err
	}
	defer windows.CoUninitialize()
	return do()
}

// withShellLink calls do with a new ShellLink, and its part for files.
func withShellLink(do func(link, file comObject) error) error {
	return withCOM(func() error { return useShellLink(do) })
}

func useShellLink(do func(link, file comObject) error) error {
	var link, file comObject
	r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidShellLink)), uintptr(unsafe.Pointer(&link.p)))
	if int32(r) < 0 {
		return callErr("CoCreateInstance", windows.Errno(r))
	}
	defer link.call(comRelease)
	if err := link.call(comQueryInterface, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&file.p))); err != nil {
		return err
	}
	defer file.call(comRelease)
	return do(link, file)
}

// CreateShortcut makes a shortcut to a program, over one that's already there. path ends
// in .lnk.
func CreateShortcut(path, exe string) error {
	to, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	at, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return withShellLink(func(link, file comObject) error {
		if err := link.call(linkSetPath, uintptr(unsafe.Pointer(to))); err != nil {
			return err
		}
		return file.call(fileSave, uintptr(unsafe.Pointer(at)), 1)
	})
}

// ShortcutTarget returns what a shortcut opens, even if that's gone.
func ShortcutTarget(path string) (string, error) {
	at, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	target := make([]uint16, windows.MAX_PATH)
	err = withShellLink(func(link, file comObject) error {
		if err := file.call(fileLoad, uintptr(unsafe.Pointer(at)), 0); err != nil {
			return err
		}
		return link.call(linkGetPath, uintptr(unsafe.Pointer(&target[0])), uintptr(len(target)), 0, slgpRawPath)
	})
	return windows.UTF16ToString(target), err
}
