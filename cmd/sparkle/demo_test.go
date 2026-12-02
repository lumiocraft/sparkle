package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderDemoWritesFrames(t *testing.T) {
	dir := t.TempDir()
	if err := renderDemo(dir); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.png"))
	if len(files) != 5*demoFrames {
		t.Fatalf("got %d frames", len(files))
	}
	st, _ := os.Stat(files[0])
	if st.Size() == 0 {
		t.Fatal("empty frame")
	}
}
