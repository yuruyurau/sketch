package build

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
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

	if err := os.MkdirAll(*outdir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	switch {
	case strings.HasSuffix(strings.ToLower(abs), ".frag"):
		buildShader(cfg, abs, *outdir, *inlineP5)
	case strings.HasSuffix(strings.ToLower(abs), ".vert"):
		buildPoint(cfg, abs, *outdir, *inlineP5)
	default:
		buildSketch(cfg, abs, *outdir, *single, *inlineP5)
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

func makeP5Tag(content, src string, inline bool) string {
	if inline && content != "" {
		return fmt.Sprintf("<script>%s</script>", content)
	}
	if src != "" {
		return fmt.Sprintf(`<script src="%s"></script>`, src)
	}
	return ""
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
