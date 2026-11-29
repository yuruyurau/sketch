package main

import (
	"flag"
	"log"

	"github.com/yuruyurau/sketch/internal/build"
	"github.com/yuruyurau/sketch/internal/config"
	"github.com/yuruyurau/sketch/internal/interactive"
	"github.com/yuruyurau/sketch/internal/server"
)

var (
	serverMode    = flag.Bool("server", false, "run as server")
	noOpenFlag    = flag.Bool("no-open", false, "do not open browser")
	portFlag      = flag.Int("port", 0, "override server port")
	p5VersionFlag = flag.String("p5-version", "", "override p5Version")
	p5SourceFlag  = flag.String("p5-source", "", "override p5Source")
)

func main() {
	log.SetFlags(0)
	flag.Parse()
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

	if *serverMode || flag.NArg() > 0 {
		server.RunServer(cfg, *noOpenFlag)
		return
	}
	interactive.RunInteractive(cfg)
}
