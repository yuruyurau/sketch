package render

import (
	"fmt"
	"strings"
)

// SketchBuild は build コマンド用
func SketchBuild(p5Content, p5Src, sketchContent, sketchSrc string, isModule, inlineP5, single bool) string {
	var p5Tag string
	if inlineP5 && p5Content != "" {
		p5Tag = fmt.Sprintf("<script>%s</script>", p5Content)
	} else if p5Src != "" {
		p5Tag = fmt.Sprintf(`<script src="%s"></script>`, p5Src)
	}

	var sketchTag string
	if single {
		tag := `<script>%s</script>`
		if isModule {
			tag = `<script type="module">%s</script>`
		}
		escaped := strings.ReplaceAll(sketchContent, "</script>", "<\\/script>")
		sketchTag = fmt.Sprintf(tag, escaped)
	} else {
		tag := `<script src="./%s"></script>`
		if isModule {
			tag = `<script type="module" src="./%s"></script>`
		}
		sketchTag = fmt.Sprintf(tag, sketchSrc)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body {
  margin: 0;
  padding: 0;
  width: 100%%;
  height: 100%%;
  background: #030303;
  overflow: hidden;
}
body, main {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%%;
  height: 100%%;
}
canvas {
  display: block;
  width: 100%% !important;
  height: 100%% !important;
  max-width: calc(100%% - 40px) !important;
  max-height: calc(100%% - 40px) !important;
  object-fit: contain;
}
</style>
%s
%s
</head>
<body>
</body>
</html>`, p5Tag, sketchTag)
}

// SketchServer は通常サーバー用
func SketchServer(p5URL, scriptTag string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body {
  margin: 0;
  padding: 0;
  width: 100%%;
  height: 100%%;
  background: #030303;
  overflow: hidden;
}
body, main {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%%;
  height: 100%%;
}
canvas {
  display: block;
  width: 100%% !important;
  height: 100%% !important;
  max-width: calc(100%% - 40px) !important;
  max-height: calc(100%% - 40px) !important;
  object-fit: contain;
}
</style>
<script src="%s"></script>
%s
</head>
<body>
<script>
const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, scriptTag)
}

// SketchRecord は録画モード用
func SketchRecord(p5URL, scriptTag string, recordDens float64) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<link rel="icon" href="data:,">
<style>
html, body { margin:0; padding:0; width:100%%; height:100%%; background:#030303; overflow:hidden; }
canvas { display:block; width:auto !important; height:auto !important; max-width:none !important; max-height:none !important; }
</style>
<script src="%s"></script>
<script>
(function() {
  const dens = %f;
  if (dens <= 0) return;

  function apply(ctx) {
    if (ctx && typeof ctx.pixelDensity === "function") {
      ctx.pixelDensity(dens);
    }
  }

  // グローバルモード
  if (typeof window.createCanvas === "function") {
    const orig = window.createCanvas;
    window.createCanvas = function(...args) {
      const result = orig.apply(this, args);
      apply(window);
      return result;
    };
  }

  // インスタンスモード
  if (typeof p5 !== "undefined" && p5.prototype && typeof p5.prototype.createCanvas === "function") {
    const origProto = p5.prototype.createCanvas;
    p5.prototype.createCanvas = function(...args) {
      const result = origProto.apply(this, args);
      apply(this);
      return result;
    };
  }
})();
</script>
%s
</head>
<body>
<script>
window.addEventListener("load", () => {
  const p = window.p5Instance || window;
  if (typeof p.noLoop === "function") p.noLoop();
});

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, recordDens, scriptTag)
}
