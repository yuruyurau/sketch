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
	"github.com/yuruyurau/sketch/internal/glsl"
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
				lower := strings.ToLower(t)
				if strings.HasSuffix(lower, ".js") ||
					strings.HasSuffix(lower, ".frag") ||
					strings.HasSuffix(lower, ".vert") {
					isMainSketch = true
					mainPath = t
					break
				}
			}
		} else if strings.HasSuffix(upath, ".js") ||
			strings.HasSuffix(upath, ".frag") ||
			strings.HasSuffix(upath, ".vert") {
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
	lower := strings.ToLower(jsPath)
	if strings.HasSuffix(lower, ".frag") {
		s.serveShaderWrapped(w, r, jsPath)
		return
	}
	if strings.HasSuffix(lower, ".vert") {
		s.servePointWrapped(w, r, jsPath)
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
		if v := r.URL.Query().Get("pixelDensity"); v != "" {
			if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
				recordDens = d
			}
		}
		if recordDens <= 0 {
			recordDens = 1.0
		}
		html = renderSketchRecordHTML(s.p5URL, scriptTag, recordDens)
	} else {
		html = renderSketchHTML(s.p5URL, scriptTag)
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
	processed := glsl.Preprocess(userCode)

	useBack := strings.Contains(userCode, "texture(b") ||
		strings.Contains(userCode, "texture2D(b") ||
		strings.Contains(userCode, "texture( b") ||
		strings.Contains(userCode, "texture2D( b")

	parsedDens := parsePixelDensity(userCode)

	recordDens := s.cfg.Record.PixelDensity
	if v := r.URL.Query().Get("pixelDensity"); v != "" {
		if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
			recordDens = d
		}
	}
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

func (s *Server) servePointWrapped(w http.ResponseWriter, r *http.Request, vertPath string) {
	content, err := os.ReadFile(vertPath)
	if err != nil {
		http.Error(w, "failed to read vertex shader", 500)
		return
	}
	userCode := string(content)

	sizeW, sizeH := parseSize(userCode)
	points := parsePoints(userCode)
	parsedDens := parsePixelDensity(userCode)
	processedVS := glsl.PreprocessVertex(userCode)
	proj := parseProj(userCode)
	bg := parseBackground(userCode)

	recordDens := s.cfg.Record.PixelDensity
	if v := r.URL.Query().Get("pixelDensity"); v != "" {
		if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
			recordDens = d
		}
	}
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
		html = renderPointRecordHTML(s.p5URL, sizeW, sizeH, sizeW > 0, processedVS, points, parsedDens, recordDens, fps, proj, bg)
	} else {
		html = renderPointHTML(s.p5URL, sizeW, sizeH, sizeW > 0, processedVS, points, parsedDens, fps, proj, bg)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func parsePoints(code string) int {
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// p:"); ok {
			rest = strings.TrimSpace(rest)
			if n, err := strconv.Atoi(rest); err == nil && n > 0 {
				return n
			}
		}
	}
	return 10000
}

type projConfig struct {
	mode string
	args []float64
}

func parseProj(code string) projConfig {
	cfg := projConfig{mode: "ortho"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// proj:"); ok {
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			cfg.mode = strings.ToLower(fields[0])
			cfg.args = nil
			for _, f := range fields[1:] {
				if v, err := strconv.ParseFloat(f, 64); err == nil {
					cfg.args = append(cfg.args, v)
				}
			}
			return cfg
		}
	}
	return cfg
}

type bgConfig struct {
	code string
}

func parseBackground(code string) bgConfig {
	cfg := bgConfig{code: "0"}
	for line := range strings.SplitSeq(code, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "// background:"); ok {
			rest = strings.TrimSpace(rest)
			if rest == "" {
				return cfg
			}
			if strings.HasPrefix(rest, "#") {
				cfg.code = fmt.Sprintf("%q", rest)
				return cfg
			}
			fields := strings.Fields(rest)
			switch len(fields) {
			case 1, 2, 3, 4:
				ok := true
				for _, f := range fields {
					if _, err := strconv.Atoi(f); err != nil {
						ok = false
						break
					}
				}
				if ok {
					cfg.code = strings.Join(fields, ", ")
				}
			}
			return cfg
		}
	}
	return cfg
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
