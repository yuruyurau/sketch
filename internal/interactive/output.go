package interactive

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/selector"
)

func OutputSelected(cfg config.Config) {
	for {
		items := selector.SelectOutput(cfg)
		if len(items) == 0 {
			return
		}
		for _, item := range items {
			if item.IsDir {
				openFolder(item.Path)
			} else {
				openFile(cfg, item.Path)
			}
		}
	}
}

func openFolder(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}

func openFile(cfg config.Config, path string) {
	ext := strings.ToLower(filepath.Ext(path))

	if (ext == ".html" || ext == ".htm") && cfg.Server.Browser.Path != "" && config.FileExists(cfg.Server.Browser.Path) {
		openWithBrowser(cfg.Server.Browser, path)
		return
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}

func openWithBrowser(browser config.BrowserConfig, path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		args := append([]string{"-g", "-a", browser.Path}, browser.Args...)
		args = append(args, path)
		cmd = exec.Command("open", args...)
	default:
		args := append(browser.Args, path)
		cmd = exec.Command(browser.Path, args...)
	}
	_ = cmd.Start()
}
