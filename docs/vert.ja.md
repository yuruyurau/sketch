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
| `// blend: alpha`               | アルファブレンド（デフォルト）          |
| `// blend: add`                 | 加算ブレンド                            |
| `// blend: screen`              | スクリーンブレンド                      |
| `// blend: multiply`            | 乗算ブレンド                            |
| `// blend: difference`          | 差の絶対値ブレンド                      |
| `// blend: overlay`             | オーバーレイブレンド（近似）            |
| `// blend: none`                | ブレンド無効                            |

## 書き方

- `void main() { ... }` 全体を書いてもOK
- 中身だけ書いてもOK（自動で `void main()` で包まれます）

> **注意:** Transform Feedback（`in_` / `out_` 属性）を使う場合は、`void main() { ... }` 全体を自分で書いてください。  
> 属性宣言はグローバルスコープに置く必要があります。中身だけを書くと自動ラッパーが宣言を `main` の中に入れてしまい、無効になります。

## Transform Feedback

`in_` と `out_` で始まる属性をペアで書くと（例: `in vec3 in_pos;` と `out vec3 out_pos;`）、Transform Feedback が自動で有効になります。

- バッファは属性ごとに separate で、毎フレーム ping-pong されます
- 作成時にすべて 0 埋めされます
- シェーダー内で 0 かどうかを見て初期化できます
- `in_` / `out_` を使わない既存の `.vert` はそのまま動作します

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

  // 初回だけ初期化（バッファは 0 埋めされている）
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

対応型: `float` / `vec2` / `vec3` / `vec4`。  
`in_` と `out_` のベース名が一致するものだけがフィードバック対象になります。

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
