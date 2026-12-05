package server

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
)

func RunServer(cfg config.Config, noOpen bool) {
	targets := flag.Args()
	if len(targets) == 0 {
		targets = []string{"."}
	}

	absTargets := make([]string, 0, len(targets))
	for _, t := range targets {
		abs, err := filepath.Abs(t)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if _, err := os.Stat(abs); err != nil {
			fmt.Fprintf(os.Stderr, language.T("server.notfound")+"\n", t)
			os.Exit(1)
		}
		absTargets = append(absTargets, abs)
	}

	srv := NewServer(cfg, absTargets)
	go srv.Watch()

	url := fmt.Sprintf("http://localhost:%d/", cfg.Server.Port)
	fmt.Println(url)
	fmt.Printf(language.T("server.p5.info")+"\n", cfg.P5Version, cfg.P5Source)
	fmt.Println(language.T("server.press.quit"))

	if cfg.Server.OpenBrowser && !noOpen {
		if err := openBrowser(url, cfg.Server.Browser.Path, cfg.Server.Browser.Args); err != nil {
			fmt.Printf(language.T("server.browser.failed")+"\n", err)
		}
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		buf := make([]byte, 1)
		for {
			if n, _ := os.Stdin.Read(buf); n > 0 && (buf[0] == 'q' || buf[0] == 3) {
				sig <- syscall.SIGINT
				return
			}
		}
	}()
	<-sig
	fmt.Printf(language.T("server.stopping")+"\n", os.Getpid(), cfg.Server.Port)
	srv.Close()
}

type Server struct {
	cfg         config.Config
	targets     []string
	clients     sync.Map
	http        *http.Server
	root        string
	localP5Path string
	p5URL       string
}

func NewServer(cfg config.Config, targets []string) *Server {
	root := targets[0]
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		root = filepath.Dir(root)
	}

	localP5 := cfg.P5LocalPath
	if _, err := os.Stat(localP5); err != nil {
		localP5 = ""
	}

	s := &Server{
		cfg:         cfg,
		targets:     targets,
		root:        root,
		localP5Path: localP5,
	}

	s.p5URL = s.resolveP5URL()

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Server.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, language.T("server.port.inuse")+"\n", cfg.Server.Port)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/events", s.handleSSE)
	mux.HandleFunc("/__p5.js", s.handleLocalP5)
	mux.HandleFunc("/", s.handleRequest)
	s.http = &http.Server{Addr: addr, Handler: mux}

	go s.http.Serve(ln)
	return s
}

func (s *Server) resolveP5URL() string {
	source := strings.ToLower(strings.TrimSpace(s.cfg.P5Source))
	if source == "" {
		source = "auto"
	}

	cdn := fmt.Sprintf("https://cdn.jsdelivr.net/npm/p5@%s/lib/p5.min.js", s.cfg.P5Version)

	switch source {
	case "local":
		if s.localP5Path != "" {
			return "/__p5.js"
		}
		fmt.Println(language.T("server.p5.local.invalid"))
		return "/__p5.js"

	case "cdn":
		return cdn

	case "auto":
		fallthrough
	default:
		if source != "auto" {
			fmt.Printf(language.T("server.p5.unknown")+"\n", source)
		}
		if s.localP5Path == "" {
			return cdn
		}
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Head(cdn)
		ok := err == nil && resp != nil && resp.StatusCode == 200
		if resp != nil {
			resp.Body.Close()
		}
		if ok {
			return cdn
		}
		fmt.Println(language.T("server.p5.cdn.unreachable"))
		return "/__p5.js"
	}
}

func (s *Server) Close() { s.http.Close() }

func (s *Server) handleLocalP5(w http.ResponseWriter, r *http.Request) {
	if s.localP5Path == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, s.localP5Path)
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	id := fmt.Sprintf("%p", w)
	s.clients.Store(id, w)
	defer s.clients.Delete(id)
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	<-r.Context().Done()
}

func (s *Server) broadcastReload() {
	s.clients.Range(func(_, v any) bool {
		w := v.(http.ResponseWriter)
		fmt.Fprint(w, "data: reload\n\n")
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return true
	})
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	upath := r.URL.Path
	_, hasRaw := r.URL.Query()["raw"]

	isMainSketch := false
	var mainPath string
	if !hasRaw {
		if upath == "/" {
			for _, t := range s.targets {
				if strings.HasSuffix(strings.ToLower(t), ".js") || strings.HasSuffix(strings.ToLower(t), ".frag") {
					isMainSketch = true
					mainPath = t
					break
				}
			}
		} else if strings.HasSuffix(upath, ".js") {
			base := filepath.Base(upath)
			for _, t := range s.targets {
				if filepath.Base(t) == base {
					isMainSketch = true
					mainPath = t
					break
				}
			}
		}
	}

	if isMainSketch {
		secFetchDest := r.Header.Get("Sec-Fetch-Dest")
		accept := r.Header.Get("Accept")

		if secFetchDest != "script" && secFetchDest != "empty" &&
			!strings.Contains(accept, "javascript") {
			s.serveWrapped(w, r, mainPath)
			return
		}
	}

	filePath := filepath.Join(s.root, filepath.Clean(strings.TrimPrefix(upath, "/")))
	if !strings.HasPrefix(filepath.Clean(filePath), filepath.Clean(s.root)) {
		http.NotFound(w, r)
		return
	}

	if strings.HasSuffix(filePath, ".js") {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
	}

	http.ServeFile(w, r, filePath)
}

