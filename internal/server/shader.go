package server

import "fmt"

func renderShaderHTML(p5URL string, sizeW, sizeH int, hasSize bool, processed string, parsedDens float64, fps float64, useBack bool) string {
	const vs = `#version 300 es
in vec3 aPosition;
uniform mat4 uModelViewMatrix;
uniform mat4 uProjectionMatrix;
void main() {
  gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(aPosition, 1.0);
}`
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
  if (USE_BACK)sh.setUniform("b", back);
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
</html>`, p5URL, sizeW, sizeH, hasSize, processed, vs, parsedDens, fps, useBack)
}
