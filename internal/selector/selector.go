package selector

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/language"
)

func Prompt(msg string) string {
	fmt.Print(msg)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func FzfSelect(input string, extraArgs []string, dir string) string {
	args := append(extraArgs,
		"--expect", "ctrl-q",
		"--bind", "ctrl-q:accept",
	)

	cmd := exec.Command("fzf", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdin = strings.NewReader(input)
	cmd.Stderr = os.Stderr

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
		"--margin", "4,7",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", "hidden,border,right,60%",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
		"--cycle",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir)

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
		"--margin", "4,7",
		"--preview", "bat --style=plain --color=always --wrap=never {}",
		"--preview-window", "hidden,border,right,60%",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,ctrl-a:select-all,ctrl-d:deselect-all",
		"--cycle",
		"--prompt", "> ",
	}
	if fzfSort != "" {
		fzfArgs = append(fzfArgs, "--no-sort", "--tiebreak", "index")
	}

	selected := FzfSelect(input, fzfArgs, sketchDir)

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

func SelectByContent(sketchDir string, exact bool) (string, string) {
	args := []string{
		"--line-number",
		"--no-heading",
		"--color=never",
		"--smart-case",
		"--hidden",
		"--follow",
		"--no-require-git",
		"--glob", "!.git/**",
		"--glob", "!.ignore",
		"--glob", "!**/.ignore",
		"", // 全行を出す
		".",
	}

	rg := exec.Command("rg", args...)
	rg.Dir = sketchDir
	out, err := rg.Output()
	if err != nil {
		return "", ""
	}

	fzfArgs := []string{
		"--delimiter", ":",
		"--nth", "3..",
		"--style", "minimal",
		"--layout", "reverse",
		"--margin", "4,7",
		"--preview", "bat --style=plain --color=always --wrap=never --highlight-line {2} {1}",
		"--preview-window", "hidden,border,right,60%,+{2}+3/3",
		"--bind", "ctrl-t:toggle-preview,J:preview-down,K:preview-up,ctrl-q:abort,tab:accept",
		"--cycle",
		"--no-hscroll",
	}

	if exact {
		fzfArgs = append(fzfArgs, "--exact")
	}

	input := language.T("selector.back") + "\n" + string(out)
	selected := FzfSelect(input, fzfArgs, sketchDir)

	if selected == "" || strings.TrimSpace(selected) == language.T("selector.back") {
		return "", ""
	}

	parts := strings.SplitN(selected, ":", 3)
	if len(parts) < 2 {
		return "", ""
	}
	return filepath.Join(sketchDir, parts[0]), parts[1]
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
		"--bind", "enter:abort,esc:abort",
		"--header", language.T("selector.list.header"),
	}, sketchDir)
}