func (s *Server) serveWrapped(w http.ResponseWriter, r *http.Request, jsPath string) {
	if strings.HasSuffix(strings.ToLower(jsPath), ".frag") {
		s.serveShaderWrapped(w, r, jsPath)
		return
	}

	src := "/" + filepath.Base(jsPath) + "?raw&t=" + fmt.Sprint(time.Now().UnixNano())

	scriptTag := `<script src="%s"></script>`
	if strings.HasSuffix(filepath.Base(jsPath), ".mod.js") {
		scriptTag = `<script type="module" src="%s"></script>`
	}
	scriptTag = fmt.Sprintf(scriptTag, src)

	isRecord := r.URL.Query().Has("record")

	var html string
	if isRecord {
		recordDens := s.cfg.Record.PixelDensity
		if recordDens <= 0 {
			recordDens = 1.0
		}
		html = renderSketchRecordHTML(s.p5URL, src, scriptTag, recordDens)
	} else {
		html = renderSketchHTML(s.p5URL, src, scriptTag)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func (s *Server) serveShaderWrapped(w http.ResponseWriter, r *http.Request, fragPath string) {
	content, err := os.ReadFile(fragPath)
	if err != nil {
		http.Error(w, "failed to read shader", 500)
		return
	}

	userCode := string(content)
	sizeW, sizeH := parseSize(userCode)
	processed := preprocessGLSL(userCode)

	useBack := strings.Contains(userCode, "texture(b") ||
		strings.Contains(userCode, "texture2D(b") ||
		strings.Contains(userCode, "texture( b") ||
		strings.Contains(userCode, "texture2D( b")

	parsedDens := parsePixelDensity(userCode)

	recordDens := s.cfg.Record.PixelDensity
	if recordDens <= 0 {
		recordDens = 1.0
	}

	isRecord := r.URL.Query().Has("record")
	fps := s.cfg.Record.FPS
	if fps <= 0 {
		fps = 60
	}

	var html string
	if isRecord {
		html = renderShaderRecordHTML(s.p5URL, sizeW, sizeH, sizeW > 0, processed, parsedDens, recordDens, fps, useBack)
	} else {
		html = renderShaderHTML(s.p5URL, sizeW, sizeH, sizeW > 0, processed, parsedDens, fps, useBack)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func parseSize(code string) (int, int) {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// size:"); ok {
			rest = strings.TrimSpace(rest)
			rest = strings.ReplaceAll(rest, "x", " ")
			parts := strings.Fields(rest)
			if len(parts) >= 2 {
				w, _ := strconv.Atoi(parts[0])
				h, _ := strconv.Atoi(parts[1])
				if w > 0 && h > 0 {
					return w, h
				}
			}
		}
	}
	return 0, 0
}

func parsePixelDensity(code string) float64 {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)

		var rest string
		var ok bool
		switch {
		case strings.HasPrefix(lower, "// pixeldensity:"):
			rest, ok = strings.CutPrefix(lower, "// pixeldensity:")
		default:
			continue
		}
		if !ok {
			continue
		}

		rest = strings.TrimSpace(rest)
		if d, err := strconv.ParseFloat(rest, 64); err == nil && d > 0 {
			return d
		}
	}
	return 0
}

