# Global Mode (.js)

<div align="right">
  <a href="global.ja.md">ja</a> | <b>en</b>
</div>

Classic p5.js global mode. Quick to start, but does not support ES module `import`.

## Using Multiple Files

The local server roots itself at the directory containing the sketch you opened.  
You can load files using relative paths from that sketch. Subdirectories are allowed, but `../` is blocked (the server does not serve outside that directory).

```
~/Documents/sketches/          ← sketchDir
├── 2026-11-28.js              ← root when this file is opened
├── photo.png                  ← "./photo.png" works
└── project-a/
    ├── main.js                ← root when this file is opened
    └── assets/
        └── image.png          ← "./assets/image.png" works
```

- From `2026-11-28.js`: `./photo.png` → OK
- From `2026-11-28.js`: `./project-a/assets/image.png` → OK
- From `project-a/main.js`: `./assets/image.png` → OK
- From `project-a/main.js`: `../photo.png` → blocked

In p5.js 2.x, `preload()` has been removed. Use `async setup()` + `await`.

### Example

**main.js**

```js
// Open this file with the sketch tool.
// Make sure sketch.webp is in the same folder.
// Note: Live reload only watches this file. Saving utils.js does not reload — save this file to refresh.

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

> Live reload only watches the main file you opened. Saving auxiliary files does not trigger a reload.
