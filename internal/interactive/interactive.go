package interactive

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/build"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/editor"
	"github.com/yuruyurau/sketch/internal/record"
	"github.com/yuruyurau/sketch/internal/selector"
	"github.com/yuruyurau/sketch/internal/sheet"
	"github.com/yuruyurau/sketch/internal/util"
)

func RunInteractive(cfg config.Config) {
	os.MkdirAll(cfg.SketchDir, 0o755)

	for {
		modes := `today : 今日のスケッチを開く
fuzzy : 内容のあいまい検索
exact : 内容の完全一致検索
file  : ファイル名検索
add   : スケッチ作成
record: 録画する
build : ビルドする
sheet : コンタクトシートを作る
config: 設定ファイルを開く
quit  : バイバイ`

		selected := selector.FzfSelect(modes, []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "3,7",
			"--height", "20",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
			"--color", "label:italic",
		}, "")
		if selected == "" {
			return
		}
		mode := strings.TrimSpace(strings.Split(selected, ":")[0])

		switch mode {
		case "today":
			today := time.Now().Format("2006-01-02")
			jsPath := filepath.Join(cfg.SketchDir, today+".js")
			modPath := filepath.Join(cfg.SketchDir, today+".mod.js")

			jsExists := config.FileExists(jsPath)
			modExists := config.FileExists(modPath)

			var path string
			var isMod bool

			switch {
			case jsExists && !modExists:
				path = jsPath
				isMod = false
			case modExists && !jsExists:
				path = modPath
				isMod = true
			case jsExists && modExists:
				sel := selector.FzfSelect(`global  : `+today+`.js
instance: `+today+`.mod.js
back    : モード選択に戻る`, []string{
					"--prompt", "> ",
					"--layout", "reverse",
					"--style", "minimal",
					"--height", "12",
					"--border",
					"--border-label", "**sketch**",
					"--border-label-pos", "-3",
					"--color", "label:italic",
				}, "")
				if sel == "" || strings.Contains(sel, "back") {
					continue
				}
				if strings.Contains(sel, "instance") {
					path = modPath
					isMod = true
				} else {
					path = jsPath
					isMod = false
				}
			default:
				sel := selector.FzfSelect(`global   : グローバルモード (.js)
instance : インスタンスモード (.mod.js)
back     : モード選択に戻る`, []string{
					"--prompt", "> ",
					"--layout", "reverse",
					"--style", "minimal",
					"--height", "12",
					"--border",
					"--border-label", "**sketch**",
					"--border-label-pos", "-3",
					"--color", "label:italic",
				}, "")
				if sel == "" || strings.Contains(sel, "back") {
					continue
				}
				isMod = strings.HasPrefix(strings.TrimSpace(sel), "instance")
				if isMod {
					path = modPath
				} else {
					path = jsPath
				}
				util.EnsureTemplate(path, isMod)
			}
			editor.StartServerAndEdit(cfg, path, "")
			return

		case "add":
			fmt.Print("新しいスケッチ名 (空Enterで戻る): ")
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			name := strings.TrimSpace(scanner.Text())
			if name == "" {
				continue
			}

			var isMod *bool
			base := name
			lower := strings.ToLower(name)

			switch {
			case strings.HasSuffix(lower, ".mod.js"):
				b := true
				isMod = &b
				base = name[:len(name)-len(".mod.js")]
			case strings.HasSuffix(lower, ".js"):
				b := false
				isMod = &b
				base = name[:len(name)-len(".js")]
			}

			if strings.TrimSpace(base) == "" {
				fmt.Println("無効な名前です")
				continue
			}

			if isMod == nil {
				sel := selector.FzfSelect(`global   : グローバルモード (.js)
instance : インスタンスモード (.mod.js)
back     : モード選択に戻る`, []string{
					"--prompt", "> ",
					"--layout", "reverse",
					"--style", "minimal",
					"--margin", "3,7",
					"--height", "16",
					"--border",
					"--border-label", "**sketch**",
					"--border-label-pos", "-3",
					"--color", "label:italic",
				}, "")
				if sel == "" || strings.Contains(sel, "back") {
					continue
				}
				mod := strings.HasPrefix(strings.TrimSpace(sel), "instance")
				isMod = &mod
			}

			ext := ".js"
			if *isMod {
				ext = ".mod.js"
			}

			path := filepath.Join(cfg.SketchDir, base+ext)
			util.EnsureTemplate(path, *isMod)
			editor.StartServerAndEdit(cfg, path, "")
			return

		case "file":
			if path := selector.SelectFile(cfg.SketchDir); path != "" {
				editor.StartServerAndEdit(cfg, path, "")
				return
			}
			continue

		case "fuzzy", "exact":
			if path, line := selector.SelectByContent(cfg.SketchDir, mode == "exact"); path != "" {
				editor.StartServerAndEdit(cfg, path, line)
				return
			}
			continue

		case "record":
			sketches := selector.SelectFiles(cfg.SketchDir)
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
			path := selector.SelectFile(cfg.SketchDir)
			if path == "" {
				continue
			}
			RunBuildInteractive(cfg, path)
			continue

		case "sheet":
			sheet.SheetInteractive(cfg)
			continue

		case "config":
			home, err := os.UserHomeDir()
			if err != nil {
				log.Fatal(err)
			}
			configPath := filepath.Join(home, ".config", "sketch", "config.json")
			editor.OpenEditor(editor.ResolveEditor(cfg.Editor), configPath, "")

		case "quit":
			return

		default:
			log.Println("未対応のモードです")
		}
	}
}

