package store

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Mixed into every lock, so a program that unlocks whatever it finds with
// Windows' own call alone does not get these.
var lockWord = []byte("Job Hunt keys and passwords, 1")

func blob(b []byte) *windows.DataBlob {
	if len(b) == 0 {
		return &windows.DataBlob{}
	}
	return &windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
}

func taken(out *windows.DataBlob) []byte {
	if out.Data == nil {
		return nil
	}
	b := append([]byte(nil), unsafe.Slice(out.Data, out.Size)...)
	windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return b
}

// systemLocker is Windows' protection for the signed-in account (DPAPI):
// another account, or the file on another computer, can't unlock it.
func systemLocker() *Locker {
	return &Locker{
		Lock: func(b []byte) ([]byte, error) {
			if len(b) == 0 {
				return nil, errors.New("nothing to lock")
			}
			var out windows.DataBlob
			if err := windows.CryptProtectData(blob(b), nil, blob(lockWord), 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
				return nil, err
			}
			return taken(&out), nil
		},
		Unlock: func(b []byte) ([]byte, error) {
			if len(b) == 0 {
				return nil, errors.New("nothing to unlock")
			}
			var out windows.DataBlob
			if err := windows.CryptUnprotectData(blob(b), nil, blob(lockWord), 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
				return nil, err
			}
			return taken(&out), nil
		},
	}
}
