package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var shFileOperation = syscall.NewLazyDLL("shell32.dll").NewProc("SHFileOperationW")

// SHFILEOPSTRUCTW of the Windows API (the fields in this order; Go aligns them
// the same way as C does on 64 bit).
type shFileOp struct {
	Hwnd         uintptr
	Func         uint32
	From         *uint16
	To           *uint16
	Flags        uint16
	Aborted      int32
	NameMappings uintptr
	Title        *uint16
}

const (
	foDelete          = 0x3
	fofSilent         = 0x4
	fofNoConfirmation = 0x10
	fofAllowUndo      = 0x40   // to the recycle bin
	fofNoErrorUI      = 0x400  // no message boxes for errors
	fofWantNukeWarn   = 0x4000 // ask if it could not go to the recycle bin
)

// trashAvailable: Windows always has the recycle bin.
func trashAvailable() bool { return true }

// moveToTrash moves the entry to the recycle bin. If Windows could not do that,
// it asks before it deletes for good (fofWantNukeWarn), and a "No" leaves the
// entry where it is (Delete looks at that).
func moveToTrash(path string) error {
	from, err := syscall.UTF16FromString(path)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list of names ends with two zeros
	op := shFileOp{
		Func:  foDelete,
		From:  &from[0],
		Flags: fofAllowUndo | fofNoConfirmation | fofNoErrorUI | fofSilent | fofWantNukeWarn,
	}
	result, _, _ := shFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	if result != 0 {
		return fmt.Errorf("recycle bin: error 0x%x", result)
	}
	return nil
}
