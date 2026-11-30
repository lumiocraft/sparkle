// Lumio Sparkle: a tiny, cute mouse trail for your desktop.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/botyoiu852/lumio-sparkle/engine"
)

// version is set at build time with -ldflags "-X main.version=1.0.0".
var version = "1.0.0"

func main() {
	var (
		themeName  = flag.String("theme", "", "start with this theme: "+themeList())
		listThemes = flag.Bool("list-themes", false, "print the theme names and exit")
		showVer    = flag.Bool("version", false, "print the version and exit")
		selfTest   = flag.Bool("selftest", false, "run a quick built in check of the overlay (Windows) and exit")
		demoDir    = flag.String("render-demo", "", "write demo PNG frames of every theme to this folder and exit (works on any OS)")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Lumio Sparkle %s\n\nUsage: lumio-sparkle [options]\n\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()

	switch {
	case *showVer:
		fmt.Println("Lumio Sparkle", version)
		return
	case *listThemes:
		fmt.Println(themeList())
		return
	case *selfTest:
		if err := runSelfTest(defaultConfig()); err != nil {
			fmt.Fprintln(os.Stderr, "FAIL:", err)
			os.Exit(1)
		}
		return
	case *demoDir != "":
		if err := renderDemo(*demoDir); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	cfg := loadConfig()
	if *themeName != "" {
		t, ok := engine.ParseTheme(*themeName)
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown theme %q, pick one of: %s\n", *themeName, themeList())
			os.Exit(2)
		}
		cfg.Theme = t.String()
	}
	if err := runOverlay(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func themeList() string {
	var names []string
	for _, t := range engine.Themes() {
		names = append(names, strings.ToLower(t.String()))
	}
	return strings.Join(names, ", ")
}
