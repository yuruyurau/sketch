package sheet

import (
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/selector"
)

func SheetInteractive(cfg config.Config) {
	if _, err := exec.LookPath("magick"); err != nil {
		log.Println("magick (ImageMagick) not found")
		return
	}

	targetMode := selector.FzfSelect(`all      : すべて
one      : ひとつ
multi    : えらぶ
quit     : キャンセル`, []string{
		"--prompt", "対象> ",
		"--layout", "reverse",
		"--style", "minimal",
		"--height", "10",
		"--border",
	}, "")

	if targetMode == "" || strings.HasPrefix(targetMode, "quit") {
		return
	}

	var sketches []string
	switch {
	case strings.HasPrefix(targetMode, "one"):
		path := selector.SelectFile(cfg.SketchDir)
		if path == "" {
			return
		}
		sketches = []string{path}

	case strings.HasPrefix(targetMode, "multi"):
		sketches = selector.SelectFiles(cfg.SketchDir)
		if len(sketches) == 0 {
			return
		}

	default: // all
		sketches = listSketches(cfg.SketchDir)
		if len(sketches) == 0 {
			log.Println("no sketches found")
			return
		}
		log.Printf("%d sketches found (sketches in .ignore are excluded)", len(sketches))

		var buf strings.Builder
		for _, s := range sketches {
			rel, err := filepath.Rel(cfg.SketchDir, s)
			if err != nil {
				rel = s
			}
			buf.WriteString(filepath.ToSlash(rel) + "\n")
		}

		less := exec.Command("less", "-P", "Press 'q' to continue")
		less.Stdin = strings.NewReader(buf.String())
		less.Stdout = os.Stdout
		less.Stderr = os.Stderr
		if err := less.Run(); err != nil {
			fmt.Print(buf.String())
			log.Println("(install less for pager support)")
		}
	}

	fmt.Println("Opening options...")
	opts := selectSheetOptions(len(sketches), cfg.Record.PixelDensity)
	if opts == nil {
		return
	}

	frames := parseFrames(opts.frames)
	if len(frames) == 0 {
		log.Println("no targets")
		return
	}

	pd := opts.pixelDensity
	geometry := opts.geometry
	tile := opts.columns
	if tile == "" {
		cols := int(math.Ceil(math.Sqrt(float64(len(sketches) * len(frames)))))
		if cols < 1 {
			cols = 1
		}
		tile = fmt.Sprintf("%dx", cols)
	} else if !strings.Contains(tile, "x") {
		tile += "x"
	}

	tmpDir, err := os.MkdirTemp("", "sketch-sheet-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	expected := len(sketches) * len(frames)
	var allPNGs []string
	var failedSketches int
	var captureErrors int

	for i, sketch := range sketches {
		rel, err := filepath.Rel(cfg.SketchDir, sketch)
		if err != nil {
			rel = filepath.Base(sketch)
		}
		rel = filepath.ToSlash(rel)

		fmt.Printf("[%d/%d] %s\n", i+1, len(sketches), rel)
		os.Stdout.Sync()

		pngs, err := captureSketchFrames(cfg, sketch, frames, tmpDir, pd)
		if err != nil {
			fmt.Printf("\r\033[K  error: %v\n", err)
			failedSketches++
			continue
		}

		if len(pngs) < len(frames) {
			captureErrors += len(frames) - len(pngs)
		}
		allPNGs = append(allPNGs, pngs...)

		fmt.Print("\r\033[K")
	}

	fmt.Println()
	if len(allPNGs) == 0 {
		log.Println("no images captured")
		return
	}

	fmt.Printf("captured: %d / %d images", len(allPNGs), expected)
	if failedSketches > 0 || captureErrors > 0 {
		fmt.Printf("  (sketches failed: %d, frames missed: %d)", failedSketches, captureErrors)
	}
	fmt.Println()

	if len(allPNGs) < expected {
		log.Println("some captures failed (contact sheet will be incomplete)")
	}

	sheetDir := filepath.Join(cfg.SketchDir, "sheet")
	os.MkdirAll(sheetDir, 0o755)
	out := filepath.Join(sheetDir, "sheet-"+time.Now().Format("20060102_150405")+".png")
	if err := makeContactSheet(allPNGs, out, tile, geometry, opts.background, opts.fill, opts.showLabel); err != nil {
		log.Printf("montage error: %v", err)
		return
	}
	log.Printf("終わり: %s", config.DisplayPath(out))
}

func listSketches(sketchDir string) []string {
	args := []string{
		"--type", "f",
		"--extension", "js",
		"--hidden",
		"--follow",
		"--exclude", ".git",
		"--no-require-git",
		".",
	}
	cmd := exec.Command("fd", args...)
	cmd.Dir = sketchDir
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var paths []string
	for _, line := range lines {
		if line != "" {
			paths = append(paths, filepath.Join(sketchDir, line))
		}
	}
	return paths
}
