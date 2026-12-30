package selector

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
	"github.com/yuruyurau/sketch/internal/util"
)

func Prompt(msg string) string {
	fmt.Print(msg)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func FzfSelect(input string, extraArgs []string, dir string, env []string) string {
	args := append(extraArgs,
		"--expect", "ctrl-q",
		"--bind", "ctrl-q:accept",
	)

	cmd := exec.Command("fzf", args...)
	if dir != "" {
		cmd.Dir = dir
	}

	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	} else {
		cmd.Stdin = os.Stdin
	}

	cmd.Stderr = os.Stderr

	if len(env) > 0 {
		cmd.Env = env
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ""
	}
	if err := cmd.Start(); err != nil {
		return ""
	}

	out, err := io.ReadAll(stdout)
	cmd.Wait()
	if err != nil {
		return ""
	}

	raw := strings.TrimRight(string(out), "\r\n")
	lines := strings.SplitN(raw, "\n", 2)

	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "ctrl-q" {
		os.Exit(0)
	}

	if len(lines) == 2 {
		return strings.TrimSpace(lines[1])
	}
	return strings.TrimSpace(lines[0])
}

func sortFiles(dir string, lines []string, fzfSort string) {
	if fzfSort == "" || fzfSort == "default" {
		return
	}

	descending := strings.HasSuffix(fzfSort, "-")
	key := strings.TrimSuffix(strings.TrimSuffix(fzfSort, "+"), "-")

	sort.SliceStable(lines, func(i, j int) bool {
		a, b := lines[i], lines[j]
		less := false

		switch key {
		case "name":
			less = a < b
		case "mtime":
			ta := fileMtime(dir, a)
			tb := fileMtime(dir, b)
			less = ta.Before(tb)
		default:
			return false
		}

		if descending {
			return !less
		}
		return less
	})
}

func fileMtime(dir, rel string) time.Time {
	info, err := os.Stat(filepath.Join(dir, rel))
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func buildPreview(layout, size, extra string) (string, string) {
	suffix := size
	if extra != "" {
		suffix += "," + extra
	}

	base := fmt.Sprintf("right,%[1]s|down,%[1]s|up,%[1]s|left,%[1]s", suffix)
	if before, after, found := strings.Cut(base, layout+","+suffix); found {
		before = strings.Trim(before, "|")
		after = strings.Trim(after, "|")

		var parts []string
		if after != "" {
			parts = append(parts, after)
		}
		if before != "" {
			parts = append(parts, before)
		}
		parts = append(parts, layout+","+suffix)
		base = strings.Join(parts, "|")
	}

	return "border," + layout + "," + suffix, "ctrl-l:change-preview-window(" + base + ")"
}

func previewFile(layout, size string) (string, string) {
	return buildPreview(layout, size, "")
}

func previewText(layout, size, extra string) (string, string) {
	return buildPreview(layout, size, extra)
}

func SelectFile(sketchDir, fzfSort, fzfPreviewSize, fzfPreviewLayout string) string {
	args := []string{
		"--type", "f",
		"--extension", "js",
		"--extension", "frag",
		"--extension", "vert",
		"--path-separator", "/",
		"--hidden",
		"--follow",
		"--exclude", ".git",
		"--exclude", ".ignore",
		"--exclude", ".gitignore",
		"--no-require-git",
	}
	args = append(args, ".")
	fd := exec.Command("fd", args...)
	fd.Dir = sketchDir
	out, err := fd.Output()
	if err != nil {
		return ""
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	sortFiles(sketchDir, lines, fzfSort)

	input := strings.Join(lines, "\n")

	window, cycle := previewFile(fzfPreviewLayout, fzfPreviewSize)

	fzfArgs := []string{
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "header:-1,pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "4%,3%",
		"--highlight-line",
		"--preview", "bat -n --style=plain --color=always --wrap=never {}",
		// "--preview-window", "border,hidden,70%",
		"--preview-window", window,
		"--preview-label", " Preview ",
		// "--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept,ctrl-l:change-preview-window(right,70%|down,70%|up,70%|left,70%|)",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept," + cycle,
		"--cycle",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" {
		return ""
	}

	return filepath.Join(sketchDir, selected)
}

func SelectFiles(sketchDir, fzfSort, fzfPreviewSize, fzfPreviewLayout string) []string {
	args := []string{
		"--type", "f",
		"--extension", "js",
		"--extension", "frag",
		"--extension", "vert",
		"--path-separator", "/",
		"--hidden",
		"--follow",
		"--exclude", ".git",
		"--exclude", ".ignore",
		"--exclude", ".gitignore",
		"--no-require-git",
		".",
	}
	fd := exec.Command("fd", args...)
	fd.Dir = sketchDir
	out, err := fd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	sortFiles(sketchDir, lines, fzfSort)

	input := strings.Join(lines, "\n")

	window, cycle := previewFile(fzfPreviewLayout, fzfPreviewSize)

	fzfArgs := []string{
		"--multi",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\ntab   : toggle next\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "header:-1,pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		// "--marker", "<",
		"--margin", "4%,3%",
		"--highlight-line",
		"--preview", "bat -n --style=plain --color=always --wrap=never {}",
		"--preview-window", window,
		"--preview-label", " Preview ",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,ctrl-a:select-all,ctrl-d:deselect-all," + cycle,
		"--cycle",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" {
		return nil
	}

	lines = strings.Split(selected, "\n")

	var paths []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			paths = append(paths, filepath.Join(sketchDir, line))
		}
	}
	return paths
}

