package render

import "fmt"

const shaderVS = `#version 300 es
in vec3 aPosition;
uniform mat4 uModelViewMatrix;
uniform mat4 uProjectionMatrix;
void main() {
  gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(aPosition, 1.0);
}`

// ShaderBuild は build コマンド用
func ShaderBuild(p5Content, p5Src, processed string, sizeW, sizeH int, hasSize, useBack, inlineP5 bool, fps float64) string {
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
  width: 100%% !important;
  height: 100%% !important;
  max-width: 100%% !important;
  max-height: 100%% !important;
  object-fit: contain;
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
const TARGET_FPS = %f;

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
  sh.setUniform("t", frameCount / TARGET_FPS);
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
</html>`, p5Tag, sizeW, sizeH, hasSize, processed, shaderVS, useBack, fps)
}

// ShaderServer は通常サーバー用
func ShaderServer(p5URL string, sizeW, sizeH int, hasSize bool, processed string, parsedDens, fps float64, useBack bool) string {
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
  width: 100%% !important;
  height: 100%% !important;
  max-width: 100%% !important;
  max-height: 100%% !important;
  object-fit: contain;
}
</style>
<script src="%s"></script>
</head>
<body>
<script>
const SIZE_W = %d;
const SIZE_H = %d;
const HAS_SIZE = %t;
const processedFrag = %q;
const vs = %q;
const PARSED_PIXEL_DENSITY = %f;
const TARGET_FPS = %f;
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

  if (PARSED_PIXEL_DENSITY > 0) {
    pixelDensity(PARSED_PIXEL_DENSITY);
  }

  back = createGraphics(w, h, WEBGL);
  if (PARSED_PIXEL_DENSITY > 0) back.pixelDensity(PARSED_PIXEL_DENSITY);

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
  sh.setUniform("t", frameCount / TARGET_FPS);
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
    if (PARSED_PIXEL_DENSITY > 0) back.pixelDensity(PARSED_PIXEL_DENSITY);
  }
}

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, sizeW, sizeH, hasSize, processed, shaderVS, parsedDens, fps, useBack)
}

// ShaderRecord は録画モード用
func ShaderRecord(p5URL string, sizeW, sizeH int, hasSize bool, processed string, parsedDens, recordDens, fps float64, useBack bool) string {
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
}
canvas {
  display: block;
  width: auto !important;
  height: auto !important;
}
</style>
<script src="%s"></script>
</head>
<body>
<script>
const SIZE_W = %d;
const SIZE_H = %d;
const HAS_SIZE = %t;
const processedFrag = %q;
const vs = %q;
const PARSED_PIXEL_DENSITY = %f;
const RECORD_PIXEL_DENSITY = %f;
const TARGET_FPS = %f;
const USE_BACK = %t;

let sh;
let back;

function setup() {
  let w = 400, h = 400;
  if (HAS_SIZE) {
    w = SIZE_W;
    h = SIZE_H;
  }

  createCanvas(w, h, WEBGL);

  let dens = RECORD_PIXEL_DENSITY;
  if (dens <= 0) dens = PARSED_PIXEL_DENSITY;
  if (dens > 0) {
    pixelDensity(dens);
  }

  back = createGraphics(w, h, WEBGL);
  if (dens > 0) back.pixelDensity(dens);

  sh = createShader(vs, processedFrag);
  shader(sh);
  noStroke();
  rectMode(CENTER);
  noLoop();
  clear()
}

function draw() {
  background(0);
  ortho();

  const d = pixelDensity();
  sh.setUniform("r", [width * d, height * d]);
  sh.setUniform("t", frameCount / TARGET_FPS);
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

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, sizeW, sizeH, hasSize, processed, shaderVS, parsedDens, recordDens, fps, useBack)
}
