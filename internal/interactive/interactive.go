package interactive

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/build"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/editor"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/parser"
	"github.com/yuruyurau/sketch/internal/record"
	"github.com/yuruyurau/sketch/internal/selector"
	"github.com/yuruyurau/sketch/internal/sheet"
	"github.com/yuruyurau/sketch/internal/util"
)

func RunInteractive(cfg config.Config) {
	os.MkdirAll(cfg.SketchDir, 0o755)

	for {
		modes := strings.Join([]string{
			language.T("mode.today"),
			language.T("mode.fuzzy"),
			language.T("mode.rg"),
			language.T("mode.ast"),
			language.T("mode.file"),
			language.T("mode.add"),
			language.T("mode.record"),
			language.T("mode.build"),
			language.T("mode.sheet"),
			language.T("mode.open"),
			language.T("mode.config"),
			language.T("mode.quit"),
		}, "\n")

		selected := selector.FzfSelect(modes, []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "2,7",
			"--height", "19",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
			"--color", "label:italic",
		}, "", nil)
		if selected == "" {
			return
		}
		mode := strings.TrimSpace(strings.Split(selected, ":")[0])

		switch mode {
		case "today":
			today := time.Now().Format("2006-01-02")
			jsPath := filepath.Join(cfg.SketchDir, today+".js")
			modPath := filepath.Join(cfg.SketchDir, today+".mod.js")
			fragPath := filepath.Join(cfg.SketchDir, today+".frag")
			vertPath := filepath.Join(cfg.SketchDir, today+".vert")

			jsExists := config.FileExists(jsPath)
			modExists := config.FileExists(modPath)
			fragExists := config.FileExists(fragPath)
			vertExists := config.FileExists(vertPath)

			opts := []string{
				func() string {
					if jsExists {
						return language.T("today.both.global", today)
					}
					return language.T("today.new.global")
				}(),
				func() string {
					if modExists {
						return language.T("today.both.instance", today)
					}
					return language.T("today.new.instance")
				}(),
				func() string {
					if fragExists {
						return language.T("today.both.frag", today)
					}
					return language.T("today.new.frag")
				}(),
				func() string {
					if vertExists {
						return language.T("today.both.vert", today)
					}
					return language.T("today.new.vert")
				}(),
				language.T("today.new.back"),
			}

			sel := selector.FzfSelect(strings.Join(opts, "\n"), []string{
				"--prompt", "> ",
				"--layout", "reverse",
				"--style", "minimal",
				"--margin", "2,7",
				"--height", "16",
				"--border",
				"--border-label", "**sketch**",
				"--border-label-pos", "-3",
				"--color", "label:italic",
			}, "", nil)
			if sel == "" || strings.Contains(sel, "back") {
				continue
			}

			trimmed := strings.TrimSpace(sel)
			var path string
			switch {
			case strings.HasPrefix(trimmed, "instance"):
				path = modPath
			case strings.HasPrefix(trimmed, "frag"):
				path = fragPath
			case strings.HasPrefix(trimmed, "vert") || strings.HasPrefix(trimmed, "point"):
				path = vertPath
			default:
				path = jsPath
			}

			if !config.FileExists(path) {
				util.EnsureTemplate(path)
			}
			editor.StartServerAndEdit(cfg, path, "", "")
			continue

		case "add":
			fmt.Print(language.T("add.prompt"))
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			name := strings.TrimSpace(scanner.Text())
			if name == "" {
				continue
			}

			var ext string
			base := name
			lower := strings.ToLower(name)

			switch {
			case strings.HasSuffix(lower, ".mod.js"):
				ext = ".mod.js"
				base = name[:len(name)-len(".mod.js")]
			case strings.HasSuffix(lower, ".js"):
				ext = ".js"
				base = name[:len(name)-len(".js")]
			case strings.HasSuffix(lower, ".frag"):
				ext = ".frag"
				base = name[:len(name)-len(".frag")]
			case strings.HasSuffix(lower, ".vert"):
				ext = ".vert"
				base = name[:len(name)-len(".vert")]
			}

			if strings.TrimSpace(base) == "" {
				fmt.Println(language.T("add.invalid"))
				continue
			}

			if ext == "" {
				sel := selector.FzfSelect(strings.Join([]string{
					language.T("add.global"),
					language.T("add.instance"),
					language.T("add.frag"),
					language.T("add.vert"),
					language.T("add.back"),
				}, "\n"), []string{
					"--prompt", "> ",
					"--layout", "reverse",
					"--style", "minimal",
					"--margin", "2,7",
					"--height", "16",
					"--border",
					"--border-label", "**sketch**",
					"--border-label-pos", "-3",
					"--color", "label:italic",
				}, "", nil)
				if sel == "" || strings.Contains(sel, "back") {
					continue
				}
				trimmed := strings.TrimSpace(sel)
				switch {
				case strings.HasPrefix(trimmed, "instance"):
					ext = ".mod.js"
				case strings.HasPrefix(trimmed, "frag"):
					ext = ".frag"
				case strings.HasPrefix(trimmed, "vert") || strings.HasPrefix(trimmed, "point"):
					ext = ".vert"
				default:
					ext = ".js"
				}
			}

			path := filepath.Join(cfg.SketchDir, base+ext)
			util.EnsureTemplate(path)
			editor.StartServerAndEdit(cfg, path, "", "")
			continue

		case "file":
			for {
				path := selector.SelectFile(cfg.SketchDir, cfg.FzfSort)
				if path == "" {
					break
				}
				editor.StartServerAndEdit(cfg, path, "", "")
			}
			continue

		case "fuzzy", "rg":
			for {
				path, line, col := selector.SelectByContent(cfg.SketchDir, mode == "rg")
				if path == "" {
					break
				}
				editor.StartServerAndEdit(cfg, path, line, col)
			}
			continue

		case "ast":
			for {
				path, line, col := selector.SelectByAstGrep(cfg.SketchDir)
				if path == "" {
					break
				}
				editor.StartServerAndEdit(cfg, path, line, col)
			}
			continue

		case "record":
			sketches := selector.SelectFiles(cfg.SketchDir, cfg.FzfSort)
			if len(sketches) == 0 {
				continue
			}
			rec, p5Version, p5Source := SelectRecordOptions(sketches, cfg.SketchDir, cfg.Record, cfg.P5Version, cfg.P5Source)
			if rec == nil {
				continue
			}
			for _, path := range sketches {
				record.RecordInteractive(cfg, path, *rec, p5Version, p5Source)
			}
			continue

		case "build":
			path := selector.SelectFile(cfg.SketchDir, cfg.FzfSort)
			if path == "" {
				continue
			}
			RunBuildInteractive(cfg, path)
			continue

		case "sheet":
			sheet.SheetInteractive(cfg)
			continue

		case "open":
			back := language.T("selector.back")
			var options []string
			options = append(options, back)

			type folder struct {
				label string
				path  string
			}
			candidates := []folder{
				{language.T("open.record"), cfg.OutDir},
				{language.T("open.build"), filepath.Join(cfg.SketchDir, "dist")},
				{language.T("open.sheet"), filepath.Join(cfg.SketchDir, "sheet")},
			}

			var available []folder
			for _, c := range candidates {
				if info, err := os.Stat(c.path); err == nil && info.IsDir() {
					options = append(options, c.label)
					available = append(available, c)
				}
			}

			if len(options) == 1 {
				continue
			}

			selected := selector.FzfSelect(strings.Join(options, "\n"), []string{
				"--prompt", "> ",
				"--style", "minimal",
				"--layout", "reverse",
				"--info", "inline-right",
				"--margin", "11%,6.5%",
				"--highlight-line",
			}, cfg.SketchDir, nil)

			if selected == "" || selected == back {
				continue
			}

			for _, c := range available {
				if selected == c.label {
					openFolder(c.path)
					break
				}
			}
			continue

		case "config":
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			configPath := filepath.Join(home, ".config", "sketch", "config.json")
			editor.OpenEditor(editor.ResolveEditor(cfg.Editor), configPath, "", "")
			cfg = config.LoadConfig()

		case "quit":
			return

		default:
			log.Println("未対応のモードです")
		}
	}
}

