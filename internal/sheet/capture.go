package sheet

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/util"
)

func captureSketchFrames(cfg config.Config, sketchPath string, frames []int, outDir string, pixelDensity float64) ([]string, error) {
	if len(frames) > 0 {
		fmt.Printf("\r"+language.T("sheet.frame.progress"), 1, len(frames))
		os.Stdout.Sync()
	}

	rec := cfg.Record
	if rec.Port == 0 {
		return nil, fmt.Errorf("%s", language.T("capture.port.notset"))
	}

	args := []string{
		"--server", "--no-open",
		"--port", fmt.Sprint(rec.Port),
	}
	if cfg.P5Version != "" {
		args = append(args, "--p5-version", cfg.P5Version)
	}
	if cfg.P5Source != "" {
		args = append(args, "--p5-source", cfg.P5Source)
	}
	args = append(args, sketchPath)

	sp := util.NewSpinner("starting server...")
	sp.Start()
	defer sp.Stop()

	cmd := exec.Command(os.Args[0], args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	defer func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
			<-done
		}
	}()

	select {
	case <-done:
		return nil, fmt.Errorf("%s", language.T("capture.server.fail"))
	case <-time.After(300 * time.Millisecond):
	}

	url := fmt.Sprintf("http://localhost:%d/", rec.Port)
	ready := false
	for range 40 {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				ready = true
				break
			}
		}
		select {
		case <-done:
			return nil, fmt.Errorf("%s", language.T("capture.server.exited"))
		default:
		}
		time.Sleep(250 * time.Millisecond)
	}
	sp.Stop()

	if !ready {
		return nil, fmt.Errorf("%s", language.T("capture.server.notready"))
	}

	canvasSp := util.NewSpinner("waiting for canvas...")
	canvasSp.Start()
	defer canvasSp.Stop()

	chrome := rec.Browser.Path
	if !config.FileExists(chrome) {
		return nil, fmt.Errorf(language.T("capture.chrome.notfound"), chrome)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chrome),
		chromedp.Flag("headless", "new"),
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("force-device-scale-factor", "1"),
		chromedp.WindowSize(400, 400),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	if err := chromedp.Do(taskCtx, chromedp.Navigate(url)); err != nil {
		return nil, fmt.Errorf(language.T("capture.navigate.error"), err)
	}

	var hasCanvas bool
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		exists, err := chromedp.Run(taskCtx, chromedp.Evaluate[bool](`!!document.querySelector("canvas")`))
		if err == nil && exists {
			hasCanvas = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	canvasSp.Stop()

	if !hasCanvas {
		return nil, fmt.Errorf("%s", language.T("capture.canvas.notfound"))
	}

	if err := chromedp.Do(taskCtx, chromedp.Sleep(300*time.Millisecond)); err != nil {
		return nil, err
	}

	type Size struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	size, err := chromedp.Run(taskCtx, chromedp.Evaluate[Size](fmt.Sprintf(`
        (() => {
            const p = window.p5Instance || window;
            if (typeof p.pixelDensity === "function") p.pixelDensity(%v);
            if (typeof p.noLoop === "function") p.noLoop();
            const c = document.querySelector("canvas");
            if (!c) return {width:0, height:0};
            c.style.width = "auto";
            c.style.height = "auto";
            c.style.maxWidth = "none";
            c.style.maxHeight = "none";
            return {width: c.width, height: c.height};
        })()
    `, pixelDensity)))
	if err != nil || size.Width == 0 || size.Height == 0 {
		return nil, fmt.Errorf("%s", language.T("capture.canvas.size"))
	}

	if err := chromedp.Do(taskCtx, chromedp.EmulateViewport(int64(size.Width), int64(size.Height))); err != nil {
		return nil, fmt.Errorf(language.T("capture.viewport.error"), err)
	}

	baseName := strings.TrimSuffix(filepath.Base(sketchPath), filepath.Ext(sketchPath))
	baseName = strings.TrimSuffix(baseName, ".mod")

	frameSp := util.NewSpinner(fmt.Sprintf(language.T("sheet.frame.progress"), 0, len(frames)))
	frameSp.Start()
	defer frameSp.Stop()

	var captured []string
	current := -1

	for idx, target := range frames {
		frameSp.Update(fmt.Sprintf(language.T("sheet.frame.progress"), idx+1, len(frames)))

		for current < target {
			if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
            (() => {
                const p = window.p5Instance || window;
                if (typeof p.redraw === "function") p.redraw();
            })()
        `)); err != nil {
				return captured, err
			}
			if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
            new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
        `, chromedp.EvalAwaitPromise)); err != nil {
				return captured, err
			}
			current++
		}

		dataURL, err := chromedp.Run(taskCtx, chromedp.Evaluate[string](`
            (async () => {
                const canvas = document.querySelector("canvas");
                if (!canvas) return "";
                const blob = await new Promise(res => canvas.toBlob(res, "image/png"));
                if (!blob) return "";
                return await new Promise(resolve => {
                    const reader = new FileReader();
                    reader.onloadend = () => resolve(reader.result);
                    reader.readAsDataURL(blob);
                });
            })()
        `, chromedp.EvalAwaitPromise))
		if err != nil || !strings.HasPrefix(dataURL, "data:image/png;base64,") {
			continue
		}

		b64 := strings.TrimPrefix(dataURL, "data:image/png;base64,")
		png, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(png) < 64 {
			continue
		}

		name := fmt.Sprintf("%s_f%d.png", baseName, target)
		path := filepath.Join(outDir, name)
		if err := os.WriteFile(path, png, 0o644); err != nil {
			continue
		}
		captured = append(captured, path)
	}

	return captured, nil
}
