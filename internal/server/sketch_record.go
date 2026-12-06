package server

import (
	"fmt"
)

func renderSketchRecordHTML(p5URL, src, scriptTag string, recordDens float64) string {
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
