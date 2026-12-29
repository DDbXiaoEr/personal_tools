package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"hosts-manage/internal/hosts"
)

func main() {
	configPath := flag.String("config", hosts.DefaultConfigPath(), T("分组配置文件路径", "group config file path"))
	hostsPath := flag.String("hosts", hosts.DefaultHostsPath(), T("系统 hosts 文件路径", "system hosts file path"))
	flag.Parse()

	store, err := hosts.Load(*configPath, *hostsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, T("读取配置失败: %v\n", "failed to load config: %v\n"), err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "failed to run: %v\n"), err)
		os.Exit(1)
	}
}
