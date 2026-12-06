package build

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/glsl"
	"github.com/yuruyurau/sketch/internal/language"
)

func RunBuild(cfg config.Config, args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	outdir := fs.String("outdir", "dist", "output directory for build")
	single := fs.Bool("single", false, "output single-file HTML only (index.html)")
	inlineP5 := fs.Bool("inline-p5", false, "inline p5.js into the HTML")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(os.Stderr, language.T("build.usage"))
		os.Exit(1)
	}

	jsPath := remaining[0]
	abs, err := filepath.Abs(jsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := os.Stat(abs); err != nil {
		fmt.Fprintf(os.Stderr, language.T("build.notfound")+"\n", jsPath)
		os.Exit(1)
	}

	if err := os.MkdirAll(*outdir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if strings.HasSuffix(strings.ToLower(abs), ".frag") {
		buildShader(cfg, abs, *outdir, *inlineP5)
		return
	}
	if strings.HasSuffix(strings.ToLower(abs), ".vert") {
		buildPoint(cfg, abs, *outdir, *inlineP5)
		return
	}

	isModule := strings.HasSuffix(filepath.Base(abs), ".mod.js")

	bundlePath := filepath.Join(*outdir, "bundle.js")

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
			abs,
			"--outfile", bundlePath,
		}
		cmd := exec.Command("bun", bunArgs...)
		cmd.Dir = filepath.Dir(abs)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		fmt.Printf(language.T("build.bundling")+"\n", filepath.Base(abs))
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, language.T("build.bun.failed")+"\n", err)
			os.Exit(1)
		}
	} else {
		if err := copyFile(abs, bundlePath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.copied")+"\n", filepath.Base(abs))
	}

	p5Content, p5Src, err := resolveP5ForBuild(cfg, *outdir, *inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var html string
	if *single {
		bundleContent, err := os.ReadFile(bundlePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		html = generateHTML(p5Content, p5Src, string(bundleContent), "", isModule, *inlineP5, true)
		if err := os.Remove(bundlePath); err != nil {
			fmt.Printf(language.T("build.warning.remove.bundle")+"\n", err)
		}
		htmlPath := filepath.Join(*outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(htmlPath))
	} else {
		html = generateHTML(p5Content, p5Src, "", "bundle.js", isModule, *inlineP5, false)
		htmlPath := filepath.Join(*outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.dir")+"\n", config.DisplayPath(*outdir))
	}
}

func resolveP5ForBuild(cfg config.Config, outdir string, inline bool) (content, src string, err error) {
	source := strings.ToLower(strings.TrimSpace(cfg.P5Source))
	if source == "" {
		source = "auto"
	}

	cdn := fmt.Sprintf("https://cdn.jsdelivr.net/npm/p5@%s/lib/p5.min.js", cfg.P5Version)

	localPath := config.ExpandPath(cfg.P5LocalPath)
	useLocal := localPath != "" && fileExists(localPath)

	cdnOK := false
	if source == "auto" || source == "cdn" {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Head(cdn)
		if err == nil && resp != nil && resp.StatusCode == 200 {
			cdnOK = true
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	fetch := func(pathOrURL string, isURL bool) (string, error) {
		var data []byte
		var fetchErr error
		if isURL {
			resp, fetchErr := http.Get(pathOrURL)
			if fetchErr != nil {
				return "", fetchErr
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return "", fmt.Errorf(language.T("build.bad.status"), resp.Status)
			}
			data, fetchErr = io.ReadAll(resp.Body)
		} else {
			data, fetchErr = os.ReadFile(pathOrURL)
		}
		if fetchErr != nil {
			return "", fetchErr
		}
		s := strings.ReplaceAll(string(data), "</script>", "<\\/script>")
		return s, nil
	}

	switch source {
	case "local":
		if !useLocal {
			return "", "", fmt.Errorf(language.T("build.p5.local.notfound"), cfg.P5LocalPath)
		}
		if inline {
			c, err := fetch(localPath, false)
			return c, "", err
		}
		dst := filepath.Join(outdir, "p5.min.js")
		if err := copyFile(localPath, dst); err != nil {
			return "", "", fmt.Errorf(language.T("build.p5.copy.failed"), err)
		}
		return "", "./p5.min.js", nil

	case "cdn":
		if inline {
			c, err := fetch(cdn, true)
			return c, "", err
		}
		return "", cdn, nil

	case "auto":
		if cdnOK {
			if inline {
				c, err := fetch(cdn, true)
				return c, "", err
			}
			return "", cdn, nil
		}
		if useLocal {
			if inline {
				c, err := fetch(localPath, false)
				return c, "", err
			}
			dst := filepath.Join(outdir, "p5.min.js")
			if err := copyFile(localPath, dst); err != nil {
				return "", "", fmt.Errorf(language.T("build.p5.copy.failed"), err)
			}
			return "", "./p5.min.js", nil
		}
		return "", "", fmt.Errorf("%s", language.T("build.p5.auto.unavailable"))

	default:
		if inline {
			c, err := fetch(cdn, true)
			return c, "", err
		}
		return "", cdn, nil
	}
}

func generateHTML(p5Content, p5Src, sketchContent, sketchSrc string, isModule, inlineP5, single bool) string {
	var p5Tag string
	if inlineP5 && p5Content != "" {
		p5Tag = fmt.Sprintf("<script>%s</script>", p5Content)
	} else if p5Src != "" {
		p5Tag = fmt.Sprintf(`<script src="%s"></script>`, p5Src)
	}

	var sketchTag string
	if single {
		tag := `<script>%s</script>`
		if isModule {
			tag = `<script type="module">%s</script>`
		}
		escaped := strings.ReplaceAll(sketchContent, "</script>", "<\\/script>")
		sketchTag = fmt.Sprintf(tag, escaped)
	} else {
		tag := `<script src="./%s"></script>`
		if isModule {
			tag = `<script type="module" src="./%s"></script>`
		}
		sketchTag = fmt.Sprintf(tag, sketchSrc)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body {
  margin: 0;
  padding: 0;
  width: 100%%;
  height: 100%%;
  background: #030303;
  overflow: hidden;
}
body, main {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%%;
  height: 100%%;
}
canvas {
  display: block;
  width: 100%% !important;
  height: 100%% !important;
  max-width: calc(100%% - 40px) !important;
  max-height: calc(100%% - 40px) !important;
  object-fit: contain;
}
</style>
%s
%s
</head>
<body>
</body>
</html>`, p5Tag, sketchTag)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func buildShader(cfg config.Config, fragPath, outdir string, inlineP5 bool) {
	content, err := os.ReadFile(fragPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	userCode := string(content)
	sizeW, sizeH := parseSize(userCode)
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

	html := generateShaderHTML(p5Content, p5Src, processed, sizeW, sizeH, sizeW > 0, useBack, inlineP5)

	base := strings.TrimSuffix(filepath.Base(fragPath), filepath.Ext(fragPath))
	outPath := filepath.Join(outdir, base+".html")
	if err := os.WriteFile(outPath, []byte(html), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(outPath))
}

func buildPoint(cfg config.Config, vertPath, outdir string, inlineP5 bool) {
	content, err := os.ReadFile(vertPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	userCode := string(content)

	sizeW, sizeH := parseSize(userCode)
	points := parsePoints(userCode)
	proj := parseProj(userCode)
	bg := parseBackground(userCode)
	processedVS := glsl.PreprocessVertex(userCode)

	p5Content, p5Src, err := resolveP5ForBuild(cfg, outdir, inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	html := generatePointHTML(p5Content, p5Src, processedVS, points, sizeW, sizeH, sizeW > 0, proj, bg, inlineP5)

	base := strings.TrimSuffix(filepath.Base(vertPath), filepath.Ext(vertPath))
	outPath := filepath.Join(outdir, base+".html")
	if err := os.WriteFile(outPath, []byte(html), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(outPath))
}

func generateShaderHTML(p5Content, p5Src, processed string, sizeW, sizeH int, hasSize, useBack, inlineP5 bool) string {
	const vs = `#version 300 es
in vec3 aPosition;
uniform mat4 uModelViewMatrix;
uniform mat4 uProjectionMatrix;
void main() {
  gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(aPosition, 1.0);
}`

	var p5Tag string
	if inlineP5 && p5Content != "" {
		p5Tag = fmt.Sprintf("<script>%s</script>", p5Content)
	} else if p5Src != "" {
		p5Tag = fmt.Sprintf(`<script src="%s"></script>`, p5Src)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body {
  margin: 0;
  width: 100%%;
  height: 100%%;
  background: #030303;
  overflow: hidden;
  display: flex;
  justify-content: center;
  align-items: center;
}
canvas {
  display: block;
  width: auto !important;
  height: auto !important;
  max-width: 100%%;
  max-height: 100%%;
}
</style>
%s
</head>
<body>
<script>
const SIZE_W = %d;
const SIZE_H = %d;
const HAS_SIZE = %t;
const processedFrag = %q;
const vs = %q;
const USE_BACK = %t;

let sh;
let back;

function setup() {
  let w = 400, h = 400;
  if (HAS_SIZE) {
    w = SIZE_W;
    h = SIZE_H;
  } else {
    w = windowWidth;
    h = windowHeight;
  }
  createCanvas(w, h, WEBGL);
  back = createGraphics(w, h, WEBGL);
  sh = createShader(vs, processedFrag);
  shader(sh);
  noStroke();
  rectMode(CENTER);
  clear();
}

function draw() {
  background(0);
  ortho();
  const d = pixelDensity();
  sh.setUniform("r", [width * d, height * d]);
  sh.setUniform("t", millis() / 1000);
  sh.setUniform("m", [mouseX / width, 1 - mouseY / height]);
  if (USE_BACK) sh.setUniform("b", back);
  rect(0, 0, width, height);
  if (USE_BACK) {
    back.clear();
    back.push();
    back.scale(1, -1);
    back.image(get(), 0, -height);
    back.pop();
  }
}

function windowResized() {
  if (!HAS_SIZE) {
    resizeCanvas(windowWidth, windowHeight);
    back = createGraphics(windowWidth, windowHeight, WEBGL);
  }
}
</script>
</body>
</html>`, p5Tag, sizeW, sizeH, hasSize, processed, vs, useBack)
}

func generatePointHTML(p5Content, p5Src, processedVS string, points, sizeW, sizeH int, hasSize bool, proj projConfig, bg bgConfig, inlineP5 bool) string {
	argsJS := "[]"
	if len(proj.args) > 0 {
		parts := make([]string, len(proj.args))
		for i, v := range proj.args {
			parts[i] = fmt.Sprintf("%g", v)
		}
		argsJS = "[" + strings.Join(parts, ",") + "]"
	}

	var p5Tag string
	if inlineP5 && p5Content != "" {
		p5Tag = fmt.Sprintf("<script>%s</script>", p5Content)
	} else if p5Src != "" {
		p5Tag = fmt.Sprintf(`<script src="%s"></script>`, p5Src)
	}

	const fixedPointFS = `#version 300 es
precision highp float;
in vec4 outColor;
out vec4 o;
void main() {
  float d = length(gl_PointCoord - 0.5);
  if (d > 0.5) discard;
  o = outColor;
}`

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body { margin:0; width:100%%; height:100%%; background:#030303; overflow:hidden; display:flex; justify-content:center; align-items:center; }
canvas { display:block; width:auto !important; height:auto !important; max-width:100%%; max-height:100%%; }
</style>
%s
</head>
<body>
<script>
const SIZE_W = %d;
const SIZE_H = %d;
const HAS_SIZE = %t;
const processedVS = %q;
const fs = %q;
const NUM_POINTS = %d;
const PROJ_MODE = %q;
const PROJ_ARGS = %s;
const BG = %s;

let sh, gl;

function setup() {
  let w = 400, h = 400;
  if (HAS_SIZE) {
    w = SIZE_W;
    h = SIZE_H;
  } else {
    w = windowWidth;
    h = windowHeight;
  }
  createCanvas(w, h, WEBGL);

  setProjection();

  sh = createShader(processedVS, fs);
  shader(sh);
  noStroke();
  gl = drawingContext;
}

function draw() {
  background(%s);

  try {
    if (typeof p5 !== "undefined" && p5.instance && p5.instance._renderer) {
      orbitControl();
    }
  } catch (e) {}

  shader(sh);
  const d = pixelDensity();
  sh.setUniform("r", [width * d, height * d]);
  sh.setUniform("t", millis() / 1000);
  sh.setUniform("m", [mouseX / width, 1.0 - mouseY / height]);

  const pInst = (typeof p5 !== "undefined") ? p5.instance : null;
  const renderer = pInst && pInst._renderer;

  if (renderer) {
    const cam = renderer.states?.curCamera ?? renderer._curCamera;
    if (cam && cam.cameraMatrix && cam.cameraMatrix.mat4) {
      sh.setUniform("uModelViewMatrix", cam.cameraMatrix.mat4);
    }
    if (renderer.uPMatrix && renderer.uPMatrix.mat4) {
      sh.setUniform("uProjectionMatrix", renderer.uPMatrix.mat4);
    }
  }

  if (sh && sh._glProgram) {
    gl.useProgram(sh._glProgram);
  }
  gl.drawArrays(gl.POINTS, 0, NUM_POINTS);
}

function windowResized() {
  if (!HAS_SIZE) {
    resizeCanvas(windowWidth, windowHeight);
    setProjection();
  }
}

function setProjection() {
  if (PROJ_MODE === "perspective") {
    const fovy = (PROJ_ARGS.length > 0 ? PROJ_ARGS[0] : 60) * Math.PI / 180;
    const aspect = PROJ_ARGS.length > 1 ? PROJ_ARGS[1] : width / height;
    const near = PROJ_ARGS.length > 2 ? PROJ_ARGS[2] : 0.1;
    const far = PROJ_ARGS.length > 3 ? PROJ_ARGS[3] : 2000;
    perspective(fovy, aspect, near, far);
  } else {
    let l, r, b, t, n, f;
    if (PROJ_ARGS.length >= 4) {
      l = PROJ_ARGS[0];
      r = PROJ_ARGS[1];
      b = PROJ_ARGS[2];
      t = PROJ_ARGS[3];
      n = PROJ_ARGS.length > 4 ? PROJ_ARGS[4] : -2000;
      f = PROJ_ARGS.length > 5 ? PROJ_ARGS[5] : 2000;
    } else {
      const halfH = 460;
      const aspect = width / height;
      l = -halfH * aspect;
      r =  halfH * aspect;
      b = -halfH;
      t =  halfH;
      n = -2000;
      f =  2000;
    }
    ortho(l, r, b, t, n, f);
  }
}
</script>
</body>
</html>`, p5Tag, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, proj.mode, argsJS, bg.code, bg.code)
}

func parseSize(code string) (int, int) {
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

func parsePoints(code string) int {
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

type projConfig struct {
	mode string
	args []float64
}

func parseProj(code string) projConfig {
	cfg := projConfig{mode: "ortho"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// proj:"); ok {
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			cfg.mode = strings.ToLower(fields[0])
			cfg.args = nil
			for _, f := range fields[1:] {
				if v, err := strconv.ParseFloat(f, 64); err == nil {
					cfg.args = append(cfg.args, v)
				}
			}
			return cfg
		}
	}
	return cfg
}

type bgConfig struct {
	code string
}

func parseBackground(code string) bgConfig {
	cfg := bgConfig{code: "0"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// background:"); ok {
			rest = strings.TrimSpace(rest)
			if rest == "" {
				return cfg
			}
			if strings.HasPrefix(rest, "#") {
				cfg.code = fmt.Sprintf("%q", rest)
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
					cfg.code = strings.Join(fields, ", ")
				}
			}
			return cfg
		}
	}
	return cfg
}
