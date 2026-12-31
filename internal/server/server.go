package server

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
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
	"github.com/yuruyurau/sketch/internal/parser"
	"github.com/yuruyurau/sketch/internal/render"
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
	watchStop   chan struct{}
	watchMu     sync.Mutex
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
		watchStop:   make(chan struct{}),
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
	mux.HandleFunc("/__switch", s.handleSwitch)
	mux.HandleFunc("/__status", s.handleStatus)
	mux.HandleFunc("/__quit", s.handleQuit)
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
		html = render.SketchRecord(s.p5URL, scriptTag, recordDens)
	} else {
		html = render.SketchServer(s.p5URL, scriptTag)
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
	sizeW, sizeH := parser.ParseSize(userCode)

	isRecord := r.URL.Query().Has("record")
	if isRecord {
		if wStr := r.URL.Query().Get("width"); wStr != "" {
			if hStr := r.URL.Query().Get("height"); hStr != "" {
				if w, err1 := strconv.Atoi(wStr); err1 == nil && w > 0 {
					if h, err2 := strconv.Atoi(hStr); err2 == nil && h > 0 {
						sizeW, sizeH = w, h
					}
				}
			}
		}
	}

	processed := glsl.Preprocess(userCode)

	useBack := strings.Contains(userCode, "texture(b") ||
		strings.Contains(userCode, "texture2D(b") ||
		strings.Contains(userCode, "texture( b") ||
		strings.Contains(userCode, "texture2D( b")

	parsedDens := parser.ParsePixelDensity(userCode)

	recordDens := s.cfg.Record.PixelDensity
	if v := r.URL.Query().Get("pixelDensity"); v != "" {
		if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
			recordDens = d
		}
	}
	if recordDens <= 0 {
		recordDens = 1.0
	}

	isRecord = r.URL.Query().Has("record")
	fps := s.cfg.Record.FPS
	if fps <= 0 {
		fps = 60
	}

	var html string
	if isRecord {
		html = render.ShaderRecord(s.p5URL, sizeW, sizeH, sizeW > 0, processed, parsedDens, recordDens, fps, useBack)
	} else {
		html = render.ShaderServer(s.p5URL, sizeW, sizeH, sizeW > 0, processed, parsedDens, fps, useBack)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func (s *Server) servePointWrapped(w http.ResponseWriter, r *http.Request, vertPath string) {
	content, err := os.ReadFile(vertPath)
	if err != nil {
		http.Error(w, "failed to read vertex shader", 500)
		return
	}

	userCode := string(content)

	sizeW, sizeH := parser.ParseSize(userCode)

	isRecord := r.URL.Query().Has("record")
	if isRecord {
		if wStr := r.URL.Query().Get("width"); wStr != "" {
			if hStr := r.URL.Query().Get("height"); hStr != "" {
				if w, err1 := strconv.Atoi(wStr); err1 == nil && w > 0 {
					if h, err2 := strconv.Atoi(hStr); err2 == nil && h > 0 {
						sizeW, sizeH = w, h
					}
				}
			}
		}
	}

	parsedDens := parser.ParsePixelDensity(userCode)

	processedVS := glsl.PreprocessVertex(userCode)
	points := parser.ParsePoints(userCode)
	proj := parser.ParseProj(userCode)
	bg := parser.ParseBackground(userCode)
	blend := parser.ParseBlend(userCode)

	recordDens := s.cfg.Record.PixelDensity
	if v := r.URL.Query().Get("pixelDensity"); v != "" {
		if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
			recordDens = d
		}
	}
	if recordDens <= 0 {
		recordDens = 1.0
	}

	isRecord = r.URL.Query().Has("record")
	fps := s.cfg.Record.FPS
	if fps <= 0 {
		fps = 60
	}

	var html string
	if isRecord {
		html = render.PointRecord(s.p5URL, sizeW, sizeH, sizeW > 0, processedVS, points, parsedDens, recordDens, fps, proj, bg, blend)
	} else {
		html = render.PointServer(s.p5URL, sizeW, sizeH, sizeW > 0, processedVS, points, parsedDens, fps, proj, bg, blend)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func (s *Server) Watch() {
	s.watchMu.Lock()
	if s.watchStop != nil {
		close(s.watchStop)
	}
	s.watchStop = make(chan struct{})
	stop := s.watchStop
	s.watchMu.Unlock()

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
			if err := filepath.Walk(t, func(p string, i os.FileInfo, e error) error {
				if e != nil || !i.IsDir() {
					return nil
				}
				if err := watcher.Add(p); err != nil {
					fmt.Printf("failed to watch %s: %v\n", p, err)
				}
				return nil
			}); err != nil {
				fmt.Printf("walk error: %v\n", err)
			}
		}
	}

	var timer *time.Timer
	for {
		select {
		case <-stop:
			return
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
						fmt.Printf("failed to re-watch %s: %v\n", ev.Name, err)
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

func RunView(cfg config.Config, args []string, noOpen bool) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: sketch --watch <file>")
		os.Exit(1)
	}

	port := cfg.Server.Port
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		ln.Close()
		// ポート空 → バックグラウンド起動
		cmdArgs := append([]string{"--server", "--no-open"}, args...)
		cmd := exec.Command(os.Args[0], cmdArgs...)
		if err := detach(cmd); err != nil {
			log.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			log.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
		if !noOpen {
			url := fmt.Sprintf("http://localhost:%d/", port)
			openBrowser(url, cfg.Server.Browser.Path, cfg.Server.Browser.Args)
		}
		return
	}

	u := fmt.Sprintf("http://127.0.0.1:%d/__switch", port)
	reqURL, _ := url.Parse(u)
	q := reqURL.Query()
	for _, a := range args {
		abs, err := filepath.Abs(a)
		if err == nil {
			q.Add("path", abs)
		}
	}
	reqURL.RawQuery = q.Encode()

	resp, err := http.Get(reqURL.String())
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		fmt.Fprintf(os.Stderr, "switch failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	clients, _ := strconv.Atoi(resp.Header.Get("X-Sketch-Clients"))
	hasClient := clients > 0

	if !noOpen && !hasClient {
		url := fmt.Sprintf("http://localhost:%d/", port)
		openBrowser(url, cfg.Server.Browser.Path, cfg.Server.Browser.Args)
	}
}

func (s *Server) clientCount() int {
	count := 0
	s.clients.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

func (s *Server) handleSwitch(w http.ResponseWriter, r *http.Request) {
	paths := r.URL.Query()["path"]
	if len(paths) == 0 {
		http.Error(w, "missing path", http.StatusBadRequest)
		return
	}
	clients := s.clientCount()
	s.Switch(paths)
	w.Header().Set("X-Sketch-Clients", strconv.Itoa(clients))
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
}

func (s *Server) Switch(targets []string) {
	if len(targets) == 0 {
		return
	}
	abs := make([]string, 0, len(targets))
	for _, t := range targets {
		a, err := filepath.Abs(t)
		if err != nil {
			continue
		}
		if _, err := os.Stat(a); err != nil {
			continue
		}
		abs = append(abs, a)
	}
	if len(abs) == 0 {
		return
	}

	s.targets = abs
	root := abs[0]
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		root = filepath.Dir(root)
	}
	s.root = root

	go s.Watch()
	s.broadcastReload()
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if len(s.targets) == 0 {
		fmt.Fprintln(w, "running")
		return
	}
	fmt.Fprint(w, "running")
	for _, t := range s.targets {
		rel, err := filepath.Rel(s.cfg.SketchDir, t)
		if err != nil {
			rel = t
		}
		fmt.Fprintf(w, " %s", rel)
	}
	fmt.Fprintln(w)
}

func (s *Server) handleQuit(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.http.Shutdown(context.Background())
		os.Exit(0)
	}()
}

func RunStatus(cfg config.Config) {
	port := cfg.Server.Port
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		ln.Close()
		fmt.Println("not running")
		return
	}
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/__status", port))
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Println("not running")
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Print(string(body))
}

