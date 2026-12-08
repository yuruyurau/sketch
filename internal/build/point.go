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

func buildPoint(cfg config.Config, vertPath, outdir string, inlineP5 bool) {
	content, err := os.ReadFile(vertPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	userCode := string(content)

	sizeW, sizeH := parser.ParseSize(userCode)
	points := parser.ParsePoints(userCode)
	proj := parser.ParseProj(userCode)
	bg := parser.ParseBackground(userCode)
	blend := parser.ParseBlend(userCode)
	processedVS := glsl.PreprocessVertex(userCode)

	p5Content, p5Src, err := resolveP5ForBuild(cfg, outdir, inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fps := cfg.Record.FPS
	if fps <= 0 {
		fps = 60
	}

	html := render.PointBuild(p5Content, p5Src, processedVS, points, sizeW, sizeH, sizeW > 0, proj, bg, blend, inlineP5, fps)

	base := strings.TrimSuffix(filepath.Base(vertPath), filepath.Ext(vertPath))
	outPath := filepath.Join(outdir, base+".html")
	if err := os.WriteFile(outPath, []byte(html), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(outPath))
}
