package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/yuruyurau/sketch/internal/build"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/interactive"
	"github.com/yuruyurau/sketch/internal/server"
)

var version = "dev"

var (
	serverMode    = flag.Bool("server", false, "run as server")
	noOpenFlag    = flag.Bool("no-open", false, "do not open browser")
	portFlag      = flag.Int("port", 0, "override server port")
	p5VersionFlag = flag.String("p5-version", "", "override p5Version")
	p5SourceFlag  = flag.String("p5-source", "", "override p5Source")

	versionFlag bool
	watchFlag   bool
	statusFlag  bool
	quitFlag    bool
)

func init() {
	flag.BoolVar(&versionFlag, "version", false, "print version and exit")
	flag.BoolVar(&versionFlag, "v", false, "alias for --version")
	flag.BoolVar(&versionFlag, "V", false, "alias for --version")

	flag.BoolVar(&watchFlag, "watch", false, "start or switch server in background")
	flag.BoolVar(&watchFlag, "w", false, "alias for --watch")

	flag.BoolVar(&statusFlag, "status", false, "show server status and current file")
	flag.BoolVar(&statusFlag, "s", false, "alias for --status")

	flag.BoolVar(&quitFlag, "quit", false, "stop the running server")
	flag.BoolVar(&quitFlag, "q", false, "alias for --quit")
}

func main() {
	log.SetFlags(0)
	flag.Parse()

	if versionFlag {
		fmt.Println(version)
		os.Exit(0)
	}

	cfg := config.LoadConfig()
	if *portFlag > 0 {
		cfg.Server.Port = *portFlag
	}
	if *p5VersionFlag != "" {
		cfg.P5Version = *p5VersionFlag
	}
	if *p5SourceFlag != "" {
		cfg.P5Source = *p5SourceFlag
	}

	if flag.NArg() > 0 && flag.Arg(0) == "build" {
		build.RunBuild(cfg, flag.Args()[1:])
		return
	}

	if quitFlag {
		server.RunQuit(cfg)
		return
	}
	if statusFlag {
		server.RunStatus(cfg)
		return
	}
	if watchFlag {
		server.RunView(cfg, flag.Args(), *noOpenFlag)
		return
	}

	if *serverMode || flag.NArg() > 0 {
		server.RunServer(cfg, *noOpenFlag)
		return
	}
	interactive.RunInteractive(cfg)
}