func RunBuildInteractive(cfg config.Config, jsPath string) {
	p5Info := resolveP5Display(cfg)

	rel, err := filepath.Rel(cfg.SketchDir, jsPath)
	if err != nil {
		rel = jsPath
	}
	sketchLine := fmt.Sprintf("sketch    : %s", filepath.ToSlash(rel))

	infoLines := []string{
		"Note:",
		"  assets (images, videos, fonts…) not copied.",
		"  Please copy them manually, keeping structure.",
		"",
		"p5: " + p5Info,
		"",
	}

	menuLines := []string{
		sketchLine,
		"split     : HTML + JS (external p5)",
		"single    : Single HTML (external p5)",
		"inlined-p5: HTML + JS (inlined p5)",
		"standalone: Standalone HTML (all inlined)",
		"back      : 戻る",
		"quit      : 終了",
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
		}, "")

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
			single := key == "single" || key == "standalone"
			inlineP5 := key == "inlined-p5" || key == "standalone"

			defaultOut := filepath.Join(cfg.SketchDir, "dist")
			defaultOutDisplay := config.DisplayPath(defaultOut)

			outdir := selector.Prompt(fmt.Sprintf("出力ディレクトリ (空enterで %s): ", defaultOutDisplay))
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
	for {
		var options []string

		switch len(sketches) {
		case 0:
		case 1:
			rel, err := filepath.Rel(sketchDir, sketches[0])
			if err != nil {
				rel = sketches[0]
			}
			options = append(options, fmt.Sprintf("sketch      : %s", filepath.ToSlash(rel)))
		default:
			options = append(options, fmt.Sprintf("list        : 対象一覧 (%d)", len(sketches)))
		}

		options = append(options,
			fmt.Sprintf("fps         : %g", rec.FPS),
			fmt.Sprintf("total       : %d", rec.Total),
			fmt.Sprintf("start       : %d", rec.Start),
			fmt.Sprintf("codec       : %s", rec.Codec),
			fmt.Sprintf("crf         : %d", rec.CRF),
			fmt.Sprintf("cpuUsed     : %s", rec.CPUUsed),
			fmt.Sprintf("g           : %d", rec.G),
			fmt.Sprintf("pixelDensity: %g", rec.PixelDensity),
			fmt.Sprintf("p5Version   : %s", p5Version),
			fmt.Sprintf("p5Source    : %s", p5Source),
			fmt.Sprintf("timeout     : %d min (0=none)", rec.Timeout),
			fmt.Sprintf("maxFail     : %d", rec.MaxFail),
			"help        : 使い方",
			"done        : 録画を開始",
			"back        : 戻る",
			"quit        : 終了",
		)

		selected := selector.FzfSelect(strings.Join(options, "\n"), []string{
			"--prompt", "> ",
			"--layout", "reverse",
			"--style", "minimal",
			"--margin", "3,7",
			"--height", "27",
			"--border",
			"--border-label", "**sketch**",
			"--border-label-pos", "-3",
		}, "")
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
			if v := selector.Prompt(fmt.Sprintf("fps (現在: %g): ", rec.FPS)); v != "" {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					rec.FPS = f
				}
			}
		case "total":
			if v := selector.Prompt(fmt.Sprintf("total (現在: %d): ", rec.Total)); v != "" {
				if i, err := util.EvalIntExpr(v); err == nil {
					rec.Total = i
				} else {
					fmt.Printf("  invalid: %v\n", err)
				}
			}
		case "start":
			if v := selector.Prompt(fmt.Sprintf("start (現在: %d): ", rec.Start)); v != "" {
				if i, err := strconv.Atoi(v); err == nil && i >= 0 {
					rec.Start = i
				} else {
					fmt.Println("  invalid: must be an integer >= 0")
				}
			}
		case "codec":
			if v := selector.Prompt(fmt.Sprintf("codec (現在: %s / vp9 or h264): ", rec.Codec)); v != "" {
				rec.Codec = v
			}
		case "crf":
			if v := selector.Prompt(fmt.Sprintf("crf (現在: %d): ", rec.CRF)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.CRF = i
				}
			}
		case "cpuUsed":
			if v := selector.Prompt(fmt.Sprintf("cpuUsed (現在: %s): ", rec.CPUUsed)); v != "" {
				rec.CPUUsed = v
			}
		case "g":
			if v := selector.Prompt(fmt.Sprintf("g (現在: %d): ", rec.G)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.G = i
				}
			}
		case "pixelDensity":
			if v := selector.Prompt(fmt.Sprintf("pixelDensity (現在: %g): ", rec.PixelDensity)); v != "" {
				if f, err := strconv.ParseFloat(v, 64); err == nil {
					rec.PixelDensity = f
				}
			}
		case "p5Version":
			if v := selector.Prompt(fmt.Sprintf("p5Version (現在: %s): ", p5Version)); v != "" {
				p5Version = v
			}
		case "p5Source":
			if v := selector.Prompt(fmt.Sprintf("p5Source (現在: %s / cdn, local, auto): ", p5Source)); v != "" {
				v = strings.ToLower(strings.TrimSpace(v))
				switch v {
				case "cdn", "local", "auto":
					p5Source = v
				default:
					fmt.Println("  → cdn / local / auto のいずれかを指定してください")
				}
			}
		case "timeout":
			if v := selector.Prompt(fmt.Sprintf("timeout minutes (現在: %d, 0=none): ", rec.Timeout)); v != "" {
				if i, err := strconv.Atoi(v); err == nil {
					rec.Timeout = i
				}
			}
		case "maxFail":
			if v := selector.Prompt(fmt.Sprintf("maxFail (現在: %d): ", rec.MaxFail)); v != "" {
				if i, err := strconv.Atoi(v); err == nil && i > 0 {
					rec.MaxFail = i
				}
			}
		case "help":
			fmt.Println()
			fmt.Println("record options:")
			fmt.Println()
			fmt.Println("  fps           frames per second")
			fmt.Println("  total         frames to record (number or formula like 60*30+140)")
			fmt.Println("  start         starting frame (frames to skip from 0)")
			fmt.Println("  codec         vp9 (webm) / h264 (mp4)")
			fmt.Println("  crf           15-35 (vp9) / 18-28 (h264)")
			fmt.Println("  cpuUsed       vp9 speed/quality tradeoff (0-5)")
			fmt.Println("  g             keyframe interval")
			fmt.Println("  pixelDensity  resolution multiplier")
			fmt.Println("  p5Version     p5.js version")
			fmt.Println("  p5Source      p5.js source (cdn / local / auto)")
			fmt.Println("  timeout       timeout in minutes (0 = none)")
			fmt.Println("  maxFail       max consecutive failures")
			fmt.Println()
			fmt.Print("Press Enter to return...")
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
