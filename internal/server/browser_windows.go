//go:build windows

package server

func keepFocus(startBrowser func() error) error {
	return startBrowser()
}
