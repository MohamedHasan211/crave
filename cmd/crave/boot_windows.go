//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	shcore = syscall.NewLazyDLL("shcore.dll")

	procSetCtx        = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetAware      = user32.NewProc("SetProcessDPIAware")
	procSetAwareSh    = shcore.NewProc("SetProcessDpiAwareness")
	procGetDpiSystem  = user32.NewProc("GetDpiForSystem")
	procGetMetrics    = user32.NewProc("GetSystemMetrics")
	procSysParams     = user32.NewProc("SystemParametersInfoW")
	procGetWindowRect = user32.NewProc("GetWindowRect")
	procSetWindowPos  = user32.NewProc("SetWindowPos")
)

type rect struct{ Left, Top, Right, Bottom int32 }

// setDPIAware: من غيرها ويندوز بيكبّر الصورة كلها وتبقى ضبابية،
// والنافذة تطلع أكبر من الشاشة على لابتوب ب ١٢٥٪ أو ١٥٠٪.
func setDPIAware() {
	// per-monitor v2 (ويندوز ١٠ إصدار ١٧٠٣ وطالع): القيمة -4
	if procSetCtx.Find() == nil {
		if r, _, _ := procSetCtx.Call(^uintptr(3)); r != 0 {
			bootLog("dpi: per-monitor v2")
			return
		}
	}
	if procSetAwareSh.Find() == nil {
		if r, _, _ := procSetAwareSh.Call(2); r == 0 {
			bootLog("dpi: per-monitor (shcore)")
			return
		}
	}
	if r, _, _ := procSetAware.Call(); r != 0 {
		bootLog("dpi: system aware")
		return
	}
	bootLog("dpi: could not set awareness")
}

func dpi() int {
	if procGetDpiSystem.Find() == nil {
		if r, _, _ := procGetDpiSystem.Call(); r >= 96 && r < 400 {
			return int(r)
		}
	}
	return 96
}

func primaryScreen() (int, int) {
	w, _, _ := procGetMetrics.Call(0) // SM_CXSCREEN
	h, _, _ := procGetMetrics.Call(1) // SM_CYSCREEN
	return int(int32(w)), int(int32(h))
}

// workArea: الشاشة من غير شريط المهام.
func workArea() (int, int) {
	var r rect
	ret, _, _ := procSysParams.Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0) // SPI_GETWORKAREA
	if ret == 0 || r.Right <= r.Left || r.Bottom <= r.Top {
		return primaryScreen()
	}
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

func screenInfo() string {
	sw, sh := primaryScreen()
	aw, ah := workArea()
	return fmt.Sprintf("screen %dx%d, work %dx%d, dpi %d", sw, sh, aw, ah, dpi())
}

// windowSize: نافذة بتدخل في الشاشة دايمًا، وبالكبر المريح لو الشاشة كبيرة.
func windowSize() (int, int) {
	aw, ah := workArea()
	d := dpi()
	want := func(css int) int { return css * d / 96 }
	w := want(1120)
	if w > aw-40 {
		w = aw - 40
	}
	h := want(780)
	if h > ah-40 {
		h = ah - 40
	}
	if w < 640 {
		w = aw
	}
	if h < 460 {
		h = ah
	}
	bootLog("window: %dx%d (css %dx%d at dpi %d)", w, h, w*96/d, h*96/d, d)
	return w, h
}
