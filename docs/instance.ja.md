# Instance Mode (.mod.js)

<div align="right">
  <b>ja</b> | <a href="instance.md">en</a>
</div>

`.mod.js` ファイルは ES モジュールとして読み込まれ、インスタンスモードで実行されます。`import` / `export` が使えます。

相対パスのルールは [Global Mode](global.ja.md) と同じです（開いたファイルのディレクトリがルートになり、`../` はブロックされます）。

### 例

**main.mod.js**

```js
import { drawGrid, config } from "./utils.js";

const sketch = (p) => {
  p.setup = () => {
    p.createCanvas(400, 400);
  };

  p.draw = () => {
    p.background(0);
    drawGrid(p, config.gridSize);
    p.fill(255);
    p.noStroke();
    p.circle(p.mouseX, p.mouseY, config.circleSize);
  };
};

// 録画に必要
window.p5Instance = new p5(sketch);
```

**utils.js**

```js
export const config = {
  gridSize: 40,
  circleSize: 50,
};

export function drawGrid(p, size = 40) {
  p.push();
  p.stroke(255, 50);
  p.strokeWeight(1);

  for (let x = 0; x <= p.width; x += size) {
    p.line(x, 0, x, p.height);
  }
  for (let y = 0; y <= p.height; y += size) {
    p.line(0, y, p.width, y);
  }

  p.pop();
}
```

- 相対 import（`./utils.js` や `./lib/grid.js`）は可能です。
- 録画時は `window.p5Instance` を設定してください。
