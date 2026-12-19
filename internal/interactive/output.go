package interactive

import (
	"os/exec"
	"runtime"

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
				openFile(item.Path)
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

func openFile(path string) {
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
