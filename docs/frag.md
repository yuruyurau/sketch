# Fragment Shader Mode (.frag)

<div align="right">
  <a href="frag.ja.md">ja</a> | <b>en</b>
</div>

`.frag` files are pure GLSL fragment shaders (not p5.js / JavaScript).

The server automatically sets up a fullscreen WebGL canvas and runs your code as the fragment shader.

## Automatically prepended

```glsl
#version 300 es
precision highp float;
out vec4 o;
#define gl_FragColor o
#define FC gl_FragCoord
uniform vec2 r;
uniform float t;
uniform vec2 m;
uniform sampler2D b;

const float PI  = acos(-1.);
const float PI2 = PI * 2.0;
```

- `gl_FragColor = o`
- `FC = gl_FragCoord`

## Built-in uniforms

| Name | Type        | Description                 |
| ---- | ----------- | --------------------------- |
| `r`  | `vec2`      | Resolution                  |
| `t`  | `float`     | Time (frameCount / FPS)     |
| `m`  | `vec2`      | Mouse position (normalized) |
| `b`  | `sampler2D` | Backbuffer                  |

## Built-in constants

- `PI`
- `PI2` (`TWO_PI`)

## Built-in helpers

| Function                                | Description                 |
| --------------------------------------- | --------------------------- |
| `mat2 rotate2D(float a)`                | 2D rotation matrix          |
| `mat3 rotate3D(float angle, vec3 axis)` | 3D rotation matrix          |
| `vec3 hsv(float h, float s, float v)`   | HSV to RGB                  |
| `float snoise(vec2 v)`                  | Simplex noise (2D)          |
| `float snoise(vec3 v)`                  | Simplex noise (3D)          |
| `float snoise2D(vec2 v)`                | Alias of `snoise(vec2)`     |
| `float vnoise(vec2 p)`                  | Value noise                 |
| `float worley(vec2 p)`                  | Worley / cellular noise     |
| `float fbm(vec2 p, int octaves)`        | Fractal Brownian motion     |
| `float fsnoise(vec2 c)`                 | Fast hash-based noise       |
| `float fsnoiseDigits(vec2 c)`           | Faster, lower-quality noise |
| `float hashIQ(vec2 p)`                  | Improved hash               |

## Special comments

You can control the canvas with comments at the top of the file:

```glsl
// size: 800 600
// size: 800x600          // both formats work

// pixeldensity: 2
```

- `// size:` — Fixed canvas size in pixels (`width height` or `widthxheight`).  
  If omitted, the canvas fills the window in normal preview.
- `// pixeldensity:` — Pixel density (same as p5.js `pixelDensity()`).

**When recording** (`record` mode):  
If neither `// size` nor `// pixeldensity` is specified, the canvas defaults to **400×400**.

## Writing style

- You can write a full `void main() { ... }`
- Or just the body — it will be automatically wrapped in `void main()`

## Credits & Acknowledgments

Some shader helpers in this project are adapted from the following open-source libraries:

- **[Twigl](https://github.com/doxas/twigl)** by doxas — Shader utility snippets (`hsv`, `rotate3D`, `fsnoise`, etc.) from [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions
