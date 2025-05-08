//go:build windows

package screenshot

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/kbinani/screenshot"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWnd = user32.NewProc("GetForegroundWindow")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
)

type rect struct {
	Left, Top, Right, Bottom int32
}

func CaptureScreenshot() (*ScreenshotHolder, error) {
	hwnd, _, _ := procGetForegroundWnd.Call()
	if hwnd == 0 {
		return nil, fmt.Errorf("failed to get foreground window")
	}

	// Get the window rectangle
	var r rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ret == 0 {
		return nil, fmt.Errorf("failed to get window rect")
	}

	x := int(r.Left)
	y := int(r.Top)
	w := int(r.Right - r.Left)
	h := int(r.Bottom - r.Top)

	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid window size")
	}

	// Use screenshot lib to capture region
	img, err := screenshot.Capture(x, y, w, h)
	if err != nil {
		return nil, err
	}
	return &ScreenshotHolder{
		Image: img,
	}, nil
}
