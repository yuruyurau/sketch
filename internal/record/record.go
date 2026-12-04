package record

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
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

func RecordInteractive(cfg config.Config, sketchPath string, rec config.RecordConfig, p5Version, p5Source string) {
	home, _ := os.UserHomeDir()
	pretty := func(p string) string {
		if home != "" && strings.HasPrefix(p, home) {
			return "~" + strings.ReplaceAll(p[len(home):], "\\", "/")
		}
		return strings.ReplaceAll(p, "\\", "/")
	}

	fmt.Println(language.T("record.recording"))
	fmt.Printf("  %s\n", pretty(sketchPath))

	sp := util.NewSpinner("recording server starting...")
	sp.Start()
	defer sp.Stop()

	if rec.Port == 0 {
		fmt.Fprintln(os.Stderr, language.T("record.port.notset"))
		os.Exit(1)
	}

	args := []string{
		"--server", "--no-open",
		"--port", fmt.Sprint(rec.Port),
	}
	if p5Version != "" {
		args = append(args, "--p5-version", p5Version)
	}
	if p5Source != "" {
		args = append(args, "--p5-source", p5Source)
	}
	args = append(args, sketchPath)

	cmd := exec.Command(os.Args[0], args...)
	if err := cmd.Start(); err != nil {
		sp.Stop()
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	defer func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	}()

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case <-done:
		fmt.Fprintf(os.Stderr, language.T("record.server.fail"), rec.Port)
		fmt.Fprintln(os.Stderr)
		os.Exit(1)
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
			sp.Stop()
			log.Fatalf("recording server exited unexpectedly on port %d", rec.Port)
		default:
		}
		time.Sleep(250 * time.Millisecond)
	}
	sp.Stop()

	if !ready {
		fmt.Fprintf(os.Stderr, language.T("record.server.notready"), rec.Port)
		fmt.Fprintln(os.Stderr)
		os.Exit(1)
	}

	os.MkdirAll(cfg.OutDir, 0o755)
	ext := "webm"
	if strings.ToLower(rec.Codec) != "vp9" {
		ext = "mp4"
	}
	base := strings.TrimSuffix(filepath.Base(sketchPath), filepath.Ext(sketchPath))
	base = strings.TrimSuffix(base, ".mod")
	out := filepath.Join(cfg.OutDir, base+"_"+time.Now().Format("20060102_150405")+"."+ext)

	fmt.Printf("  → %s\n", pretty(out))

	if err := recordSketch(url, rec, out); err != nil {
		fmt.Printf(language.T("record.error"), err)
		fmt.Println()
	} else {
		fmt.Printf(language.T("record.finished"), pretty(out))
		fmt.Println()
	}
}

