package sheet

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/selector"
)

type sheetOpts struct {
	frames       string
	pixelDensity float64
	geometry     string
	columns      string
	showLabel    bool
	background   string
	fill         string
}

func selectSheetOptions(sketches []string, sketchDir string, defaultPD float64, fzfPreviewSize, fzfPreviewLayout string) *sheetOpts {
	sketchCount := len(sketches)

	opts := &sheetOpts{
		frames:       "0",
		pixelDensity: defaultPD,
		geometry:     "200x200+6+6",
		columns:      "",
		showLabel:    true,
		background:   "white",
		fill:         "black",
	}

	for {
		frames := parseFrames(opts.frames)
		total := sketchCount * len(frames)

		var framesPreview string
		switch {
		case len(frames) == 0:
			framesPreview = "none"
		case len(frames) <= 8:
			framesPreview = strings.Trim(strings.Join(strings.Fields(fmt.Sprint(frames)), ", "), "[]")
		default:
			framesPreview = fmt.Sprintf("%d, %d, %d, ..., %d", frames[0], frames[1], frames[2], frames[len(frames)-1])
		}

		var cols int
		if opts.columns == "" {
			cols = int(math.Ceil(math.Sqrt(float64(total))))
		} else {
			clean := strings.TrimSuffix(opts.columns, "x")
			if n, err := strconv.Atoi(clean); err == nil && n > 0 {
				cols = n
			} else {
				cols = int(math.Ceil(math.Sqrt(float64(total))))
			}
		}
		if cols < 1 {
			cols = 1
		}
		rows := int(math.Ceil(float64(total) / float64(cols)))
		if rows < 1 {
			rows = 1
		}
		layout := fmt.Sprintf("%dx%d", cols, rows)

		columnsDisplay := opts.columns
		if columnsDisplay == "" {
			columnsDisplay = fmt.Sprintf("%d", cols)
		}

		labelDisplay := "on"
		if !opts.showLabel {
			labelDisplay = "off"
		}

		infoLines := []string{
			language.T("sheet.total", total),
			language.T("sheet.frames.info", len(frames), framesPreview),
			language.T("sheet.layout", layout),
			"",
		}

		var topItem string
		if sketchCount == 1 {
			rel, err := filepath.Rel(sketchDir, sketches[0])
			if err != nil {
				rel = sketches[0]
			}
			topItem = language.T("sheet.sketch", filepath.ToSlash(rel))
		} else if sketchCount > 1 {
			topItem = language.T("sheet.list", sketchCount)
		}

		menuLines := []string{
			language.T("sheet.frames", opts.frames),
			language.T("sheet.pixelDensity", opts.pixelDensity),
			language.T("sheet.geometry", opts.geometry),
			language.T("sheet.columns", columnsDisplay),
			language.T("sheet.label", labelDisplay),
			language.T("sheet.background", opts.background),
			language.T("sheet.fill", opts.fill),
		}

		if topItem != "" {
			menuLines = append([]string{topItem}, menuLines...)
		}

		menuLines = append(menuLines,
			language.T("sheet.help"),
			language.T("sheet.done"),
			language.T("sheet.back"),
			language.T("sheet.quit"),
		)

		input := strings.Join(append(infoLines, menuLines...), "\n")

		selected := selector.FzfSelect(input, []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "1,7",
			"--height", "22",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
			"--color", "label:italic",
			"--header-lines", strconv.Itoa(len(infoLines)),
			"--color", "header:-1",
		}, "", nil)

		if selected == "" {
			return nil
		}
		if strings.HasPrefix(selected, "quit") {
			os.Exit(0)
		}

		key := strings.TrimSpace(strings.SplitN(selected, ":", 2)[0])
		key = strings.TrimSpace(strings.SplitN(key, "→", 2)[0])

		if strings.Contains(selected, "→") || key == "" || key == "target" || key == "layout" {
			continue
		}

		switch key {
		case "sketch":
			continue

		case "list":
			selector.ShowSketchList(sketches, sketchDir, fzfPreviewSize, fzfPreviewLayout)
			continue

		case "frames":
			if v := selector.Prompt(language.T("sheet.prompt.frames", opts.frames)); v != "" {
				if isValidFrames(v) {
					opts.frames = v
				} else {
					fmt.Println(language.T("sheet.invalid.frames"))
				}
			}
		case "pixelDensity":
			if v := selector.Prompt(language.T("sheet.prompt.pixelDensity", opts.pixelDensity)); v != "" {
				f, err := strconv.ParseFloat(v, 64)
				if err != nil || f <= 0 || f > 4 {
					fmt.Println(language.T("sheet.invalid.pixelDensity"))
				} else {
					opts.pixelDensity = f
				}
			}
		case "geometry":
			if v := selector.Prompt(language.T("sheet.prompt.geometry", opts.geometry)); v != "" {
				if isValidGeometry(v) {
					opts.geometry = v
				} else {
					fmt.Println(language.T("sheet.invalid.geometry"))
				}
			}
		case "columns":
			if v := selector.Prompt(language.T("sheet.prompt.columns")); v != "" {
				clean := strings.TrimSuffix(strings.TrimSpace(v), "x")
				if n, err := strconv.Atoi(clean); err == nil && n > 0 {
					opts.columns = clean
				} else {
					fmt.Println(language.T("sheet.invalid.columns"))
				}
			}
		case "label":
			opts.showLabel = !opts.showLabel
		case "background":
			if v := selector.Prompt(language.T("sheet.prompt.background")); v != "" {
				if isValidColor(v) {
					opts.background = v
				} else {
					fmt.Println(language.T("sheet.invalid.color"))
				}
			}
		case "fill":
			if v := selector.Prompt(language.T("sheet.prompt.fill")); v != "" {
				if isValidColor(v) {
					opts.fill = v
				} else {
					fmt.Println(language.T("sheet.invalid.color"))
				}
			}
		case "help":
			fmt.Println()
			fmt.Println(language.T("sheet.help.title"))
			fmt.Println(language.T("sheet.help.ex1"))
			fmt.Println(language.T("sheet.help.ex2"))
			fmt.Println(language.T("sheet.help.ex3"))
			fmt.Println(language.T("sheet.help.ex4"))
			fmt.Println(language.T("sheet.help.ex5"))
			fmt.Println()
			fmt.Println(language.T("sheet.help.range"))
			fmt.Println(language.T("sheet.help.parts"))
			fmt.Println()
			fmt.Print(language.T("sheet.help.press"))
			bufio.NewReader(os.Stdin).ReadString('\n')
		case "back":
			return nil
		case "done":
			return opts
		}
	}
}

func isValidGeometry(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	parts := strings.Split(s, "+")
	base := parts[0]
	if !strings.Contains(base, "x") {
		return false
	}

	dims := strings.Split(base, "x")
	if len(dims) != 2 {
		return false
	}
	for _, d := range dims {
		n, err := strconv.Atoi(strings.TrimSpace(d))
		if err != nil || n <= 0 {
			return false
		}
	}

	for _, p := range parts[1:] {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 0 {
			return false
		}
	}
	return true
}

func isValidColor(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		if len(hex) != 3 && len(hex) != 6 {
			return false
		}
		for _, c := range hex {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
		return true
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