func preprocessGLSL(userCode string) string {
	header := `#version 300 es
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

mat2 rotate2D(float a) {
  return mat2(cos(a), sin(a), -sin(a), cos(a));
}

// Helpers from Twigl geekest (noise.glsl)
// https://github.com/doxas/twigl/blob/master/src/shader_snippet/noise.glsl
// Simplex noise: Ashima Arts / stegu (MIT)
// https://github.com/ashima/webgl-noise

mat3 rotate3D(float angle, vec3 axis) {
  vec3 a = normalize(axis);
  float s = sin(angle);
  float c = cos(angle);
  float r = 1.0 - c;
  return mat3(
    a.x*a.x*r + c,       a.y*a.x*r + a.z*s,  a.z*a.x*r - a.y*s,
    a.x*a.y*r - a.z*s,   a.y*a.y*r + c,       a.z*a.y*r + a.x*s,
    a.x*a.z*r + a.y*s,   a.y*a.z*r - a.x*s,   a.z*a.z*r + c
  );
}

vec3 hsv(float h, float s, float v) {
  vec4 t = vec4(1.0, 2.0/3.0, 1.0/3.0, 3.0);
  vec3 p = abs(fract(vec3(h) + t.xyz) * 6.0 - vec3(t.w));
  return v * mix(vec3(t.x), clamp(p - vec3(t.x), 0.0, 1.0), s);
}

float fsnoise(vec2 c) {
  return fract(sin(dot(c, vec2(12.9898, 78.233))) * 43758.5453);
}
float fsnoiseDigits(vec2 c) {
  return fract(sin(dot(c, vec2(0.129898, 0.78233))) * 437.585453);
}

// --- Additional common noises ---

// Value noise (simple, fast)
float hash(vec2 p) {
  return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453);
}
float vnoise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  f = f * f * (3.0 - 2.0 * f); // smoothstep
  float a = hash(i);
  float b = hash(i + vec2(1.0, 0.0));
  float c = hash(i + vec2(0.0, 1.0));
  float d = hash(i + vec2(1.0, 1.0));
  return mix(mix(a, b, f.x), mix(c, d, f.x), f.y);
}

// Simple 2D Worley / cellular (F1 distance)
float worley(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  float minDist = 1.0;
  for (int y = -1; y <= 1; y++) {
    for (int x = -1; x <= 1; x++) {
      vec2 neighbor = vec2(float(x), float(y));
      vec2 point = hash(i + neighbor) * vec2(1.0); // reuse hash as feature point
      point = 0.5 + 0.5 * sin(6.2831 * point);     // better distribution
      vec2 diff = neighbor + point - f;
      minDist = min(minDist, length(diff));
    }
  }
  return minDist;
}

// fbm (fractal Brownian motion) using vnoise
float fbm(vec2 p, int octaves) {
  float value = 0.0;
  float amp = 0.5;
  float freq = 1.0;
  for (int i = 0; i < octaves; i++) {
    value += amp * vnoise(p * freq);
    freq *= 2.0;
    amp *= 0.5;
  }
  return value;
}

// IQ-style improved hash (optional, better distribution)
float hashIQ(vec2 p) {
  vec3 p3 = fract(vec3(p.xyx) * 0.1031);
  p3 += dot(p3, p3.yzx + 33.33);
  return fract((p3.x + p3.y) * p3.z);
}
`

	if !strings.Contains(userCode, "void main") {
		userCode = "void main() {\n" + userCode + "\n}\n"
	}
	return header + userCode
}

func (s *Server) Watch() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Printf(language.T("server.watcher.create.failed")+"\n", err)
		return
	}
	defer watcher.Close()

	for _, t := range s.targets {
		if err := watcher.Add(t); err != nil {
			fmt.Printf(language.T("server.watcher.add.failed")+"\n", t, err)
			continue
		}
		if info, err := os.Stat(t); err == nil && info.IsDir() {
			filepath.Walk(t, func(p string, i os.FileInfo, e error) error {
				if e != nil {
					return nil
				}
				if i.IsDir() {
					watcher.Add(p)
				}
				return nil
			})
		}
	}

	var timer *time.Timer
	for {
		select {
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Remove) != 0 {
				if timer != nil {
					timer.Stop()
				}
				timer = time.AfterFunc(50*time.Millisecond, func() {
					fmt.Printf(language.T("server.reload")+"\n", filepath.Base(ev.Name))
					s.broadcastReload()
				})

				if ev.Op&(fsnotify.Rename|fsnotify.Remove) != 0 {
					time.Sleep(10 * time.Millisecond)
					if err := watcher.Add(ev.Name); err != nil {
						// silent
					}
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			fmt.Printf(language.T("server.watcher.error")+"\n", err)
		}
	}
}

func openBrowser(rawURL, path string, args []string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf(language.T("server.browser.invalid.url"), rawURL)
	}

	var cmd *exec.Cmd
	if path != "" && config.FileExists(path) {
		fullArgs := make([]string, 0, len(args)+1)
		fullArgs = append(fullArgs, args...)
		fullArgs = append(fullArgs, rawURL)
		cmd = exec.Command(path, fullArgs...)
	} else {
		switch runtime.GOOS {
		case "windows":
			escapedURL := strings.ReplaceAll(rawURL, "&", "^&")
			cmd = exec.Command("cmd", "/c", "start", "", escapedURL)
		case "darwin":
			cmd = exec.Command("open", rawURL)
		default:
			cmd = exec.Command("xdg-open", rawURL)
		}
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf(language.T("server.browser.start.failed"), err)
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}