func SelectByContent(sketchDir string, isRg bool, fzfPreviewSize, fzfPreviewLayout string) (string, string, string) {
	// 1. fuzzy モード
	if !isRg {
		args := []string{
			"--line-number",
			"--with-filename",
			"--no-heading",
			"--color=never",
			"--path-separator", "/",
			"--smart-case",
			"--hidden",
			"--follow",
			"--no-require-git",
			"--max-columns=300",
			"--max-columns-preview",
			"--type-add", "sketch:*.{js,frag,vert}",
			"--type", "sketch",
			"--glob", "!.git/**",
			"--glob", "!.ignore",
			"--glob", "!**/.ignore",
			"--glob", "!.gitignore",
			"--glob", "!**/.gitignore",
			"",
		}

		rg := exec.Command("rg", args...)
		rg.Dir = sketchDir
		out, err := rg.Output()
		if err != nil {
			return "", "", ""
		}

		window, cycle := previewText(fzfPreviewLayout, fzfPreviewSize, "+{2}+3/3")

		fzfArgs := []string{
			"--delimiter", ":",
			"--nth", "3..",
			"--freeze-left", "2",
			"--layout", "reverse",
			"--style", "minimal",
			"--header", "< ? for help",
			"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
			"--bind", ".:change-header(< ? for help)+put(.)",
			"--color", "header:-1,pointer:-1,info:-1,border:-1",
			"--info", "inline-right",
			"--pointer", ">",
			"--prompt", "> ",
			"--margin", "4%,3%",
			"--highlight-line",
			"--preview", "bat -n --style=plain --color=always --wrap=never --highlight-line {2} -- {1}",
			"--preview-window", window,
			"--preview-label", " Preview ",
			"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept," + cycle,
			"--cycle",
		}

		input := string(out)
		selected := FzfSelect(input, fzfArgs, sketchDir, nil)

		if selected == "" {
			return "", "", ""
		}

		parts := strings.SplitN(selected, ":", 3)
		if len(parts) < 2 {
			return "", "", ""
		}
		return filepath.Join(sketchDir, parts[0]), parts[1], "1"
	}

	// 2. rg モード
	colorOpts := "--color=always --colors path:none --colors match:fg:6 --colors match:style:bold"
	baseOpts := `--path-separator / --smart-case --hidden --follow --no-require-git --max-columns=300 --max-columns-preview --type-add sketch:*.{js,frag,vert} --type sketch --glob "!.git/**" --glob "!.ignore" --glob "!**/.ignore" --glob "!.gitignore" --glob "!**/.gitignore"`

	rgEmpty := fmt.Sprintf(`rg --column --line-number --with-filename --no-heading %s %s ""`, colorOpts, baseOpts)
	rgQuery := fmt.Sprintf(`rg --vimgrep %s %s -- {q}`, colorOpts, baseOpts)

	var startBind, changeBind, toggleBind string
	if runtime.GOOS == "windows" {
		emptyCmd := fmt.Sprintf(`(%s) || ver > nul`, rgEmpty)
		emptyEsc := fmt.Sprintf(`(%s^) ^|^| ver ^> nul`, rgEmpty)
		queryEsc := fmt.Sprintf(`(%s^) ^|^| ver ^> nul`, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if {q}=="" (echo reload:%s) else (echo reload:%s)`, emptyEsc, queryEsc)
		toggleBind = fmt.Sprintf(`ctrl-g:transform:if "%%FZF_PROMPT%%"=="fuzzy> " (echo disable-search+clear-query+change-prompt(^> ^)+rebind(change^)+reload:%s) else (echo unbind(change^)+enable-search+clear-query+change-prompt(fuzzy^> ^))`, emptyEsc)
	} else {
		emptyCmd := fmt.Sprintf(`{ %s; } || true`, rgEmpty)
		queryCmd := fmt.Sprintf(`{ %s; } || true`, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if [ -z {q} ]; then echo 'reload:%s'; else echo 'reload:%s'; fi`, emptyCmd, queryCmd)
		toggleBind = fmt.Sprintf(`ctrl-g:transform:if [ "$FZF_PROMPT" = "fuzzy> " ]; then echo 'disable-search+clear-query+change-prompt(> )+rebind(change)+reload:%s'; else echo 'unbind(change)+enable-search+clear-query+change-prompt(fuzzy> )'; fi`, emptyCmd)
	}

	window, cycle := previewText(fzfPreviewLayout, fzfPreviewSize, "+{2}+3/3")

	fzfArgs := []string{
		"--delimiter", ":",
		"--nth", "4..",
		"--disabled",
		"--ansi",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "header:-1,pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "4%,3%",
		"--highlight-line",
		"--preview", "bat -n --style=plain --color=always --wrap=never --highlight-line {2} -- {1}",
		"--preview-window", window,
		"--preview-label", " Preview ",
		"--bind", startBind,
		"--bind", changeBind,
		"--bind", toggleBind,
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept," + cycle,
		"--cycle",
		"--no-hscroll",
	}

	var fzfEnv []string
	for _, e := range os.Environ() {
		if runtime.GOOS == "windows" && strings.HasPrefix(e, "SHELL=") {
			continue
		}
		fzfEnv = append(fzfEnv, e)
	}
	if runtime.GOOS == "windows" {
		fzfEnv = append(fzfEnv, "SHELL=cmd.exe")
	}

	restoreCP := ensureUTF8Console()
	defer restoreCP()

	selected := FzfSelect("", fzfArgs, sketchDir, fzfEnv)

	if selected == "" {
		return "", "", ""
	}

	parts := strings.SplitN(selected, ":", 4)
	if len(parts) < 3 {
		return "", "", ""
	}
	return filepath.Join(sketchDir, parts[0]), parts[1], parts[2]
}

func SelectByHybrid(sketchDir string, fzfPreviewSize, fzfPreviewLayout string) (string, string, string) {
	colorOpts := "--color=never"
	baseOpts := `--path-separator / --smart-case --hidden --follow --no-require-git --max-columns=300 --max-columns-preview --type-add sketch:*.{js,frag,vert} --type sketch --glob "!.git/**" --glob "!.ignore" --glob "!**/.ignore" --glob "!.gitignore" --glob "!**/.gitignore"`

	rgEmpty := fmt.Sprintf(`rg --column --line-number --with-filename --no-heading %s %s ""`, colorOpts, baseOpts)
	rgQuery := fmt.Sprintf(`rg --vimgrep %s %s -- {q}`, colorOpts, baseOpts)

	var startBind, changeBind string
	if runtime.GOOS == "windows" {
		emptyCmd := fmt.Sprintf(`(%s) || ver > nul`, rgEmpty)
		emptyEsc := fmt.Sprintf(`(%s^) ^|^| ver ^> nul`, rgEmpty)
		queryEsc := fmt.Sprintf(`(%s^) ^|^| ver ^> nul`, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if {q}=="" (echo reload:%s) else (echo reload:%s)`, emptyEsc, queryEsc)
	} else {
		emptyCmd := fmt.Sprintf(`{ %s; } || true`, rgEmpty)
		queryCmd := fmt.Sprintf(`{ %s; } || true`, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if [ -z {q} ]; then echo 'reload:%s'; else echo 'reload:%s'; fi`, emptyCmd, queryCmd)
	}

	window, cycle := previewText(fzfPreviewLayout, fzfPreviewSize, "+{2}+3/3")

	fzfArgs := []string{
		"--delimiter", ":",
		"--nth", "4..",
		"--freeze-left", "3",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "header:-1,pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "4%,3%",
		"--highlight-line",
		"--preview", "bat -n --style=plain --color=always --wrap=never --highlight-line {2} -- {1}",
		"--preview-window", window,
		"--preview-label", " Preview ",
		"--bind", startBind,
		"--bind", changeBind,
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept," + cycle,
		"--cycle",
	}

	var fzfEnv []string
	for _, e := range os.Environ() {
		if runtime.GOOS == "windows" && strings.HasPrefix(e, "SHELL=") {
			continue
		}
		fzfEnv = append(fzfEnv, e)
	}
	if runtime.GOOS == "windows" {
		fzfEnv = append(fzfEnv, "SHELL=cmd.exe")
	}

	restoreCP := ensureUTF8Console()
	defer restoreCP()

	selected := FzfSelect("", fzfArgs, sketchDir, fzfEnv)

	if selected == "" {
		return "", "", ""
	}

	parts := strings.SplitN(selected, ":", 4)
	if len(parts) < 3 {
		return "", "", ""
	}
	return filepath.Join(sketchDir, parts[0]), parts[1], parts[2]
}

func SelectByAstGrep(sketchDir, fzfPreviewSize, fzfPreviewLayout string) (string, string, string) {
	type pattern struct {
		kind string
		pat  string
	}

	patterns := []pattern{
		// functions
		{"fnc", "function $NAME($$PARAMS) { $$BODY }"},
		{"fnc", "const $NAME = ($$PARAMS) => { $$BODY }"},
		{"fnc", "const $NAME = ($$PARAMS) => $EXPR"},
		{"fnc", "$NAME($$PARAMS) { $$BODY }"},
		{"fnc", "class $CLASS { $NAME($$PARAMS) { $$BODY } }"},
		{"fnc", "async function $NAME($$PARAMS) { $$BODY }"},
		{"fnc", "const $NAME = async ($$PARAMS) => { $$BODY }"},
		{"fnc", "p.$NAME = function($$$) { $$$ }"},
		{"fnc", "$NAME = function($$$) { $$$ }"},

		// exports
		{"exp", "export { $$SYMBOLS }"},
		{"exp", "export default function $NAME($$) { $$ }"},
		{"exp", "export default $VALUE"},
		{"exp", "export const $NAME = $VALUE"},
		{"exp", "export function $NAME($$) { $$ }"},
		{"exp", "export class $NAME { $$ }"},
		{"exp", "export { $$SYMBOLS } from $MODULE"},
		{"exp", "export * from $MODULE"},
		{"exp", "export type $TYPE = $DEF"},
		{"exp", "export interface $INTERFACE { $$ }"},

		// colors
		{"col", "background($$$)"},
		{"col", "fill($$$)"},
		{"col", "stroke($$$)"},
		{"col", "color($$$)"},
		{"col", "colorMode($$$)"},
		{"col", "$P.background($$$)"},
		{"col", "$P.fill($$$)"},
		{"col", "$P.stroke($$$)"},
		{"col", "$P.color($$$)"},
		{"col", "$P.colorMode($$$)"},

		// graphics
		// {"gfx", "createCanvas($$$)"},
		{"gfx", "createGraphics($$$)"},
		// {"gfx", "$P.createCanvas($$$)"},
		{"gfx", "$P.createGraphics($$$)"},

		// events
		{"evt", "function mousePressed($$$) { $$$ }"},
		{"evt", "function mouseClicked($$$) { $$$ }"},
		{"evt", "function mouseMoved($$$) { $$$ }"},
		{"evt", "function mouseDragged($$$) { $$$ }"},
		{"evt", "function mouseWheel($$$) { $$$ }"},
		{"evt", "function keyPressed($$$) { $$$ }"},
		{"evt", "function keyReleased($$$) { $$$ }"},
		{"evt", "function touchStarted($$$) { $$$ }"},
		{"evt", "function touchMoved($$$) { $$$ }"},
		{"evt", "function doubleClicked($$$) { $$$ }"},

		{"evt", "$P.mousePressed = $$$"},
		{"evt", "$P.mouseClicked = $$$"},
		{"evt", "$P.mouseMoved = $$$"},
		{"evt", "$P.mouseDragged = $$$"},
		{"evt", "$P.mouseWheel = $$$"},
		{"evt", "$P.keyPressed = $$$"},
		{"evt", "$P.keyReleased = $$$"},
		{"evt", "$P.touchStarted = $$$"},
		{"evt", "$P.touchMoved = $$$"},
		{"evt", "$P.doubleClicked = $$$"},

		// graphics / shader
		{"shd", "createShader($$$)"},
		{"shd", "loadShader($$$)"},
		{"shd", "shader($SHADER)"},

		// classes
		{"cls", "class $NAME { $$$ }"},
		{"cls", "class $NAME extends $BASE { $$$ }"},

		// media / assets
		{"ast", "loadImage($$$)"},
		{"ast", "loadFont($$$)"},
		{"ast", "loadSound($$$)"},
		{"ast", "$P.loadImage($$$)"},
		{"ast", "$P.loadFont($$$)"},
		{"ast", "$P.loadSound($$$)"},

		{"ins", "new p5($$$)"},
	}

	type sgMatch struct {
		Text  string `json:"text"`
		File  string `json:"file"`
		Range struct {
			Start struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"range"`
		MetaVariables struct {
			Single map[string]struct {
				Text string `json:"text"`
			} `json:"single"`
		} `json:"metaVariables"`
	}

	var (
		mu    sync.Mutex
		lines []string
		wg    sync.WaitGroup
		sem   = make(chan struct{}, runtime.NumCPU())
		done  atomic.Int32
	)

	sp := util.NewSpinner("scanning sketches...")
	sp.Start()
	defer sp.Stop()

	for i, p := range patterns {
		wg.Add(1)
		go func(i int, p pattern) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			cmd := exec.Command("ast-grep",
				"-p", p.pat,
				"--lang", "js",
				"--json=stream",
				"--globs", "!**/.git/**",
				"--globs", "!.ignore",
				"--globs", "!**/.ignore",
				"--globs", "!.gitignore",
				"--globs", "!**/.gitignore",
			)
			cmd.Dir = sketchDir
			out, err := cmd.Output()
			if err != nil || len(out) == 0 {
				done.Add(1)
				sp.Update(fmt.Sprintf("scanning (%d/%d)...", done.Load(), len(patterns)))
				return
			}

			scanner := bufio.NewScanner(bytes.NewReader(out))
			var local []string
			for scanner.Scan() {
				var m sgMatch
				if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
					continue
				}

				display := m.Text
				if p.kind == "fnc" || p.kind == "exp" {
					if name, ok := m.MetaVariables.Single["NAME"]; ok && name.Text != "" {
						display = name.Text
					} else if name, ok := m.MetaVariables.Single["CLASS"]; ok && name.Text != "" {
						display = name.Text
					} else if name, ok := m.MetaVariables.Single["TYPE"]; ok && name.Text != "" {
						display = name.Text
					} else if name, ok := m.MetaVariables.Single["INTERFACE"]; ok && name.Text != "" {
						display = name.Text
					}
					if display == m.Text && len(display) > 50 {
						display = display[:47] + "..."
					}
				}
				display = strings.Join(strings.Fields(display), " ")

				lineNum := m.Range.Start.Line + 1
				// local = append(local, fmt.Sprintf("[%s] %-34s\t%s\t%d", p.kind, display, m.File, lineNum))
				local = append(local, fmt.Sprintf("[%s] %-34s\t%-17s\t%d", p.kind, display, m.File, lineNum))
			}

			mu.Lock()
			lines = append(lines, local...)
			mu.Unlock()

			done.Add(1)
			sp.Update(fmt.Sprintf("scanning (%d/%d)...", done.Load(), len(patterns)))
		}(i, p)
	}
	wg.Wait()
	sp.Stop()

	input := strings.Join(lines, "\n")

	window, cycle := previewText(fzfPreviewLayout, fzfPreviewSize, "+{3}+3/3")

	fzfArgs := []string{
		"--delimiter", "\t",
		"--tabstop", "1",
		"--ansi",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "header:-1,pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "4%,3%",
		"--highlight-line",
		"--preview", "bat -n --style=plain --color=always --wrap=never --highlight-line {3} -- {2}",
		"--preview-window", window,
		"--preview-label", " Preview ",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept," + cycle,
		"--cycle",
		"--no-hscroll",
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" {
		return "", "", ""
	}

	parts := strings.SplitN(selected, "\t", 3)
	if len(parts) < 3 {
		return "", "", ""
	}
	file := strings.TrimSpace(parts[1])
	return filepath.Join(sketchDir, file), parts[2], "1"
}

func SelectOutput(cfg config.Config) []struct {
	Path  string
	IsDir bool
} {
	var lines []string
	lines = append(lines, language.T("output.record"))
	lines = append(lines, language.T("output.build"))
	lines = append(lines, language.T("output.sheet"))

	buildDir := filepath.Join(cfg.SketchDir, "dist")
	sheetDir := filepath.Join(cfg.SketchDir, "sheet")

	sortNames := func(dir string, names []string) {
		sort.SliceStable(names, func(i, j int) bool {
			a, b := names[i], names[j]
			switch cfg.FzfSort {
			case "mtime+":
				return fileMtime(dir, a).Before(fileMtime(dir, b))
			case "mtime-":
				return fileMtime(dir, a).After(fileMtime(dir, b))
			case "name+":
				return a < b
			case "name-":
				return a > b
			default:
				return a < b
			}
		})
	}

	if files, err := os.ReadDir(cfg.OutDir); err == nil {
		var names []string
		for _, f := range files {
			if !f.IsDir() {
				names = append(names, f.Name())
			}
		}
		sortNames(cfg.OutDir, names)
		for _, name := range names {
			lines = append(lines, "record/"+name)
		}
	}

	if files, err := os.ReadDir(buildDir); err == nil {
		var names []string
		for _, f := range files {
			if !f.IsDir() {
				names = append(names, f.Name())
			}
		}
		sortNames(buildDir, names)
		for _, name := range names {
			lines = append(lines, "build/"+name)
		}
	}

	if files, err := os.ReadDir(sheetDir); err == nil {
		var names []string
		for _, f := range files {
			if !f.IsDir() {
				names = append(names, f.Name())
			}
		}
		sortNames(sheetDir, names)
		for _, name := range names {
			lines = append(lines, "sheet/"+name)
		}
	}

	selected := FzfSelect(strings.Join(lines, "\n"), []string{
		"--multi",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nctrl+[: back\ntab   : toggle next\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "pointer:-1,info:-1,border:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "11%,6.5%",
		"--highlight-line",
		"--bind", "J:preview-down,K:preview-up,ctrl-q:abort,ctrl-a:select-all,ctrl-d:deselect-all",
		"--cycle",
		"--no-hscroll",
	}, cfg.SketchDir, nil)

	if strings.TrimSpace(selected) == "" {
		return nil
	}

	var items []struct {
		Path  string
		IsDir bool
	}
	for line := range strings.SplitSeq(selected, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		switch line {
		case language.T("output.record"):
			items = append(items, struct {
				Path  string
				IsDir bool
			}{cfg.OutDir, true})
		case language.T("output.build"):
			items = append(items, struct {
				Path  string
				IsDir bool
			}{buildDir, true})
		case language.T("output.sheet"):
			items = append(items, struct {
				Path  string
				IsDir bool
			}{sheetDir, true})
		default:
			var full string
			switch {
			case strings.HasPrefix(line, "record/"):
				full = filepath.Join(cfg.OutDir, strings.TrimPrefix(line, "record/"))
			case strings.HasPrefix(line, "build/"):
				full = filepath.Join(buildDir, strings.TrimPrefix(line, "build/"))
			case strings.HasPrefix(line, "sheet/"):
				full = filepath.Join(sheetDir, strings.TrimPrefix(line, "sheet/"))
			}
			if full != "" {
				items = append(items, struct {
					Path  string
					IsDir bool
				}{full, false})
			}
		}
	}
	return items
}

func ShowSketchList(sketches []string, sketchDir, fzfPreviewSize, fzfPreviewLayout string) {
	var buf strings.Builder
	for _, s := range sketches {
		rel, err := filepath.Rel(sketchDir, s)
		if err != nil {
			rel = s
		}
		buf.WriteString(filepath.ToSlash(rel))
		buf.WriteByte('\n')
	}

	window, cycle := previewFile(fzfPreviewLayout, fzfPreviewSize)

	_ = FzfSelect(buf.String(), []string{
		"--no-multi",
		"--layout", "reverse",
		"--style", "minimal",
		"--header", "< ? for help",
		"--bind", "?:change-header( \nenter  : back\nctrl+[: back\nctrl+t: preview\nctrl+l: layout\n.     : reset help\n )+put(?)",
		"--bind", ".:change-header(< ? for help)+put(.)",
		"--color", "pointer:-1,info:-1",
		"--info", "inline-right",
		"--pointer", ">",
		"--prompt", "> ",
		"--margin", "1,7",
		"--height", "60%",
		"--border",
		"--border-label", "**sketch**",
		"--border-label-pos", "-3",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", window,
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,enter:abort,esc:abort,ctrl-q:abort," + cycle,
	}, sketchDir, nil)
}