func RunQuit(cfg config.Config) {
	port := cfg.Server.Port
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/__quit", port))
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "server is not running")
		os.Exit(1)
	}
	if resp != nil {
		resp.Body.Close()
	}
}

func openBrowser(rawURL, path string, args []string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf(language.T("server.browser.invalid.url"), rawURL)
	}

	var cmd *exec.Cmd
	if path != "" && config.FileExists(path) {
		switch runtime.GOOS {
		case "darwin":
			fullArgs := make([]string, 0, len(args)+4)
			fullArgs = append(fullArgs, "-g", "-a", path)
			fullArgs = append(fullArgs, args...)
			fullArgs = append(fullArgs, rawURL)
			cmd = exec.Command("open", fullArgs...)
		default:
			fullArgs := make([]string, 0, len(args)+1)
			fullArgs = append(fullArgs, args...)
			fullArgs = append(fullArgs, rawURL)
			cmd = exec.Command(path, fullArgs...)
		}
	} else {
		switch runtime.GOOS {
		case "windows":
			escapedURL := strings.ReplaceAll(rawURL, "&", "^&")
			cmd = exec.Command("cmd", "/c", "start", "", escapedURL)
		case "darwin":
			cmd = exec.Command("open", "-g", rawURL)
		default:
			cmd = exec.Command("xdg-open", rawURL)
		}
	}

	if err := detach(cmd); err != nil {
		return fmt.Errorf(language.T("server.browser.start.failed"), err)
	}

	err = keepFocus(func() error {
		return cmd.Start()
	})
	if err != nil {
		return fmt.Errorf(language.T("server.browser.start.failed"), err)
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}
