# Global Mode (.js)

<div align="right">
  <b>ja</b> | <a href="global.md">en</a>
</div>

従来の p5.js グローバルモードです。すぐに始められますが、ES モジュールの `import` は使えません。

## 複数ファイルの利用

ローカルサーバーは、開いたスケッチファイルが置かれているディレクトリをルートにします。  
そのスケッチからの相対パスでファイルを読み込めます。サブディレクトリは利用可能ですが、`../` はブロックされます（そのディレクトリの外は配信されません）。

```
~/Documents/sketches/          ← sketchDir
├── 2026-11-28.js              ← このファイルを開いた場合のルート
├── photo.png                  ← "./photo.png" で読める
└── project-a/
    ├── main.js                ← このファイルを開いた場合のルート
    └── assets/
        └── image.png          ← "./assets/image.png" で読める
```

- `2026-11-28.js` から `./photo.png` → OK
- `2026-11-28.js` から `./project-a/assets/image.png` → OK
- `project-a/main.js` から `./assets/image.png` → OK
- `project-a/main.js` から `../photo.png` → ブロック

p5.js 2.x では `preload()` が削除されているため、`async setup()` + `await` を使います。

### 例

**main.js**

```js
// このファイルをスケッチツールで開いてください。
// 同じフォルダに sketch.webp を置いてください。
// 注意: ライブリロードはこのファイルだけを監視します。utils.js を保存してもリロードは走りません。このファイルを保存して更新してください。

let img;

async function setup() {
  createCanvas(400, 400);

  img = await loadImage("sketch.webp");
  await loadScript("utils.js");
}

function draw() {
  background(0);
  if (img) image(img, 0, 0, width, height);

  drawGrid(40);

  fill(255);
  noStroke();
  circle(mouseX, mouseY, config.size);
}

function loadScript(src) {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src + "?t=" + Date.now();
    s.onload = resolve;
    s.onerror = reject;
    document.head.appendChild(s);
  });
}
```

**utils.js**

```js
function drawGrid(size = 40) {
  push();
  stroke(60, 196);
  strokeWeight(1);
  for (let x = 0; x < width; x += size) {
    line(x, 0, x, height);
  }
  for (let y = 0; y < height; y += size) {
    line(0, y, width, y);
  }
  pop();
}

const config = {
  size: 40,
};
```

> ライブリロードは開いたメインファイルだけを監視します。補助ファイルを保存してもリロードは走りません。
