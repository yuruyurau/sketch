# Point Rendering Mode (.vert)

<div align="right">
  <a href="vert.ja.md">ja</a> | <b>en</b>
</div>

`.vert` files are vertex shaders for GPU point rendering.

The server automatically sets up a WebGL canvas, runs your code as the vertex shader, and draws points with a fixed fragment shader.

## Automatically prepended

```glsl
#version 300 es
precision highp float;
out vec4 outColor;
uniform vec2 r;
uniform float t;
uniform vec2 m;
uniform mat4 uModelViewMatrix;
uniform mat4 uProjectionMatrix;

const float PI  = acos(-1.);
const float PI2 = PI * 2.0;
```

- Write `outColor` to set the point color.
- Use `uModelViewMatrix` and `uProjectionMatrix` to apply the camera and projection.

## Built-in uniforms

| Name                | Type    | Description                 |
| ------------------- | ------- | --------------------------- |
| `r`                 | `vec2`  | Resolution                  |
| `t`                 | `float` | Time (frameCount / FPS)     |
| `m`                 | `vec2`  | Mouse position (normalized) |
| `uModelViewMatrix`  | `mat4`  | Model-view matrix           |
| `uProjectionMatrix` | `mat4`  | Projection matrix           |

## Built-in constants & helpers

Same as `.frag` (PI, rotate2D, rotate3D, hsv, snoise, vnoise, etc.).

## Special comments

| Comment                         | Description                                    |
| ------------------------------- | ---------------------------------------------- |
| `// p: 10000`                   | Number of points (default: 10000)              |
| `// size: 800 600`              | Canvas size                                    |
| `// pixeldensity: 2`            | Pixel density                                  |
| `// background: 20 30 40`       | Background color (`background(20, 30, 40)`)    |
| `// background: #112233`        | Hex background                                 |
| `// proj: ortho`                | Orthographic projection (default, wide range)  |
| `// proj: perspective`          | Perspective projection                         |
| `// proj: ortho l r b t n f`    | Custom ortho arguments                         |
| `// proj: perspective fovy ...` | Custom perspective arguments (fovy in degrees) |
| `// blend: alpha`               | Alpha blending (default)                       |
| `// blend: add`                 | Additive blending                              |
| `// blend: screen`              | Screen blending                                |
| `// blend: multiply`            | Multiply blending                              |
| `// blend: difference`          | Difference blending                            |
| `// blend: overlay`             | Overlay blending (approximation)               |
| `// blend: none`                | Disable blending                               |

## Writing style

- You can write a full `void main() { ... }`
- Or just the body — it will be automatically wrapped in `void main()`

> **Note:** When using Transform Feedback (`in_` / `out_` attributes), you must write the full `void main() { ... }` yourself.  
> The attribute declarations must be at global scope. Writing only the body causes the automatic wrapper to place them inside `main`, which is invalid.

## Transform Feedback

If you declare matching `in_` / `out_` attributes (e.g. `in vec3 in_pos;` and `out vec3 out_pos;`), Transform Feedback is automatically enabled.

- Buffers are created with separate attributes and ping-ponged each frame
- All buffers are zero-filled on creation
- You can initialize particles in the shader by checking for zero values
- Existing shaders that do not use `in_` / `out_` continue to work unchanged

```glsl
// p: 20000
// size: 800 800
// background: 10

in vec3 in_pos;
in vec3 in_vel;
out vec3 out_pos;
out vec3 out_vel;

void main() {
  vec3 pos = in_pos;
  vec3 vel = in_vel;

  // Initialize only on the first frame (buffers start at zero)
  if (length(pos) < 0.001) {
    float i = float(gl_VertexID);
    pos = vec3(cos(i * 0.05), sin(i * 0.05), 0.0) * 250.0;
    vel = vec3(0.0);
  }

  vel.y -= 0.04;
  vel *= 0.995;
  pos += vel;

  out_pos = pos;
  out_vel = vel;

  gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(pos, 1.0);
  gl_PointSize = 2.5;
  outColor = vec4(0.4 + length(vel) * 3.0, 0.6, 1.0, 0.75);
}
```

Supported types: `float`, `vec2`, `vec3`, `vec4`.  
Only attributes whose base name matches between `in_` and `out_` are feedback targets.

## Example

```glsl
// p: 5000
// size: 800 800
// background: 10 10 20

float i = float(gl_VertexID);
float u = i / 5000.0;

vec3 pos = vec3(cos(u * PI2) * 200.0, sin(u * PI2) * 200.0, 0.0);
gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(pos, 1.0);
gl_PointSize = 4.0;
outColor = vec4(u, 0.5, 1.0 - u, 1.0);
```

Mouse interaction (`orbitControl`) is enabled by default.

## Credits & Acknowledgments

Some shader helpers in this project are adapted from the following open-source libraries:

- **[Twigl](https://github.com/doxas/twigl)** by doxas — Shader utility snippets (`hsv`, `rotate3D`, `fsnoise`, etc.) from [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions
