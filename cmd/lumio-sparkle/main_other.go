//go:build !windows

package main

import (
	"errors"
	"fmt"
)

// runOverlay: the desktop overlay is Windows only for now.
func runOverlay(cfg config) error {
	fmt.Println("Lumio Sparkle's desktop overlay runs on Windows 10 and 11.")
	fmt.Println("On this system you can still try: lumio-sparkle --render-demo ./demo")
	return errors.New("overlay not supported on this operating system")
}

func runSelfTest(cfg config) error { return errors.New("--selftest needs Windows") }
