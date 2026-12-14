//go:build unix

package server

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"
)

type focusTarget struct {
	backend string // "hyprland", "sway", "x11"
	id      string
}

func keepFocus(startBrowser func() error) error {
	var target focusTarget
	if runtime.GOOS == "linux" {
		target = getActiveWindow()
	}

	err := startBrowser()

	if runtime.GOOS == "linux" && target.id != "" {
		go restoreLinuxFocus(target)
	}

	return err
}

func getActiveWindow() focusTarget {
	// Hyprland
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		if _, err := exec.LookPath("hyprctl"); err == nil {
			out, err := exec.Command("hyprctl", "activewindow", "-j").Output()
			if err == nil {
				var res struct {
					Address string `json:"address"`
				}
				if json.Unmarshal(out, &res) == nil && res.Address != "" {
					return focusTarget{backend: "hyprland", id: res.Address}
				}
			}
		}
	}

	// Sway
	if os.Getenv("SWAYSOCK") != "" {
		if _, err := exec.LookPath("swaymsg"); err == nil {
			out, err := exec.Command("swaymsg", "-t", "get_tree").Output()
			if err == nil {
				if id := findFocusedSwayNode(out); id != "" {
					return focusTarget{backend: "sway", id: id}
				}
			}
		}
	}

	// X11 / XWayland
	if _, err := exec.LookPath("xdotool"); err == nil {
		out, err := exec.Command("xdotool", "getactivewindow").Output()
		if err == nil {
			if id := string(bytes.TrimSpace(out)); id != "" {
				return focusTarget{backend: "x11", id: id}
			}
		}
	}

	return focusTarget{}
}

func restoreLinuxFocus(target focusTarget) {
	delays := []time.Duration{200 * time.Millisecond, 400 * time.Millisecond}

	for _, d := range delays {
		time.Sleep(d)
		switch target.backend {
		case "hyprland":
			_ = exec.Command("hyprctl", "dispatch", "focuswindow", "address:"+target.id).Run()
		case "sway":
			_ = exec.Command("swaymsg", "[con_id="+target.id+"]", "focus").Run()
		case "x11":
			_ = exec.Command("xdotool", "windowactivate", "--sync", target.id).Run()
		}
	}
}

func findFocusedSwayNode(treeJSON []byte) string {
	type swayNode struct {
		ID            int64      `json:"id"`
		Focused       bool       `json:"focused"`
		Nodes         []swayNode `json:"nodes"`
		FloatingNodes []swayNode `json:"floating_nodes"`
	}

	var root swayNode
	if err := json.Unmarshal(treeJSON, &root); err != nil {
		return ""
	}

	var walk func(n swayNode) string
	walk = func(n swayNode) string {
		if n.Focused {
			return strconv.FormatInt(n.ID, 10)
		}
		for _, child := range n.Nodes {
			if id := walk(child); id != "" {
				return id
			}
		}
		for _, child := range n.FloatingNodes {
			if id := walk(child); id != "" {
				return id
			}
		}
		return ""
	}

	return walk(root)
}
