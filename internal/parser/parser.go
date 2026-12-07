package parser

import (
	"fmt"
	"strconv"
	"strings"
)

func ParsePoints(code string) int {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// p:"); ok {
			rest = strings.TrimSpace(rest)
			if n, err := strconv.Atoi(rest); err == nil && n > 0 {
				return n
			}
		}
	}
	return 10000
}

type ProjConfig struct {
	Mode string
	Args []float64
}

func ParseProj(code string) ProjConfig {
	cfg := ProjConfig{Mode: "ortho"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// proj:"); ok {
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			cfg.Mode = strings.ToLower(fields[0])
			cfg.Args = nil
			for _, f := range fields[1:] {
				if v, err := strconv.ParseFloat(f, 64); err == nil {
					cfg.Args = append(cfg.Args, v)
				}
			}
			return cfg
		}
	}
	return cfg
}

type BgConfig struct {
	Code string
}

func ParseBackground(code string) BgConfig {
	cfg := BgConfig{Code: "0"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// background:"); ok {
			rest = strings.TrimSpace(rest)
			if rest == "" {
				return cfg
			}
			if strings.HasPrefix(rest, "#") {
				cfg.Code = fmt.Sprintf("%q", rest)
				return cfg
			}
			fields := strings.Fields(rest)
			switch len(fields) {
			case 1, 2, 3, 4:
				ok := true
				for _, f := range fields {
					if _, err := strconv.Atoi(f); err != nil {
						ok = false
						break
					}
				}
				if ok {
					cfg.Code = strings.Join(fields, ", ")
				}
			}
			return cfg
		}
	}
	return cfg
}

func ParseSize(code string) (int, int) {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// size:"); ok {
			rest = strings.TrimSpace(rest)
			rest = strings.ReplaceAll(rest, "x", " ")
			parts := strings.Fields(rest)
			if len(parts) >= 2 {
				w, _ := strconv.Atoi(parts[0])
				h, _ := strconv.Atoi(parts[1])
				if w > 0 && h > 0 {
					return w, h
				}
			}
		}
	}
	return 0, 0
}

func ParsePixelDensity(code string) float64 {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)

		var rest string
		var ok bool
		switch {
		case strings.HasPrefix(lower, "// pixeldensity:"):
			rest, ok = strings.CutPrefix(lower, "// pixeldensity:")
		default:
			continue
		}
		if !ok {
			continue
		}

		rest = strings.TrimSpace(rest)
		if d, err := strconv.ParseFloat(rest, 64); err == nil && d > 0 {
			return d
		}
	}
	return 0
}

func ParseBlend(code string) string {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// blend:"); ok {
			mode := strings.ToLower(strings.TrimSpace(rest))
			switch mode {
			case "alpha", "add", "screen", "multiply", "difference", "overlay", "none":
				return mode
			}
			return "alpha"
		}
	}
	return "alpha"
}

func BlendJS(mode string) string {
	switch mode {
	case "add":
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.SRC_ALPHA, gl.ONE);"
	case "screen":
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_COLOR);"
	case "multiply":
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.DST_COLOR, gl.ZERO);"
	case "difference":
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.ONE_MINUS_DST_COLOR, gl.ONE_MINUS_SRC_COLOR);"
	case "overlay":
		// 近似
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_COLOR);"
	case "none":
		return "gl.disable(gl.BLEND);"
	default: // alpha
		return "gl.enable(gl.BLEND);\ngl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);"
	}
}
