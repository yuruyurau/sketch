package render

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

// PointBuild は build コマンド用
func PointBuild(p5Content, p5Src, processedVS string, points, sizeW, sizeH int, hasSize bool, proj parser.ProjConfig, bg parser.BgConfig, blend string, inlineP5 bool, fps float64) string {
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

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body { margin:0; width:100%%; height:100%%; background:#030303; overflow:hidden; display:flex; justify-content:center; align-items:center; }
canvas { display:block; width:100%% !important; height:100%% !important; max-width:100%% !important; max-height:100%% !important; object-fit:contain; }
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
const TARGET_FPS = %f;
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

  if (useTF) {
    gl.useProgram(prog);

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
</html>`, p5Tag, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, fps, proj.Mode, argsJS, bg.Code, parser.BlendJS(blend), bg.Code)
}

// PointServer は通常サーバー用
func PointServer(p5URL string, sizeW, sizeH int, hasSize bool, processedVS string, points int, parsedDens, fps float64, proj parser.ProjConfig, bg parser.BgConfig, blend string) string {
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
canvas { display:block; width:100%% !important; height:100%% !important; max-width:100%% !important; max-height:100%% !important; object-fit:contain; }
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
  if (PARSED_PIXEL_DENSITY > 0) pixelDensity(PARSED_PIXEL_DENSITY);

  setProjection();

  gl = drawingContext;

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

  if (useTF) {
    gl.useProgram(prog);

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

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, parsedDens, fps, proj.Mode, argsJS, parser.BlendJS(blend), bg.Code)
}

// PointRecord は録画モード用
func PointRecord(p5URL string, sizeW, sizeH int, hasSize bool, processedVS string, points int, parsedDens, recordDens, fps float64, proj parser.ProjConfig, bg parser.BgConfig, blend string) string {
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
const RECORD_PIXEL_DENSITY = %f;
const TARGET_FPS = %f;
const PROJ_MODE = %q;
const PROJ_ARGS = %s;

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
  }

  createCanvas(w, h, WEBGL);

  let dens = RECORD_PIXEL_DENSITY;
  if (dens <= 0) dens = PARSED_PIXEL_DENSITY;
  if (dens > 0) pixelDensity(dens);

  setProjection();

  gl = drawingContext;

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

  if (!useTF) {
    shader(sh);
  }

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

  if (useTF) {
    gl.useProgram(prog);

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

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, sizeW, sizeH, hasSize, processedVS, fixedPointFS, points, parsedDens, recordDens, fps, proj.Mode, argsJS, parser.BlendJS(blend), bg.Code)
}