func recordSketch(url string, rec config.RecordConfig, outPath string) error {
	chrome := rec.Browser.Path
	if !config.FileExists(chrome) {
		return fmt.Errorf("chrome not found: %s", chrome)
	}

	var ctx context.Context
	var cancel context.CancelFunc
	if rec.Timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), time.Duration(rec.Timeout)*time.Minute)
	} else {
		ctx, cancel = context.WithCancel(context.Background())
	}
	defer cancel()

	sp := util.NewSpinner("waiting for canvas...")
	sp.Start()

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

	taskCtx, cancelTask := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(format string, args ...any) {
		fmt.Printf(format, args...)
	}))
	defer cancelTask()

	if err := chromedp.Do(taskCtx, chromedp.Navigate(url)); err != nil {
		sp.Stop()
		return fmt.Errorf("navigate: %w", err)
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
	sp.Stop()

	if !hasCanvas {
		return fmt.Errorf("canvas not found")
	}

	if err := chromedp.Do(taskCtx, chromedp.Sleep(300*time.Millisecond)); err != nil {
		return err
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
    `, rec.PixelDensity)))
	if err != nil {
		return fmt.Errorf("size: %w", err)
	}
	if size.Width == 0 || size.Height == 0 {
		return fmt.Errorf("canvas size zero")
	}

	fmt.Printf(language.T("record.frames.info"), rec.Total, rec.FPS)
	fmt.Println()
	fmt.Printf(language.T("record.codec.info"), strings.ToUpper(rec.Codec), rec.CRF)
	fmt.Println()
	fmt.Printf(language.T("record.size.info"), size.Width, size.Height, rec.PixelDensity)
	fmt.Println()
	if rec.Timeout > 0 {
		fmt.Printf(language.T("record.timeout.info"), rec.Timeout)
		fmt.Println()
	} else {
		fmt.Println(language.T("record.timeout.none"))
	}
	fmt.Printf(language.T("record.maxfail.info"), rec.MaxFail)
	fmt.Println()

	if err := chromedp.Do(taskCtx, chromedp.EmulateViewport(int64(size.Width), int64(size.Height))); err != nil {
		return fmt.Errorf("emulate viewport: %w", err)
	}

	if rec.Start > 0 {
		sp := util.NewSpinner(fmt.Sprintf(language.T("record.advancing"), 0, rec.Start))
		sp.Start()

		for i := 0; i < rec.Start; i++ {
			if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
                (() => {
                    const p = window.p5Instance || window;
                    if (typeof p.redraw === "function") p.redraw();
                })()
            `)); err != nil {
				sp.Stop()
				return fmt.Errorf("warmup redraw: %w", err)
			}

			if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
                new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
            `, chromedp.EvalAwaitPromise)); err != nil {
				sp.Stop()
				return fmt.Errorf("warmup raf: %w", err)
			}

			if (i+1)%10 == 0 || i+1 == rec.Start {
				sp.Update(fmt.Sprintf(language.T("record.advancing"), i+1, rec.Start))
			}
		}
		sp.Stop()
	}

	ff := exec.Command("ffmpeg", buildFfmpegArgs(rec, outPath)...)
	stdin, err := ff.StdinPipe()
	if err != nil {
		return err
	}

	var ffmpegOut bytes.Buffer
	ff.Stdout = &ffmpegOut
	ff.Stderr = &ffmpegOut

	if err := ff.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}
	defer stdin.Close()

	failCount := 0
	maxFail := rec.MaxFail
	if maxFail <= 0 {
		maxFail = 10
	}

	frameSp := util.NewSpinner(fmt.Sprintf(language.T("record.frame"), 0, rec.Total))
	frameSp.Start()
	defer frameSp.Stop()

	for i := 0; i < rec.Total; i++ {
		if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
            (() => {
                const p = window.p5Instance || window;
                if (typeof p.redraw === "function") p.redraw();
            })()
        `)); err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				return fmt.Errorf("timeout or canceled: %w", err)
			}
			failCount++
			if failCount >= maxFail {
				return fmt.Errorf("too many consecutive frame failures (%d): %w", maxFail, err)
			}
			continue
		}

		if err := chromedp.Do(taskCtx, chromedp.Evaluate[chromedp.Void](`
            new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
        `, chromedp.EvalAwaitPromise)); err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				return fmt.Errorf("timeout or canceled: %w", err)
			}
			failCount++
			if failCount >= maxFail {
				return fmt.Errorf("too many consecutive frame failures (%d): %w", maxFail, err)
			}
			continue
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
			if err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
				return fmt.Errorf("timeout or canceled: %w", err)
			}
			failCount++
			if failCount >= maxFail {
				return fmt.Errorf("too many consecutive frame failures (%d): %w", maxFail, err)
			}
			continue
		}

		b64 := strings.TrimPrefix(dataURL, "data:image/png;base64,")
		png, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(png) < 64 {
			failCount++
			if failCount >= maxFail {
				return fmt.Errorf("too many consecutive frame failures (%d): %w", maxFail, err)
			}
			continue
		}

		failCount = 0

		if _, err := stdin.Write(png); err != nil {
			return fmt.Errorf("write frame: %w", err)
		}

		frameSp.Update(fmt.Sprintf(language.T("record.frame"), i+1, rec.Total))

	}

	frameSp.Stop()

	encodeSp := util.NewSpinner("finalizing video...")
	encodeSp.Start()
	defer encodeSp.Stop()

	stdin.Close()

	err = ff.Wait()
	if err != nil {
		fmt.Printf(language.T("record.ffmpeg.output"), ffmpegOut.String())
		return fmt.Errorf("ffmpeg: %w", err)
	}

	return nil
}

func buildFfmpegArgs(r config.RecordConfig, out string) []string {
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error", "-stats",
		"-f", "image2pipe", "-framerate", fmt.Sprintf("%g", r.FPS),
		"-i", "pipe:0",
	}
	if strings.ToLower(r.Codec) == "vp9" {
		args = append(args,
			"-c:v", "libvpx-vp9",
			"-crf", fmt.Sprint(r.CRF),
			"-b:v", "0",
			"-deadline", "good",
			"-g", fmt.Sprint(r.G),
			"-cpu-used", r.CPUUsed,
			"-row-mt", "1",
			"-pix_fmt", "yuv420p",
		)
	} else {
		args = append(args,
			"-c:v", "libx264",
			"-preset", r.Preset,
			"-crf", fmt.Sprint(r.CRF),
			"-pix_fmt", "yuv420p",
			"-movflags", "+faststart",
		)
	}
	return append(args, out)
}
