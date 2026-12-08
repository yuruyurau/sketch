package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/render"
)

func buildSketch(cfg config.Config, jsPath, outdir string, single, inlineP5 bool) {
	isModule := strings.HasSuffix(filepath.Base(jsPath), ".mod.js")
	bundlePath := filepath.Join(outdir, "bundle.js")

	if isModule {
		if _, err := exec.LookPath("bun"); err != nil {
			fmt.Fprintln(os.Stderr, language.T("build.bun.notfound"))
			os.Exit(1)
		}

		bunArgs := []string{
			"build",
			"--bundle",
			"--minify",
			"--target=browser",
			"--format=esm",
			jsPath,
			"--outfile", bundlePath,
		}
		cmd := exec.Command("bun", bunArgs...)
		cmd.Dir = filepath.Dir(jsPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		fmt.Printf(language.T("build.bundling")+"\n", filepath.Base(jsPath))
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, language.T("build.bun.failed")+"\n", err)
			os.Exit(1)
		}
	} else {
		if err := copyFile(jsPath, bundlePath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.copied")+"\n", filepath.Base(jsPath))
	}

	p5Content, p5Src, err := resolveP5ForBuild(cfg, outdir, inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var html string
	if single {
		bundleContent, err := os.ReadFile(bundlePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		html = render.SketchBuild(p5Content, p5Src, string(bundleContent), "", isModule, inlineP5, true)
		if err := os.Remove(bundlePath); err != nil {
			fmt.Printf(language.T("build.warning.remove.bundle")+"\n", err)
		}
		htmlPath := filepath.Join(outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(htmlPath))
	} else {
		html = render.SketchBuild(p5Content, p5Src, "", "bundle.js", isModule, inlineP5, false)
		htmlPath := filepath.Join(outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.dir")+"\n", config.DisplayPath(outdir))
	}
}
