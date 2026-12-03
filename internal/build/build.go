package build

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/language"
)

func RunBuild(cfg config.Config, args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	outdir := fs.String("outdir", "dist", "output directory for build")
	single := fs.Bool("single", false, "output single-file HTML only (index.html)")
	inlineP5 := fs.Bool("inline-p5", false, "inline p5.js into the HTML")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(os.Stderr, language.T("build.usage"))
		os.Exit(1)
	}

	jsPath := remaining[0]
	abs, err := filepath.Abs(jsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := os.Stat(abs); err != nil {
		fmt.Fprintf(os.Stderr, language.T("build.notfound")+"\n", jsPath)
		os.Exit(1)
	}

	isModule := strings.HasSuffix(filepath.Base(abs), ".mod.js")

	if err := os.MkdirAll(*outdir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	bundlePath := filepath.Join(*outdir, "bundle.js")

	if isModule {
		if _, err := exec.LookPath("bun"); err != nil {
			fmt.Fprintln(os.Stderr, language.T("build.bun.notfound"))
			os.Exit(1)
		}

		bunArgs := []string{
			"build",
			"--bundle",
			"--minify",
			"--target=browser",
			"--format=esm",
			abs,
			"--outfile", bundlePath,
		}
		cmd := exec.Command("bun", bunArgs...)
		cmd.Dir = filepath.Dir(abs)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		fmt.Printf(language.T("build.bundling")+"\n", filepath.Base(abs))
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, language.T("build.bun.failed")+"\n", err)
			os.Exit(1)
		}
	} else {
		if err := copyFile(abs, bundlePath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.copied")+"\n", filepath.Base(abs))
	}

	p5Content, p5Src, err := resolveP5ForBuild(cfg, *outdir, *inlineP5)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var html string
	if *single {
		bundleContent, err := os.ReadFile(bundlePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		html = generateHTML(p5Content, p5Src, string(bundleContent), "", isModule, *inlineP5, true)
		if err := os.Remove(bundlePath); err != nil {
			fmt.Printf(language.T("build.warning.remove.bundle")+"\n", err)
		}
		htmlPath := filepath.Join(*outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.single")+"\n", config.DisplayPath(htmlPath))
	} else {
		html = generateHTML(p5Content, p5Src, "", "bundle.js", isModule, *inlineP5, false)
		htmlPath := filepath.Join(*outdir, "index.html")
		if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf(language.T("build.done.dir")+"\n", config.DisplayPath(*outdir))
	}
}

func resolveP5ForBuild(cfg config.Config, outdir string, inline bool) (content, src string, err error) {
	source := strings.ToLower(strings.TrimSpace(cfg.P5Source))
	if source == "" {
		source = "auto"
	}

	cdn := fmt.Sprintf("https://cdn.jsdelivr.net/npm/p5@%s/lib/p5.min.js", cfg.P5Version)

	localPath := config.ExpandPath(cfg.P5LocalPath)
	useLocal := localPath != "" && fileExists(localPath)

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

	fetch := func(pathOrURL string, isURL bool) (string, error) {
		var data []byte
		var fetchErr error
		if isURL {
			resp, fetchErr := http.Get(pathOrURL)
			if fetchErr != nil {
				return "", fetchErr
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return "", fmt.Errorf(language.T("build.bad.status"), resp.Status)
			}
			data, fetchErr = io.ReadAll(resp.Body)
		} else {
			data, fetchErr = os.ReadFile(pathOrURL)
		}
		if fetchErr != nil {
			return "", fetchErr
		}
		s := strings.ReplaceAll(string(data), "</script>", "<\\/script>")
		return s, nil
	}

	switch source {
	case "local":
		if !useLocal {
			return "", "", fmt.Errorf(language.T("build.p5.local.notfound"), cfg.P5LocalPath)
		}
		if inline {
			c, err := fetch(localPath, false)
			return c, "", err
		}
		dst := filepath.Join(outdir, "p5.min.js")
		if err := copyFile(localPath, dst); err != nil {
			return "", "", fmt.Errorf(language.T("build.p5.copy.failed"), err)
		}
		return "", "./p5.min.js", nil

	case "cdn":
		if inline {
			c, err := fetch(cdn, true)
			return c, "", err
		}
		return "", cdn, nil

	case "auto":
		if cdnOK {
			if inline {
				c, err := fetch(cdn, true)
				return c, "", err
			}
			return "", cdn, nil
		}
		if useLocal {
			if inline {
				c, err := fetch(localPath, false)
				return c, "", err
			}
			dst := filepath.Join(outdir, "p5.min.js")
			if err := copyFile(localPath, dst); err != nil {
				return "", "", fmt.Errorf(language.T("build.p5.copy.failed"), err)
			}
			return "", "./p5.min.js", nil
		}
		return "", "", fmt.Errorf("%s", language.T("build.p5.auto.unavailable"))

	default:
		if inline {
			c, err := fetch(cdn, true)
			return c, "", err
		}
		return "", cdn, nil
	}
}

func generateHTML(p5Content, p5Src, sketchContent, sketchSrc string, isModule, inlineP5, single bool) string {
	var p5Tag string
	if inlineP5 && p5Content != "" {
		p5Tag = fmt.Sprintf("<script>%s</script>", p5Content)
	} else if p5Src != "" {
		p5Tag = fmt.Sprintf(`<script src="%s"></script>`, p5Src)
	}

	var sketchTag string
	if single {
		tag := `<script>%s</script>`
		if isModule {
			tag = `<script type="module">%s</script>`
		}
		escaped := strings.ReplaceAll(sketchContent, "</script>", "<\\/script>")
		sketchTag = fmt.Sprintf(tag, escaped)
	} else {
		tag := `<script src="./%s"></script>`
		if isModule {
			tag = `<script type="module" src="./%s"></script>`
		}
		sketchTag = fmt.Sprintf(tag, sketchSrc)
	}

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
body, main {
  display: flex;
  justify-content: center;
  align-items: center;
  width: 100%%;
  height: 100%%;
}
canvas {
  display: block;
  width: 100%% !important;
  height: 100%% !important;
  max-width: calc(100%% - 40px) !important;
  max-height: calc(100%% - 40px) !important;
  object-fit: contain;
}
</style>
%s
%s
</head>
<body>
</body>
</html>`, p5Tag, sketchTag)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
