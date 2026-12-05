package main

import (
	"os"

	"sort-cli/internal/gui"
)

const studioVersion = "1.2.0"

func main() {
	initial := ""
	if len(os.Args) > 1 {
		initial = os.Args[1]
	}
	_ = gui.Launch(gui.Options{
		InitialDir:  initial,
		Version:     studioVersion,
		OpenBrowser: true,
	}, os.Stdout)
}
