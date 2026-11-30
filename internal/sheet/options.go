package sheet

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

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

func selectSheetOptions(sketchCount int, defaultPD float64) *sheetOpts {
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
		framesPreview = fmt.Sprintf("%s", framesPreview)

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
			fmt.Sprintf("total  → %d", total),
			fmt.Sprintf("frames → %d (%s)", len(frames), framesPreview),
			fmt.Sprintf("layout → %s", layout),
			"",
		}

		menuLines := []string{
			fmt.Sprintf("frames      : %s", opts.frames),
			fmt.Sprintf("pixelDensity: %g", opts.pixelDensity),
			fmt.Sprintf("geometry    : %s", opts.geometry),
			fmt.Sprintf("columns     : %s", columnsDisplay),
			fmt.Sprintf("label       : %s", labelDisplay),
			fmt.Sprintf("background  : %s", opts.background),
			fmt.Sprintf("fill        : %s", opts.fill),
			"help        : framesの書き方",
			"done        : 始める",
			"quit        : キャンセル",
		}

		input := strings.Join(append(infoLines, menuLines...), "\n")

		selected := selector.FzfSelect(input, []string{
			"--prompt", "sheet> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "1,7",
			"--height", "20",
			"--border",
			"--header-lines", strconv.Itoa(len(infoLines)),
			"--color", "header:-1",
		}, "")

		if selected == "" || strings.HasPrefix(selected, "quit") {
			return nil
		}

		key := strings.TrimSpace(strings.SplitN(selected, ":", 2)[0])
		key = strings.TrimSpace(strings.SplitN(key, "→", 2)[0])

		if strings.Contains(selected, "→") || key == "" || key == "target" || key == "layout" {
			continue
		}

		switch key {
		case "frames":
			if v := selector.Prompt(fmt.Sprintf("frames (current: %s): ", opts.frames)); v != "" {
				if isValidFrames(v) {
					opts.frames = v
				} else {
					fmt.Println("invalid frames syntax (e.g. 0, 1..10, 0..100/5)")
				}
			}
		case "pixelDensity":
			if v := selector.Prompt(fmt.Sprintf("pixelDensity (current: %g): ", opts.pixelDensity)); v != "" {
				f, err := strconv.ParseFloat(v, 64)
				if err != nil || f <= 0 || f > 4 {
					fmt.Println("pixelDensity must be > 0 and <= 4")
				} else {
					opts.pixelDensity = f
				}
			}
		case "geometry":
			if v := selector.Prompt(fmt.Sprintf("geometry (current: %s): ", opts.geometry)); v != "" {
				if isValidGeometry(v) {
					opts.geometry = v
				} else {
					fmt.Println("invalid geometry (e.g. 200x200+6+6)")
				}
			}
		case "columns":
			if v := selector.Prompt("columns: "); v != "" {
				clean := strings.TrimSuffix(strings.TrimSpace(v), "x")
				if n, err := strconv.Atoi(clean); err == nil && n > 0 {
					opts.columns = clean
				} else {
					fmt.Println("invalid columns (positive integer only)")
				}
			}
		case "label":
			opts.showLabel = !opts.showLabel
		case "background":
			if v := selector.Prompt("background (e.g. white, #111, gray): "); v != "" {
				if isValidColor(v) {
					opts.background = v
				} else {
					fmt.Println("invalid color")
				}
			}
		case "fill":
			if v := selector.Prompt("fill (label color, e.g. black, #eee): "); v != "" {
				if isValidColor(v) {
					opts.fill = v
				} else {
					fmt.Println("invalid color")
				}
			}
		case "help":
			fmt.Println()
			fmt.Println("frames syntax:")
			fmt.Println("  30              → frame 30")
			fmt.Println("  1 5 10          → frames 1, 5, 10")
			fmt.Println("  1..5            → frames 1,2,3,4,5")
			fmt.Println("  0..10..2        → frames 0,2,4,6,8,10")
			fmt.Println("  0..100/5        → 5 equal parts of 0..100")
			fmt.Println()
			fmt.Println("range = start..<end..step")
			fmt.Println("/n   = n equal parts")
			fmt.Println()
			fmt.Print("Press Enter to return...")
			bufio.NewReader(os.Stdin).ReadString('\n')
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
