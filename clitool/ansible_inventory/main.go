package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"ansiman/internal/inventory"
)

func main() {
	path := flag.String("file", inventory.DefaultPath(), T("清单文件路径", "inventory file path"))
	flag.Parse()

	inv, err := inventory.Load(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, T("读取清单失败: %v\n", "failed to load inventory: %v\n"), err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(*path, inv), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "failed to run: %v\n"), err)
		os.Exit(1)
	}
}
