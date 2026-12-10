package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"occonfig/internal/opencode"
)

func main() {
	configPath := flag.String("config", opencode.DefaultPath(), T("opencode 配置文件路径", "opencode config file path"))
	skillsDir := flag.String("skills-dir", opencode.DefaultSkillsDir(), T("全局技能目录", "global skills directory"))
	flag.Parse()

	cfg, err := opencode.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, T("读取配置失败: %v\n", "failed to load config: %v\n"), err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(cfg, *skillsDir), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "failed to run: %v\n"), err)
		os.Exit(1)
	}
}
