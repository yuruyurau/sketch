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
html, body {
  margin: 0;
  padding: 0;
  width: 100%%;
  height: 100%%;
  background: #030303;
  overflow: hidden;
}
canvas {
  display: block;
  width: auto !important;
  height: auto !important;
  max-width: none !important;
  max-height: none !important;
}
</style>
<script src="%s"></script>
%s
</head>
<body>
<script>
window.addEventListener("load", () => {
  const dens = %f;
  const p = window.p5Instance || window;
  if (typeof p.pixelDensity === "function" && dens > 0) {
    p.pixelDensity(dens);
  }
  if (typeof p.noLoop === "function") {
    p.noLoop();
  }
});

const es = new EventSource('/events');
es.onmessage = () => location.reload();
</script>
</body>
</html>`, p5URL, scriptTag, recordDens)
}
