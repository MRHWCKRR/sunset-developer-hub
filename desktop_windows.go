//go:build windows

package main

import (
	webview "github.com/jchv/go-webview2"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func desktopRun(url string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cache, e := os.UserCacheDir()
	if e != nil {
		cache = os.TempDir()
	}
	path := filepath.Join(cache, "SunsetDeveloperHub", "WebView2")
	w := webview.NewWithOptions(webview.WebViewOptions{Debug: false, AutoFocus: true, DataPath: path, WindowOptions: webview.WindowOptions{Title: "Sunset Developer Hub", Width: 1440, Height: 900, Center: true}})
	if w == nil {
		msg, _ := syscall.UTF16PtrFromString("Microsoft Edge WebView2 Runtime is required. Install it from Microsoft, then relaunch Sunset Developer Hub.")
		title, _ := syscall.UTF16PtrFromString("Sunset Developer Hub")
		syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
		return
	}
	defer w.Destroy()
	w.SetSize(900, 600, webview.HintMin)
	w.Navigate(url)
	w.Run()
}
func browserRun(url string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}
