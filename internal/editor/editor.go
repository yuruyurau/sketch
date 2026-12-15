package editor

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/util"
)

func StartServerAndEdit(cfg config.Config, target, line, col string) {
	var cmd *exec.Cmd
	if util.IsPortInUse(cfg.Server.Port) {
		fmt.Println(language.T("server.port.inuse", cfg.Server.Port))
		fmt.Printf(language.T("server.port.inuse.anyway"), cfg.Editor)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if answer != "y" && answer != "yes" {
			return
		}
	} else {
		cmd = exec.Command(os.Args[0], "--server", target)
		if err := cmd.Start(); err != nil {
			log.Fatal(err)
		}
		defer func() {
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
		}()
	}

	OpenEditor(ResolveEditor(cfg.Editor), target, line, col)

	// if cmd != nil && cmd.Process != nil {
	// 	log.Printf("ポート %d は閉じられました。", cfg.Server.Port)
	// }
}

func ResolveEditor(cfgEditor string) string {
	termProgram := os.Getenv("TERM_PROGRAM")

	if os.Getenv("ZED_TERM") == "true" || termProgram == "zed" {
		switch cfgEditor {
		case "zed", "zeditor":
			return cfgEditor
		default:
			return "zed"
		}
	}

	if termProgram == "vscode" {
		switch cfgEditor {
		case "code", "code-insiders":
			return cfgEditor
		default:
			return "code"
		}
	}

	if cfgEditor == "" {
		return "nvim"
	}
	return cfgEditor
}

func OpenEditor(editor, target, line, col string) {
	if editor == "" {
		editor = "nvim"
	}

	var args []string
	switch editor {
	case "nvim", "vim", "vi", "neovide":
		if line != "" {
			if col != "" {
				args = append(args, fmt.Sprintf("+call cursor(%s, %s)", line, col))
			} else {
				args = append(args, "+"+line)
			}
		}
		args = append(args, target)

	case "nano", "fresh", "micro", "edit":
		if line != "" {
			if col != "" {
				args = append(args, "+"+line+","+col)
			} else {
				args = append(args, "+"+line)
			}
		}
		args = append(args, target)

	case "hx", "helix":
		if line != "" {
			loc := target + ":" + line
			if col != "" {
				loc += ":" + col
			}
			args = append(args, loc)
		} else {
			args = append(args, target)
		}

	case "zed", "zeditor":
		args = append(args, "--wait")
		if line != "" {
			loc := target + ":" + line
			if col != "" {
				loc += ":" + col
			}
			args = append(args, loc)
		} else {
			args = append(args, target)
		}

	case "code", "code-insiders":
		args = append(args, "--wait")
		if line != "" {
			loc := target + ":" + line
			if col != "" {
				loc += ":" + col
			}
			args = append(args, "-g", loc)
		} else {
			args = append(args, target)
		}

	default:
		if line != "" {
			args = append(args, "+"+line)
		}
		args = append(args, target)
	}

	editorCmd := exec.Command(editor, args...)
	editorCmd.Stdin, editorCmd.Stdout, editorCmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := editorCmd.Run(); err != nil {
		log.Printf("failed to start editor %q: %v", editor, err)
	}
}
