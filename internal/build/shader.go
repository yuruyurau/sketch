package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/glsl"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/parser"
	"github.com/yuruyurau/sketch/internal/render"
)

func buildShader(cfg config.Config, fragPath, outdir string, inlineP5 bool) {
	content, err := os.ReadFile(fragPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	userCode := string(content)
	sizeW, sizeH := parser.ParseSize(userCode)
	processed := glsl.Preprocess(userCode)
	useBack := strings.Contains(userCode, "texture(b") ||
		strings.Contains(userCode, "texture2D(b") ||
		strings.Contains(userCode, "texture( b") ||
		strings.Contains(userCode, "texture2D( b")

	p5Content, p5Src, err := resolveP5ForBuild(cfg, outdir, inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fps := cfg.Record.FPS
	if fps <= 0 {
		fps = 60
	}

	html := render.ShaderBuild(p5Content, p5Src, processed, sizeW, sizeH, sizeW > 0, useBack, inlineP5, fps)

	base := strings.TrimSuffix(filepath.Base(fragPath), filepath.Ext(fragPath))
	outPath := filepath.Join(outdir, base+".html")
	if err := os.WriteFile(outPath, []byte(html), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(outPath))
}
