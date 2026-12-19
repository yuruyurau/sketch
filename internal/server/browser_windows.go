//go:build windows

package server

import (
	"runtime"
	"syscall"
	"time"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
)

func getForegroundWindow() uintptr {
	ret, _, _ := procGetForegroundWindow.Call()
	return ret
}

func forceForegroundWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	fg := getForegroundWindow()
	if fg == hwnd {
		return
	}

	fgThread, _, _ := procGetWindowThreadProcessId.Call(fg, 0)
	targetThread, _, _ := procGetWindowThreadProcessId.Call(hwnd, 0)
	curThread, _, _ := procGetCurrentThreadId.Call()

	if fgThread != 0 && fgThread != curThread {
		procAttachThreadInput.Call(curThread, fgThread, 1)
		defer procAttachThreadInput.Call(curThread, fgThread, 0)
	}
	if targetThread != 0 && targetThread != curThread && targetThread != fgThread {
		procAttachThreadInput.Call(curThread, targetThread, 1)
		defer procAttachThreadInput.Call(curThread, targetThread, 0)
	}

	procSetForegroundWindow.Call(hwnd)
}

func keepFocus(startBrowser func() error) error {
	prevHwnd := getForegroundWindow()

	if err := startBrowser(); err != nil {
		return err
	}

	if prevHwnd == 0 {
		return nil
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	stolen := false
	deadline := time.Now().Add(3000 * time.Millisecond)

	for time.Now().Before(deadline) {
		time.Sleep(30 * time.Millisecond)
		cur := getForegroundWindow()
		if cur != 0 && cur != prevHwnd {
			forceForegroundWindow(prevHwnd)
			if !stolen {
				stolen = true
				shortDeadline := time.Now().Add(400 * time.Millisecond)
				if shortDeadline.Before(deadline) {
					deadline = shortDeadline
				}
			}
		}
	}

	return nil
}
