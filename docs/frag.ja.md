# フラグメントシェーダモード (.frag)

<div align="right">
  <b>ja</b> | <a href="frag.md">en</a>
</div>

`.frag` は純粋な GLSL フラグメントシェーダです（p5.js / JavaScript ではありません）。

サーバー側でフルスクリーンの WebGL キャンバスを自動セットアップし、書いたコードをフラグメントシェーダとして実行します。

## 自動で先頭に追加されるもの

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

## 用意されるユニフォーム

| 名前 | 型          | 説明                     |
| ---- | ----------- | ------------------------ |
| `r`  | `vec2`      | 解像度                   |
| `t`  | `float`     | 時間（frameCount / FPS） |
| `m`  | `vec2`      | マウス位置（正規化）     |
| `b`  | `sampler2D` | バックバッファ           |

## 用意される定数

- `PI`
- `PI2`（`TWO_PI`）

## 用意されるヘルパー関数

| 関数                                    | 説明                        |
| --------------------------------------- | --------------------------- |
| `mat2 rotate2D(float a)`                | 2D 回転行列                 |
| `mat3 rotate3D(float angle, vec3 axis)` | 3D 回転行列                 |
| `vec3 hsv(float h, float s, float v)`   | HSV → RGB                   |
| `float snoise(vec2 v)`                  | Simplex noise（2D）         |
| `float snoise(vec3 v)`                  | Simplex noise（3D）         |
| `float snoise2D(vec2 v)`                | `snoise(vec2)` のエイリアス |
| `float vnoise(vec2 p)`                  | Value noise                 |
| `float worley(vec2 p)`                  | Worley / cellular noise     |
| `float fbm(vec2 p, int octaves)`        | Fractal Brownian motion     |
| `float fsnoise(vec2 c)`                 | 高速ハッシュノイズ          |
| `float fsnoiseDigits(vec2 c)`           | より粗い高速ノイズ          |
| `float hashIQ(vec2 p)`                  | 改善されたハッシュ          |

## 特別なコメント

ファイルの先頭に以下のようなコメントを書くと、キャンバスの挙動を制御できます。

```glsl
// size: 800 600
// size: 800x600          // どちらでも可

// pixeldensity: 2
```

- `// size:` … キャンバスサイズをピクセルで固定（`幅 高さ` または `幅x高さ`）。  
  省略した場合、通常のプレビューではウィンドウいっぱいになります。
- `// pixeldensity:` … ピクセル密度（p5.js の `pixelDensity()` と同じ）。

**録画時**（`record` モード）:  
`// size` も `// pixeldensity` も指定されていない場合、キャンバスはデフォルトで **400×400** になります。

## 書き方

- `void main() { ... }` 全体を書いてもOK
- 中身だけ書いてもOK（自動で `void main()` で包まれます）

## Credits & Acknowledgments

シェーダー関数の一部は、以下のオープンソースライブラリを参考にしています。公開してくださっている作者の皆様に感謝いたします。

- **[Twigl](https://github.com/doxas/twigl)** by doxas — シェーダユーティリティスニペット（`hsv`、`rotate3D`、`fsnoise` など）。参照元: [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions
