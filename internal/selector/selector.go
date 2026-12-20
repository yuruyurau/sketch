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

	raw := strings.TrimRight(string(out), "\n")
	lines := strings.SplitN(raw, "\n", 2)

	if len(lines) > 0 && lines[0] == "ctrl-q" {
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

func SelectFile(sketchDir, fzfSort string) string {
	args := []string{
		"--type", "f",
		"--extension", "js",
		"--extension", "frag",
		"--extension", "vert",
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

	back := language.T("selector.back")
	input := back + "\n" + strings.Join(lines, "\n")

	fzfArgs := []string{
		"--layout", "reverse",
		"--style", "minimal",
		"--margin", "11%,6.5%",
		"--highlight-line",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", "hidden,border,right,50%",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
		"--cycle",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" || strings.TrimSpace(selected) == back {
		return ""
	}

	return filepath.Join(sketchDir, selected)
}

func SelectFiles(sketchDir, fzfSort string) []string {
	args := []string{
		"--type", "f",
		"--extension", "js",
		"--extension", "frag",
		"--extension", "vert",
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

	back := language.T("selector.back")
	input := back + "\n" + strings.Join(lines, "\n")

	fzfArgs := []string{
		"--multi",
		"--layout", "reverse",
		"--style", "minimal",
		"--margin", "11%,6.5%",
		"--highlight-line",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", "hidden,border,right,50%",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,ctrl-a:select-all,ctrl-d:deselect-all",
		"--cycle",
		"--prompt", "> ",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" {
		return nil
	}

	lines = strings.Split(selected, "\n")

	if len(lines) == 1 && strings.TrimSpace(lines[0]) == back {
		return nil
	}

	var paths []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && line != back {
			paths = append(paths, filepath.Join(sketchDir, line))
		}
	}
	return paths
}

func SelectByContent(sketchDir string, isRg bool) (string, string, string) {
	back := language.T("selector.back")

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

		fzfArgs := []string{
			"--delimiter", ":",
			"--nth", "3..",
			"--style", "minimal",
			"--layout", "reverse",
			"--margin", "11%,6.5%",
			"--highlight-line",
			"--preview", "bat --style=plain --color=always --wrap=never --highlight-line {2} -- {1}",
			"--preview-window", "hidden,border,right,50%,+{2}+3/3",
			"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
			"--cycle",
			"--no-hscroll",
		}

		input := back + "\n" + string(out)
		selected := FzfSelect(input, fzfArgs, sketchDir, nil)

		if selected == "" || strings.TrimSpace(selected) == back {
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
		emptyCmd := fmt.Sprintf(`(chcp 65001 > nul & echo %s & %s) || ver > nul`, back, rgEmpty)

		emptyEsc := fmt.Sprintf(`(chcp 65001 ^> nul ^& echo %s ^& %s^) ^|^| ver ^> nul`, back, rgEmpty)
		queryEsc := fmt.Sprintf(`(chcp 65001 ^> nul ^& echo %s ^& %s^) ^|^| ver ^> nul`, back, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if {q}=="" (echo reload:%s) else (echo reload:%s)`, emptyEsc, queryEsc)
		toggleBind = fmt.Sprintf(`ctrl-g:transform:if "%%FZF_PROMPT%%"=="fuzzy> " (echo disable-search+clear-query+change-prompt(^> ^)+rebind(change^)+reload:%s) else (echo unbind(change^)+enable-search+clear-query+change-prompt(fuzzy^> ^))`, emptyEsc)
		// toggleBind = fmt.Sprintf(`ctrl-g:transform:if "%%FZF_PROMPT%%"=="fuzzy> " (echo disable-search+clear-query+change-prompt(^> ^)+change-header(:: ^<ctrl-g^> to fuzzy^)+rebind(change^)+reload:%s) else (echo unbind(change^)+enable-search+clear-query+change-prompt(fuzzy^> ^)+change-header(:: ^<ctrl-g^> to ripgrep^))`, emptyEsc)
	} else {
		emptyCmd := fmt.Sprintf(`{ printf '%%s\n' %q; %s; } || true`, back, rgEmpty)
		queryCmd := fmt.Sprintf(`{ printf '%%s\n' %q; %s; } || true`, back, rgQuery)

		startBind = "start:reload:" + emptyCmd
		changeBind = fmt.Sprintf(`change:transform:if [ -z {q} ]; then echo 'reload:%s'; else echo 'reload:%s'; fi`, emptyCmd, queryCmd)
		toggleBind = fmt.Sprintf(`ctrl-g:transform:if [ "$FZF_PROMPT" = "fuzzy> " ]; then echo 'disable-search+clear-query+change-prompt(> )+rebind(change)+reload:%s'; else echo 'unbind(change)+enable-search+clear-query+change-prompt(fuzzy> )'; fi`, emptyCmd)
		// toggleBind = fmt.Sprintf(`ctrl-g:transform:if [ "$FZF_PROMPT" = "fuzzy> " ]; then echo 'disable-search+clear-query+change-prompt(> )+change-header(:: <ctrl-g> to fuzzy)+rebind(change)+reload:%s'; else echo 'unbind(change)+enable-search+clear-query+change-prompt(fuzzy> )+change-header(:: <ctrl-g> to ripgrep)'; fi`, emptyCmd)
	}

	fzfArgs := []string{
		"--disabled",
		"--ansi",
		"--style", "minimal",
		"--prompt", "> ",
		"--info", "inline-right",
		// "--header", ":: <ctrl-g> to fuzzy",
		"--delimiter", ":",
		"--nth", "4..",
		"--layout", "reverse",
		"--margin", "11%,6.5%",
		"--highlight-line",
		"--preview", "bat --style=plain --color=always --wrap=never --highlight-line {2} -- {1}",
		"--preview-window", "hidden,border-none,right,50%,+{2}+3/3",
		"--bind", startBind,
		"--bind", changeBind,
		"--bind", toggleBind,
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
		"--cycle",
		"--no-hscroll",
	}

	var fzfEnv []string
	if runtime.GOOS == "windows" {
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "SHELL=") {
				fzfEnv = append(fzfEnv, e)
			}
		}
		fzfEnv = append(fzfEnv, "SHELL=cmd.exe")
		_ = exec.Command("cmd", "/c", "chcp 65001 > nul").Run()
	}

	selected := FzfSelect("", fzfArgs, sketchDir, fzfEnv)

	if selected == "" || strings.TrimSpace(selected) == back {
		return "", "", ""
	}

	parts := strings.SplitN(selected, ":", 4)
	if len(parts) < 3 {
		return "", "", ""
	}
	return filepath.Join(sketchDir, parts[0]), parts[1], parts[2]
}

func SelectByAstGrep(sketchDir string) (string, string, string) {
	back := language.T("selector.back")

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

		// {"evt", "$TARGET.addEventListener($EVENT, $$$)"},
		// {"evt", "requestAnimationFrame($$$)"},
		// {"evt", "setInterval($$$)"},

		// graphics / shader
		{"shd", "createShader($$$)"},
		{"shd", "loadShader($$$)"},
		{"shd", "shader($SHADER)"},

		// {"gfx", "createCanvas($$$)"},
		// {"gfx", "createGraphics($$$)"},
		// {"gfx", "$P.createCanvas($$$)"},
		// {"gfx", "$P.createGraphics($$$)"},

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

	var lines []string
	lines = append(lines, back)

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

	sp := util.NewSpinner("scanning sketches...")
	sp.Start()
	defer sp.Stop()

	for i, p := range patterns {
		sp.Update(fmt.Sprintf("scanning [%s] (%d/%d)...", p.kind, i+1, len(patterns)))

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
			continue
		}

		scanner := bufio.NewScanner(bytes.NewReader(out))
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

			line := fmt.Sprintf("[%s] %-34s :%s:%d", p.kind, display, m.File, m.Range.Start.Line+1)
			lines = append(lines, line)
		}
	}

	sp.Stop()

	input := strings.Join(lines, "\n")

	fzfArgs := []string{
		"--ansi",
		"--style", "minimal",
		"--prompt", "> ",
		"--info", "inline-right",
		"--layout", "reverse",
		"--margin", "11%,6.5%",
		"--highlight-line",
		"--delimiter", ":",
		"--preview", "bat --style=plain --color=always --wrap=never --highlight-line {3} -- {2}",
		"--preview-window", "hidden,border-none,right,50%,+{3}+3/3",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
		"--cycle",
		"--no-hscroll",
	}

	selected := FzfSelect(input, fzfArgs, sketchDir, nil)

	if selected == "" || strings.TrimSpace(selected) == back {
		return "", "", ""
	}

	parts := strings.SplitN(selected, ":", 3)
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
	back := language.T("selector.back")

	var lines []string
	lines = append(lines, back)
	lines = append(lines, language.T("output.record"))
	lines = append(lines, language.T("output.build"))
	lines = append(lines, language.T("output.sheet"))

	buildDir := filepath.Join(cfg.SketchDir, "dist")
	sheetDir := filepath.Join(cfg.SketchDir, "sheet")

	if files, err := os.ReadDir(cfg.OutDir); err == nil {
		for _, f := range files {
			if !f.IsDir() {
				lines = append(lines, "record/"+f.Name())
			}
		}
	}
	if files, err := os.ReadDir(buildDir); err == nil {
		for _, f := range files {
			if !f.IsDir() {
				lines = append(lines, "build/"+f.Name())
			}
		}
	}
	if files, err := os.ReadDir(sheetDir); err == nil {
		for _, f := range files {
			if !f.IsDir() {
				lines = append(lines, "sheet/"+f.Name())
			}
		}
	}

	selected := FzfSelect(strings.Join(lines, "\n"), []string{
		"--multi",
		"--prompt", "> ",
		"--style", "minimal",
		"--layout", "reverse",
		"--margin", "11%,6.5%",
		"--info", "inline-right",
		"--highlight-line",
		"--bind", "J:preview-down,K:preview-up,ctrl-q:abort,ctrl-a:select-all,ctrl-d:deselect-all",
		"--cycle",
		"--no-hscroll",
	}, cfg.SketchDir, nil)

	if selected == "" || selected == back {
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

func ShowSketchList(sketches []string, sketchDir string) {
	var buf strings.Builder
	for _, s := range sketches {
		rel, err := filepath.Rel(sketchDir, s)
		if err != nil {
			rel = s
		}
		buf.WriteString(filepath.ToSlash(rel))
		buf.WriteByte('\n')
	}

	_ = FzfSelect(buf.String(), []string{
		"--prompt", "> ",
		"--layout", "reverse",
		"--style", "minimal",
		"--margin", "1,7",
		"--height", "60%",
		"--border",
		"--border-label", "**sketch**",
		"--border-label-pos", "-3",
		"--no-multi",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", "hidden,border,right,50%",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,enter:abort,esc:abort,ctrl-q:abort",
		"--header", language.T("selector.list.header"),
	}, sketchDir, nil)
}
