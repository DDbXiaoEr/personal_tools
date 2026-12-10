package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"shellrc-manage/internal/shellrc"
)

func main() {
	dir := flag.String("dir", shellrc.DefaultDir(), T("配置目录（默认 $HOME）", "config dir (default $HOME)"))
	shell := flag.String("shell", shellrc.DetectShell(), T("shell 名称：zsh 或 bash", "shell name: zsh or bash"))
	flag.Parse()

	store, err := shellrc.Load(*dir, *shell)
	if err != nil {
		fmt.Fprintf(os.Stderr, T("读取配置失败: %v\n", "failed to load config: %v\n"), err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(*dir, store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "failed to run: %v\n"), err)
		os.Exit(1)
	}
}