func RunBuildInteractive(cfg config.Config, jsPath string) {
	p5Info := resolveP5Display(cfg)
	isFrag := strings.HasSuffix(strings.ToLower(jsPath), ".frag")
	isVert := strings.HasSuffix(strings.ToLower(jsPath), ".vert")

	rel, err := filepath.Rel(cfg.SketchDir, jsPath)
	if err != nil {
		rel = jsPath
	}
	sketchLine := language.T("build.sketch", filepath.ToSlash(rel))

	infoLines := []string{
		language.T("build.note"),
		language.T("build.note.assets"),
		language.T("build.note.manual"),
		"",
		language.T("build.p5", p5Info),
		"",
	}

	var menuLines []string
	if isFrag || isVert {
		menuLines = []string{
			sketchLine,
			language.T("build.shader"),
			language.T("build.shader.inline"),
			language.T("build.back"),
			language.T("build.quit"),
		}
	} else {
		menuLines = []string{
			sketchLine,
			language.T("build.split"),
			language.T("build.single"),
			language.T("build.inlined-p5"),
			language.T("build.standalone"),
			language.T("build.back"),
			language.T("build.quit"),
		}
	}

	input := strings.Join(append(infoLines, menuLines...), "\n")

	for {
		selected := selector.FzfSelect(input, []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "1,7",
			"--height", "19",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
			"--color", "label:italic",
			"--header-lines", strconv.Itoa(len(infoLines)),
			"--color", "header:-1",
		}, "", nil)

		if selected == "" {
			return
		}

		key := strings.TrimSpace(strings.Split(selected, ":")[0])

		switch key {
		case "sketch":
			continue
		case "back":
			return
		case "quit":
			os.Exit(0)
		default:
			var single, inlineP5 bool
			if isFrag || isVert {
				inlineP5 = key == "inline"
				single = true
			} else {
				single = key == "single" || key == "standalone"
				inlineP5 = key == "inlined-p5" || key == "standalone"
			}

			defaultOut := filepath.Join(cfg.SketchDir, "dist")
			defaultOutDisplay := config.DisplayPath(defaultOut)

			outdir := selector.Prompt(language.T("build.outdir.prompt", defaultOutDisplay))
			if outdir == "" {
				outdir = defaultOut
			} else {
				outdir = config.ExpandPath(outdir)
			}

			args := []string{}
			if single {
				args = append(args, "--single")
			}
			if inlineP5 {
				args = append(args, "--inline-p5")
			}
			args = append(args, "--outdir", outdir)
			args = append(args, jsPath)

			build.RunBuild(cfg, args)
			return
		}
	}
}

