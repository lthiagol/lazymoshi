package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// version is set at link time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	bin := flag.String("bin", "moshi-hook", "path to the moshi-hook binary")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("lazymoshi %s\n", version)
		return
	}

	p := tea.NewProgram(gui.New(moshi.NewClient(*bin)))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
