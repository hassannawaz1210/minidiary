package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hassan/mini-diary-tui/internal/ui"
)

func main() {
	filePath := flag.String("file", "", "path to diary file (default: ~/.config/Mini Diary/mini-diary.txt)")
	flag.Parse()

	path := *filePath
	if path == "" {
		var err error
		path, err = ui.DefaultFilePath()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}

	p := tea.NewProgram(
		ui.NewModel(path),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
