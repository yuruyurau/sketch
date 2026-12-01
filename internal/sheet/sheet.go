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

	for {
		sketches := selector.SelectFiles(cfg.SketchDir)
		if len(sketches) == 0 {
			return // back → モード選択へ
		}

		opts := selectSheetOptions(sketches, cfg.SketchDir, cfg.Record.PixelDensity)
		if opts == nil {
			continue // back → スケッチ選択に戻る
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

		return
	}
}
