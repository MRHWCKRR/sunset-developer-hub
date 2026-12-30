//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework Cocoa -framework WebKit -mmacosx-version-min=13.0
#include <stdlib.h>
void sunset_run(const char *url);
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// Cocoa must own the process's initial OS thread, not a goroutine's later thread.
func init() { runtime.LockOSThread() }

func desktopRun(url string) {
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))
	C.sunset_run(cURL)
}