func resolveP5Display(cfg config.Config) string {
	source := strings.ToLower(strings.TrimSpace(cfg.P5Source))
	if source == "" {
		source = "auto"
	}

	version := strings.TrimSpace(cfg.P5Version)
	verLabel := "unset"
	if version != "" {
		verLabel = "v" + version
	}

	cdn := fmt.Sprintf("https://cdn.jsdelivr.net/npm/p5@%s/lib/p5.min.js", cfg.P5Version)
	localPath := config.ExpandPath(cfg.P5LocalPath)
	useLocal := localPath != "" && config.FileExists(localPath)

	cdnOK := false
	if source == "auto" || source == "cdn" {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Head(cdn)
		if err == nil && resp != nil && resp.StatusCode == 200 {
			cdnOK = true
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	switch source {
	case "local":
		if useLocal {
			return "local"
		}
		return "local not found"
	case "cdn":
		if cdnOK {
			return fmt.Sprintf("cdn %s", verLabel)
		}
		return fmt.Sprintf("cdn %s unreachable", verLabel)
	case "auto":
		if cdnOK {
			return fmt.Sprintf("cdn %s", verLabel)
		}
		if useLocal {
			return "local (CDN unreachable)"
		}
		return "unavailable"
	default:
		return fmt.Sprintf("cdn %s", verLabel)
	}
}

func SelectRecordOptions(sketches []string, sketchDir string, base config.RecordConfig, p5Version, p5Source string) (*config.RecordConfig, string, string) {
	rec := base

	hasShader := false
	for _, p := range sketches {
		lower := strings.ToLower(p)
		if strings.HasSuffix(lower, ".vert") || strings.HasSuffix(lower, ".frag") {
			hasShader = true
			break
		}
	}

	fileW, fileH := 0, 0
	if hasShader {
		for _, p := range sketches {
			lower := strings.ToLower(p)
			if strings.HasSuffix(lower, ".vert") || strings.HasSuffix(lower, ".frag") {
				if data, err := os.ReadFile(p); err == nil {
					if w, h := parser.ParseSize(string(data)); w > 0 && h > 0 {
						fileW, fileH = w, h
						break
					}
				}
			}
		}
	}

	for {
		var options []string

		switch len(sketches) {
		case 0:
		case 1:
			rel, err := filepath.Rel(sketchDir, sketches[0])
			if err != nil {
				rel = sketches[0]
			}
			options = append(options, language.T("record.sketch", filepath.ToSlash(rel)))
		default:
			options = append(options, language.T("record.list", len(sketches)))
		}

		options = append(options,
			language.T("record.fps", rec.FPS),
			language.T("record.total", rec.Total),
			language.T("record.start", rec.Start),
			language.T("record.codec", rec.Codec),
			language.T("record.crf", rec.CRF),
			language.T("record.cpuUsed", rec.CPUUsed),
			language.T("record.g", rec.G),
			language.T("record.pixelDensity", rec.PixelDensity),
		)

		if hasShader {
			sizeStr := "unset"
			if rec.Width > 0 && rec.Height > 0 {
				sizeStr = fmt.Sprintf("%dx%d", rec.Width, rec.Height)
			} else if fileW > 0 && fileH > 0 {
				sizeStr = fmt.Sprintf("%dx%d (from file)", fileW, fileH)
			}
			options = append(options, language.T("record.size", sizeStr))
		}

		options = append(options,
			language.T("record.p5Version", p5Version),
			language.T("record.p5Source", p5Source),
			language.T("record.timeout", rec.Timeout),
			language.T("record.maxFail", rec.MaxFail),
			language.T("record.help"),
			language.T("record.done"),
			language.T("record.back"),
			language.T("record.quit"),
		)

		selected := selector.FzfSelect(strings.Join(options, "\n"), []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "1,7",
			"--height", "23",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
		}, "", nil)
		if selected == "" {
			return nil, "", ""
		}
		key := strings.TrimSpace(strings.Split(selected, ":")[0])

		switch key {
		case "sketch":
			continue
		case "list":
			selector.ShowSketchList(sketches, sketchDir)
			continue
		case "fps":
			if v := selector.Prompt(language.T("record.prompt.fps", rec.FPS)); v != "" {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					rec.FPS = f
				}
			}
		case "total":
			if v := selector.Prompt(language.T("record.prompt.total", rec.Total)); v != "" {
				if i, err := util.EvalIntExpr(v); err == nil {
					rec.Total = i
				} else {
					fmt.Printf(language.T("record.invalid.total")+"\n", err)
				}
			}
		case "start":
			if v := selector.Prompt(language.T("record.prompt.start", rec.Start)); v != "" {
				if i, err := strconv.Atoi(v); err == nil && i >= 0 {
					rec.Start = i
				} else {
					fmt.Println(language.T("record.invalid.start"))
				}
			}
		case "codec":
			if v := selector.Prompt(language.T("record.prompt.codec", rec.Codec)); v != "" {
				rec.Codec = v
			}
		case "crf":
			if v := selector.Prompt(language.T("record.prompt.crf", rec.CRF)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.CRF = i
				}
			}
		case "cpuUsed":
			if v := selector.Prompt(language.T("record.prompt.cpuUsed", rec.CPUUsed)); v != "" {
				rec.CPUUsed = v
			}
		case "g":
			if v := selector.Prompt(language.T("record.prompt.g", rec.G)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.G = i
				}
			}
		case "pixelDensity":
			if v := selector.Prompt(language.T("record.prompt.pixelDensity", rec.PixelDensity)); v != "" {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					rec.PixelDensity = f
				}
			}
		case "size":
			if !hasShader {
				continue
			}
			current := "unset"
			if rec.Width > 0 && rec.Height > 0 {
				current = fmt.Sprintf("%dx%d", rec.Width, rec.Height)
			} else if fileW > 0 && fileH > 0 {
				current = fmt.Sprintf("%dx%d (from file)", fileW, fileH)
			}
			if v := selector.Prompt(language.T("record.prompt.size", current)); v != "" {
				v = strings.ReplaceAll(v, "x", " ")
				v = strings.ReplaceAll(v, ",", " ")
				parts := strings.Fields(v)
				if len(parts) >= 2 {
					if w, err1 := strconv.Atoi(parts[0]); err1 == nil && w > 0 {
						if h, err2 := strconv.Atoi(parts[1]); err2 == nil && h > 0 {
							rec.Width = w
							rec.Height = h
							continue
						}
					}
				}
				fmt.Println("  invalid size (e.g. 800 600 or 800x600)")
			}
		case "p5Version":
			if v := selector.Prompt(language.T("record.prompt.p5Version", p5Version)); v != "" {
				p5Version = v
			}
		case "p5Source":
			if v := selector.Prompt(language.T("record.prompt.p5Source", p5Source)); v != "" {
				v = strings.ToLower(strings.TrimSpace(v))
				switch v {
				case "cdn", "local", "auto":
					p5Source = v
				default:
					fmt.Println(language.T("record.invalid.p5Source"))
				}
			}
		case "timeout":
			if v := selector.Prompt(language.T("record.prompt.timeout", rec.Timeout)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.Timeout = i
				}
			}
		case "maxFail":
			if v := selector.Prompt(language.T("record.prompt.maxFail", rec.MaxFail)); v != "" {
				if i, err := strconv.Atoi(v); err == nil && i > 0 {
					rec.MaxFail = i
				}
			}
		case "help":
			fmt.Println()
			fmt.Println(language.T("record.help.title"))
			fmt.Println()
			fmt.Println(language.T("record.help.fps"))
			fmt.Println(language.T("record.help.total"))
			fmt.Println(language.T("record.help.start"))
			fmt.Println(language.T("record.help.codec"))
			fmt.Println(language.T("record.help.crf"))
			fmt.Println(language.T("record.help.cpuUsed"))
			fmt.Println(language.T("record.help.g"))
			fmt.Println(language.T("record.help.pixelDensity"))
			if hasShader {
				fmt.Println(language.T("record.help.size"))
			}
			fmt.Println(language.T("record.help.p5Version"))
			fmt.Println(language.T("record.help.p5Source"))
			fmt.Println(language.T("record.help.timeout"))
			fmt.Println(language.T("record.help.maxFail"))
			fmt.Println()
			fmt.Print(language.T("record.help.press"))
			bufio.NewReader(os.Stdin).ReadString('\n')
		case "done":
			return &rec, p5Version, p5Source
		case "back":
			return nil, "", ""
		case "quit":
			os.Exit(0)
		}
	}
}

func openFolder(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}
