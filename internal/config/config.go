package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuruyurau/sketch/internal/language"
)

type BrowserConfig struct {
	Path string   `json:"path"`
	Args []string `json:"args"`
}

type ServerConfig struct {
	Port        int           `json:"port"`
	OpenBrowser bool          `json:"openBrowser"`
	Browser     BrowserConfig `json:"browser"`
}

type RecordConfig struct {
	Port         int           `json:"port"`
	FPS          float64       `json:"fps"`
	Total        int           `json:"total"`
	Start        int           `json:"start"`
	CRF          int           `json:"crf"`
	Codec        string        `json:"codec"`
	Preset       string        `json:"preset"`
	CPUUsed      string        `json:"cpuUsed"`
	G            int           `json:"g"`
	PixelDensity float64       `json:"pixelDensity"`
	Timeout      int           `json:"timeout"` // minutes. 0 = no timeout
	MaxFail      int           `json:"maxFail"` // consecutive failures
	Browser      BrowserConfig `json:"browser"`
	Width        int           `json:"width"`
	Height       int           `json:"height"`
}

type Config struct {
	Server             ServerConfig `json:"server"`
	Record             RecordConfig `json:"record"`
	SketchDir          string       `json:"sketchDir"`
	OutDir             string       `json:"outDir"`
	Editor             string       `json:"editor"`
	P5Version          string       `json:"p5Version"`
	P5Source           string       `json:"p5Source"`
	P5LocalPath        string       `json:"p5LocalPath"`
	Lang               string       `json:"lang"`
	FzfSort            string       `json:"fzfSort"`
	FzfPreviewLayout   string       `json:"fzfPreviewLayout"`
	FzfPreviewSizeFile string       `json:"fzfPreviewSizeFile"`
	FzfPreviewSizeText string       `json:"fzfPreviewSizeText"`
	Filer              string       `json:"filer"`
}

func ExpandPath(p string) string {
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			rest := strings.TrimPrefix(p, "~")
			rest = strings.TrimPrefix(rest, "/")
			rest = strings.TrimPrefix(rest, "\\")
			p = filepath.Join(home, rest)
		}
	}
	return os.ExpandEnv(p)
}

func LoadConfig() Config {
	var cfg Config

	// Basic
	cfg.Editor = "nvim"
	cfg.P5Version = "2"
	cfg.P5Source = "auto"

	// Server
	cfg.Server.Port = 5173
	cfg.Server.OpenBrowser = true

	// Record
	cfg.Record.Port = 5174
	cfg.Record.FPS = 60
	cfg.Record.Total = 300
	cfg.Record.Start = 0
	cfg.Record.CRF = 14
	cfg.Record.Codec = "vp9"
	cfg.Record.Preset = "slow"
	cfg.Record.CPUUsed = "1"
	cfg.Record.G = 15
	cfg.Record.PixelDensity = 1.0
	cfg.Record.Timeout = 60
	cfg.Record.MaxFail = 10

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("failed to get home directory")
	}
	configPath := filepath.Join(home, ".config", "sketch", "config.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("config.json not found: %s", PrettyPath(configPath))
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatal(err)
	}
	if cfg.Server.Browser.Args == nil {
		cfg.Server.Browser.Args = []string{}
	}
	if cfg.Record.Browser.Args == nil {
		cfg.Record.Browser.Args = []string{}
	}
	if cfg.Record.MaxFail <= 0 {
		cfg.Record.MaxFail = 10
	}
	if cfg.Editor == "" {
		cfg.Editor = "nvim"
	}
	if cfg.FzfPreviewLayout == "" {
		cfg.FzfPreviewLayout = "hidden"
	}
	if cfg.FzfPreviewSizeFile == "" {
		cfg.FzfPreviewSizeFile = "70%"
	}
	if cfg.FzfPreviewSizeText == "" {
		cfg.FzfPreviewSizeText = "50%"
	}

	cfg.SketchDir = ExpandPath(cfg.SketchDir)
	cfg.OutDir = ExpandPath(cfg.OutDir)
	if cfg.OutDir != "" && !filepath.IsAbs(cfg.OutDir) {
		cfg.OutDir = filepath.Join(cfg.SketchDir, cfg.OutDir)
	}
	if cfg.OutDir == "" {
		cfg.OutDir = filepath.Join(cfg.SketchDir, "record")
	}
	cfg.P5LocalPath = ExpandPath(cfg.P5LocalPath)
	cfg.Server.Browser.Path = ExpandPath(cfg.Server.Browser.Path)
	cfg.Record.Browser.Path = ExpandPath(cfg.Record.Browser.Path)

	language.Set(cfg.Lang)

	return cfg
}

func PrettyPath(p string) string {
	home, _ := os.UserHomeDir()
	if home != "" && strings.HasPrefix(p, home) {
		return "~" + strings.ReplaceAll(p[len(home):], "\\", "/")
	}
	return strings.ReplaceAll(p, "\\", "/")
}

func DisplayPath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(path, home) {
		path = "~" + path[len(home):]
	}
	return filepath.ToSlash(path)
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
