# ポイント描画モード (.vert)

<div align="right">
  <b>ja</b> | <a href="vert.md">en</a>
</div>

`.vert` ファイルは GPU ポイント描画用の頂点シェーダーです。

サーバー側で WebGL キャンバスを自動セットアップし、書いたコードを頂点シェーダーとして実行してポイントを描画します。フラグメントシェーダーは固定です。

## 自動で先頭に追加されるもの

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

- 色は `outColor` に書く
- カメラ・投影の影響を受けるには `uModelViewMatrix` / `uProjectionMatrix` を使う

## 用意されるユニフォーム

| 名前                | 型      | 説明                     |
| ------------------- | ------- | ------------------------ |
| `r`                 | `vec2`  | 解像度                   |
| `t`                 | `float` | 時間（frameCount / FPS） |
| `m`                 | `vec2`  | マウス位置（正規化）     |
| `uModelViewMatrix`  | `mat4`  | モデルビュー行列         |
| `uProjectionMatrix` | `mat4`  | 投影行列                 |

## 用意される定数・ヘルパー

`.frag` と同じ（PI、rotate2D、rotate3D、hsv、snoise、vnoise など）。

## 特殊コメント

| コメント                        | 説明                                    |
| ------------------------------- | --------------------------------------- |
| `// p: 10000`                   | ポイント数（デフォルト 10000）          |
| `// size: 800 600`              | キャンバスサイズ                        |
| `// pixeldensity: 2`            | ピクセル密度                            |
| `// background: 20 30 40`       | 背景色（`background(20, 30, 40)` 相当） |
| `// background: #112233`        | 16進数の背景色                          |
| `// proj: ortho`                | 平行投影（デフォルト、広い範囲）        |
| `// proj: perspective`          | 透視投影                                |
| `// proj: ortho l r b t n f`    | カスタム ortho 引数                     |
| `// proj: perspective fovy ...` | カスタム perspective 引数（fovy は度）  |

## 書き方

- `void main() { ... }` 全体を書いてもOK
- 中身だけ書いてもOK（自動で `void main()` で包まれます）

## 例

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

マウス操作（`orbitControl`）はデフォルトで有効です。

## Credits & Acknowledgments

シェーダー関数の一部は、以下のオープンソースライブラリを参考にしています。公開してくださっている作者の皆様に感謝いたします。

- **[Twigl](https://github.com/doxas/twigl)** by doxas — シェーダユーティリティスニペット（`hsv`、`rotate3D`、`fsnoise` など）。参照元: [`noise.glsl`](https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl)
- **[webgl-noise](https://github.com/ashima/webgl-noise)** by Ashima Arts & Stefan Gustavson (MIT License) — Simplex noise functions
