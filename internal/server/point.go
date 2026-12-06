package server

import (
	"fmt"
	"strings"

	"github.com/yuruyurau/sketch/internal/parser"
)

const fixedPointFS = `#version 300 es
precision highp float;
in vec4 outColor;
out vec4 o;
void main() {
  float d = length(gl_PointCoord - 0.5);
  if (d > 0.5) discard;
  o = outColor;
}`

func renderPointHTML(p5URL string, sizeW, sizeH int, hasSize bool, processedVS string, points int, parsedDens, fps float64, proj parser.ProjConfig, bg parser.BgConfig) string {
	argsJS := "[]"
	if len(proj.Args) > 0 {
		parts := make([]string, len(proj.Args))
		for i, v := range proj.Args {
			parts[i] = fmt.Sprintf("%g", v)
		}
		argsJS = "[" + strings.Join(parts, ",") + "]"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body { margin:0; width:100%%; height:100%%; background:#030303; overflow:hidden; display:flex; justify-content:center; align-items:center; }
canvas { display:block; width:auto !important; height:auto !important; max-width:100%%; max-height:100%%; }
</style>
<script src="%s"></script>
</head>
<body>
<script>
const SIZE_W = %d;
const SIZE_H = %d;
const HAS_SIZE = %t;
const processedVS = %q;
const fs = %q;
const NUM_POINTS = %d;
const PARSED_PIXEL_DENSITY = %f;
const TARGET_FPS = %f;
const PROJ_MODE = %q;
const PROJ_ARGS = %s;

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
  if (PARSED_PIXEL_DENSITY > 0) pixelDensity(PARSED_PIXEL_DENSITY);

  setProjection();

  sh = createShader(processedVS, fs);
  shader(sh);
  noStroke();
  gl = drawingContext;

  gl.enable(gl.BLEND);
  gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
  // gl.blendFunc(gl.SRC_ALPHA, gl.ONE);
}

function draw() {
  background(%s);

  try {
    if (typeof p5 !== "undefined" && p5.instance && p5.instance._renderer) {
      orbitControl();
    }
  } catch (e) {
  }

  shader(sh);
  const d = pixelDensity();
  sh.setUniform("r", [width * d, height * d]);
  sh.setUniform("t", frameCount / TARGET_FPS);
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
      // perspective のデフォルトと近いサイズになるように調整
      // カメラ距離 800、視野角 60° で見える高さ ≈ 923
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

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, parsedDens, fps, proj.Mode, argsJS, bg.Code)
}
