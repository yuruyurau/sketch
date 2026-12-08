# Instance Mode (.mod.js)

<div align="right">
  <a href="instance.ja.md">ja</a> | <b>en</b>
</div>

`.mod.js` files are loaded as ES modules and run in instance mode. Supports `import` / `export`.

Relative path rules are the same as in [Global Mode](global.md) (server roots at the opened file’s directory; `../` is blocked).

### Example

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

// Required for recording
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

- Relative imports (`./utils.js`, `./lib/grid.js`) work.
- Set `window.p5Instance` for recording.
