package sheet

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/selector"
	"github.com/yuruyurau/sketch/internal/util"
)

func SheetInteractive(cfg config.Config) {
	if _, err := exec.LookPath("magick"); err != nil {
		fmt.Println(language.T("sheet.magick.notfound"))
		return
	}

	for {
		sketches := selector.SelectFiles(cfg.SketchDir, cfg.FzfSort, cfg.FzfPreviewSizeFile, cfg.FzfPreviewLayout)
		if len(sketches) == 0 {
			return
		}

		opts := selectSheetOptions(sketches, cfg.SketchDir, cfg.Record.PixelDensity, cfg.FzfPreviewSizeFile, cfg.FzfPreviewLayout)
		if opts == nil {
			continue
		}

		frames := parseFrames(opts.frames)
		if len(frames) == 0 {
			fmt.Println(language.T("sheet.no.targets"))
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
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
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

			fmt.Printf(language.T("sheet.progress"), i+1, len(sketches), rel)
			fmt.Println()
			os.Stdout.Sync()

			pngs, err := captureSketchFrames(cfg, sketch, frames, tmpDir, pd)
			if err != nil {
				fmt.Printf("\r\033[K"+language.T("sheet.capture.error")+"\n", err)
				failedSketches++
				continue
			}

			if len(pngs) < len(frames) {
				captureErrors += len(frames) - len(pngs)
			}
			allPNGs = append(allPNGs, pngs...)

		}

		if len(allPNGs) == 0 {
			fmt.Println(language.T("sheet.no.images"))
			return
		}

		fmt.Printf(language.T("sheet.captured"), len(allPNGs), expected)
		if failedSketches > 0 || captureErrors > 0 {
			fmt.Printf(language.T("sheet.failed.summary"), failedSketches, captureErrors)
		}
		fmt.Println()

		if len(allPNGs) < expected {
			fmt.Println(language.T("sheet.incomplete"))
		}

		sheetDir := filepath.Join(cfg.SketchDir, "sheet")
		if err := os.MkdirAll(sheetDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create sheet dir: %v\n", err)
			return
		}
		out := filepath.Join(sheetDir, "sheet-"+time.Now().Format("20060102_150405")+".png")

		sp := util.NewSpinner("compositing images...")
		sp.Start()
		defer sp.Stop()

		if err := makeContactSheet(allPNGs, out, tile, geometry, opts.background, opts.fill, opts.showLabel); err != nil {
			sp.Stop()
			fmt.Printf(language.T("sheet.montage.error")+"\n", err)
			return
		}
		sp.Stop()

		fmt.Printf(language.T("sheet.finished")+"\n", config.DisplayPath(out))

		return
	}
}
