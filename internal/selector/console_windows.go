//go:build windows

package selector

import "syscall"

// ensureUTF8Console temporarily sets the console output code page to UTF-8 (65001)
// so that cmd.exe can correctly echo non-ASCII environment variables.
// It returns a function that restores the previous code page.
func ensureUTF8Console() func() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getCP := kernel32.NewProc("GetConsoleOutputCP")
	setCP := kernel32.NewProc("SetConsoleOutputCP")

	prevCP, _, _ := getCP.Call()
	if prevCP == 0 || prevCP == 65001 {
		return func() {}
	}

	setCP.Call(65001)
	return func() {
		setCP.Call(prevCP)
	}
}
