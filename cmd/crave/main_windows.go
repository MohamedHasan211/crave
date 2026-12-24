//go:build windows

package main

import (
	"fmt"
	"os"

	"crave/internal/server"
	"net"
	"net/http"
	"runtime/debug"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

func messageBox(title, text string) {
	u32 := syscall.NewLazyDLL("user32.dll")
	mb := u32.NewProc("MessageBoxW")
	t, err1 := syscall.UTF16PtrFromString(text)
	ti, err2 := syscall.UTF16PtrFromString(title)
	if err1 != nil || err2 != nil {
		return
	}
	mb.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(ti)), 0x10)
}

func main() {
	// --version and --selftest run without a window, so a build can be checked
	// on a machine with no display and the answer lands in the log.
	for _, a := range os.Args[1:] {
		switch a {
		case "--version", "-v":
			bootLog("version: %s", server.BuildVersion)
			fmt.Println("CRAVE " + server.BuildVersion)
			return
		case "--selftest":
			bootLog("selftest: starting")
			code := server.RunSelfTest()
			bootLog("selftest: exit %d", code)
			os.Exit(code)
		}
	}
	app := server.NewApp(bootLogPath())
	defer func() {
		if r := recover(); r != nil {
			bootLog("PANIC: %v\n%s", r, string(debug.Stack()))
			app.Logf("PANIC: %v\n%s", r, string(debug.Stack()))
			messageBox("CRAVE", "Something broke and the app stopped.\nThe reason is written in:\n"+app.LogPath())
		}
	}()
	setDPIAware()
	bootLog("main: entry")
	app.Logf("windows build starting")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		bootLog("main: listen failed: %v", err)
		app.Logf("listen failed: %v", err)
		messageBox("CRAVE", "I cannot open a local port.\nReason: "+err.Error()+"\n\nالملف:\n"+app.LogPath())
		return
	}
	go http.Serve(ln, app.Handler())
	url := "http://" + ln.Addr().String() + "/"
	bootLog("main: local server %s", url)
	app.Logf("local server: %s", url)

	ww, wh := windowSize()
	bootLog("main: creating window %dx%d", ww, wh)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "CRAVE",
			Width:  uint(ww),
			Height: uint(wh),
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		bootLog("main: webview2 init returned nil (runtime missing?)")
		messageBox("CRAVE", "The app needs the Microsoft Edge WebView2 runtime, which comes with Windows 10 and 11.\n\nIf it is missing, install it from Microsoft's site and open CRAVE again.\n\nLog:\n"+app.LogPath())
		return
	}
	defer w.Destroy()
	bootLog("main: window created, navigating to %s", url)
	// لو الشاشة اتغيّرت (تكبير ويندوز اتغيّر، أو شاشة تانية اتركّبت)
	// النافذة بتتصغّر تاني عشان تفضل جوّه الشاشة.
	go func(hwnd unsafe.Pointer) {
		for range time.Tick(4 * time.Second) {
			aw, ah := workArea()
			var r rect
			if ret, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r))); ret == 0 {
				continue
			}
			ww, hh := int(r.Right-r.Left), int(r.Bottom-r.Top)
			if ww <= aw-8 && hh <= ah-8 && r.Left >= 0 && r.Top >= 0 {
				continue
			}
			nw, nh := ww, hh
			if nw > aw-40 {
				nw = aw - 40
			}
			if nh > ah-40 {
				nh = ah - 40
			}
			nx, ny := int(r.Left), int(r.Top)
			if nx < 0 || nx+nw > aw {
				nx = (aw - nw) / 2
			}
			if ny < 0 || ny+nh > ah {
				ny = (ah - nh) / 2
			}
			bootLog("main: screen changed, refitting window to %dx%d at %d,%d (work %dx%d)", nw, nh, nx, ny, aw, ah)
			procSetWindowPos.Call(uintptr(hwnd), 0, uintptr(nx), uintptr(ny), uintptr(nw), uintptr(nh), 0x0004|0x0010)
		}
	}(w.Window())
	app.Logf("window created, navigating")
	w.Navigate(url)
	w.Run()
	bootLog("main: window closed by user")
	app.Logf("window closed by user")
	fmt.Println("bye")
}
