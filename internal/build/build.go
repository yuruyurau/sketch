package build

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/glsl"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/parser"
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

	html := generatePointHTML(p5Content, p5Src, processedVS, points, sizeW, sizeH, sizeW > 0, proj, bg, blend, inlineP5)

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

func generatePointHTML(p5Content, p5Src, processedVS string, points, sizeW, sizeH int, hasSize bool, proj parser.ProjConfig, bg parser.BgConfig, blend string, inlineP5 bool) string {
	argsJS := "[]"
	if len(proj.Args) > 0 {
		parts := make([]string, len(proj.Args))
		for i, v := range proj.Args {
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
let useTF = false;
let tfAttrs = [];
let buffers = [];
let vaos = [null, null];
let tfObj = null;
let current = 0;
let prog = null;
let uniformCache = {};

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

  gl = drawingContext;

  // --- TF 属性検出 ---
  const inRe = /in\s+(float|vec2|vec3|vec4)\s+(in_(\w+))\s*;/g;
  const outRe = /out\s+(float|vec2|vec3|vec4)\s+(out_(\w+))\s*;/g;
  const ins = {};
  let m;
  while ((m = inRe.exec(processedVS)) !== null) {
    const type = m[1], base = m[3];
    const size = type === 'float' ? 1 : type === 'vec2' ? 2 : type === 'vec3' ? 3 : 4;
    ins[base] = {size};
  }
  while ((m = outRe.exec(processedVS)) !== null) {
    const type = m[1], full = m[2], base = m[3];
    if (ins[base]) {
      const size = type === 'float' ? 1 : type === 'vec2' ? 2 : type === 'vec3' ? 3 : 4;
      tfAttrs.push({name: full, base, size});
    }
  }
  useTF = tfAttrs.length > 0;

  if (useTF) {
    const vs = gl.createShader(gl.VERTEX_SHADER);
    gl.shaderSource(vs, processedVS);
    gl.compileShader(vs);
    if (!gl.getShaderParameter(vs, gl.COMPILE_STATUS)) {
      console.error('VS compile error:', gl.getShaderInfoLog(vs));
    }
    const fsShader = gl.createShader(gl.FRAGMENT_SHADER);
    gl.shaderSource(fsShader, fs);
    gl.compileShader(fsShader);
    if (!gl.getShaderParameter(fsShader, gl.COMPILE_STATUS)) {
      console.error('FS compile error:', gl.getShaderInfoLog(fsShader));
    }

    prog = gl.createProgram();
    gl.attachShader(prog, vs);
    gl.attachShader(prog, fsShader);
    gl.transformFeedbackVaryings(prog, tfAttrs.map(a => a.name), gl.SEPARATE_ATTRIBS);
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
      console.error('Link error:', gl.getProgramInfoLog(prog));
    }

    // uniform キャッシュ
    uniformCache = {};
    const numUniforms = gl.getProgramParameter(prog, gl.ACTIVE_UNIFORMS);
    for (let i = 0; i < numUniforms; i++) {
      const info = gl.getActiveUniform(prog, i);
      const loc = gl.getUniformLocation(prog, info.name);
      uniformCache[info.name] = { loc, type: info.type };
    }

    sh = {
      _glProgram: prog,
      setUniform: function(name, val) {
        const u = uniformCache[name];
        if (!u || !u.loc) return;
        gl.useProgram(prog);

        const type = u.type;
        if (type === gl.FLOAT_MAT4) {
          gl.uniformMatrix4fv(u.loc, false, val);
        } else if (type === gl.FLOAT_MAT3) {
          gl.uniformMatrix3fv(u.loc, false, val);
        } else if (type === gl.FLOAT_VEC4) {
          gl.uniform4fv(u.loc, val);
        } else if (type === gl.FLOAT_VEC3) {
          gl.uniform3fv(u.loc, val);
        } else if (type === gl.FLOAT_VEC2) {
          gl.uniform2fv(u.loc, val);
        } else if (type === gl.FLOAT) {
          gl.uniform1f(u.loc, val);
        } else {
          console.warn('Unhandled uniform type', name, type);
        }
      }
    };

    buffers = tfAttrs.map(() => [null, null]);
    vaos = [gl.createVertexArray(), gl.createVertexArray()];
    tfObj = gl.createTransformFeedback();

    for (let a = 0; a < tfAttrs.length; a++) {
      const size = tfAttrs[a].size;
      const byteLen = NUM_POINTS * size * 4;
      for (let b = 0; b < 2; b++) {
        const buf = gl.createBuffer();
        gl.bindBuffer(gl.ARRAY_BUFFER, buf);
        gl.bufferData(gl.ARRAY_BUFFER, byteLen, gl.DYNAMIC_DRAW);
        buffers[a][b] = buf;
      }
    }

    for (let b = 0; b < 2; b++) {
      gl.bindVertexArray(vaos[b]);
      for (let a = 0; a < tfAttrs.length; a++) {
        const loc = gl.getAttribLocation(prog, 'in_' + tfAttrs[a].base);
        if (loc < 0) continue;
        gl.bindBuffer(gl.ARRAY_BUFFER, buffers[a][b]);
        gl.enableVertexAttribArray(loc);
        gl.vertexAttribPointer(loc, tfAttrs[a].size, gl.FLOAT, false, 0, 0);
      }
    }
    gl.bindVertexArray(null);
    gl.bindBuffer(gl.ARRAY_BUFFER, null);
  } else {
    sh = createShader(processedVS, fs);
    shader(sh);
  }

  noStroke();
  %s
}

function draw() {
  background(%s);

  orbitControl();

  if (!useTF) {
    shader(sh);
  }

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

  if (useTF) {
    gl.useProgram(prog);

    // Update pass
    gl.bindVertexArray(vaos[current]);
    gl.bindTransformFeedback(gl.TRANSFORM_FEEDBACK, tfObj);
    for (let a = 0; a < tfAttrs.length; a++) {
      gl.bindBufferBase(gl.TRANSFORM_FEEDBACK_BUFFER, a, buffers[a][1 - current]);
    }
    gl.bindBuffer(gl.ARRAY_BUFFER, null);

    gl.enable(gl.RASTERIZER_DISCARD);
    gl.beginTransformFeedback(gl.POINTS);
    gl.drawArrays(gl.POINTS, 0, NUM_POINTS);
    gl.endTransformFeedback();
    gl.disable(gl.RASTERIZER_DISCARD);
    gl.bindTransformFeedback(gl.TRANSFORM_FEEDBACK, null);
    for (let a = 0; a < tfAttrs.length; a++) {
      gl.bindBufferBase(gl.TRANSFORM_FEEDBACK_BUFFER, a, null);
    }

    current = 1 - current;

    // Render pass
    gl.bindVertexArray(vaos[current]);
    gl.drawArrays(gl.POINTS, 0, NUM_POINTS);
    gl.bindVertexArray(null);
  } else {
    if (sh && sh._glProgram) {
      gl.useProgram(sh._glProgram);
    }
    gl.drawArrays(gl.POINTS, 0, NUM_POINTS);
  }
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
</html>`, p5Tag, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, proj.Mode, argsJS, parser.BlendJS(blend), bg.Code, bg.Code)
}
