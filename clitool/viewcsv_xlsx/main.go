package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"viewcsv_xlsx/internal/tableview"
)

func main() {
	delimiter := flag.String("d", ",", T("分隔符（仅 CSV）", "delimiter (CSV only)"))
	noHeader := flag.Bool("no-header", false, T("第一行当数据，不当表头", "treat first row as data, not header"))
	sheet := flag.String("sheet", "", T("工作表名称或从 1 开始的序号（仅 XLSX，默认全部）", "sheet name or 1-based index (XLSX only, default all)"))
	tui := flag.Bool("tui", false, T("单文件也进入全屏交互模式（支持搜索）", "open fullscreen TUI even for a single file (with search)"))
	flag.Parse()

	patterns := flag.Args()
	if len(patterns) == 0 {
		fmt.Fprintln(os.Stderr, "usage: viewcsv_xlsx file.csv|file.xlsx [file ...] [-d delimiter] [--no-header] [--sheet name] [--tui]")
		fmt.Fprintln(os.Stderr, "       viewcsv_xlsx *.xlsx")
		os.Exit(1)
	}

	paths, err := tableview.Expand(patterns)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	files := make([]*tableview.File, 0, len(paths))
	for _, path := range paths {
		f, err := tableview.Load(path, *delimiter, *sheet)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", path+":", err)
			os.Exit(1)
		}
		files = append(files, f)
	}

	if !term.IsTerminal(int(os.Stdout.Fd())) || (len(files) < 2 && !*tui) {
		printFiles(files, *noHeader)
		return
	}

	p := tea.NewProgram(newModel(files, *noHeader), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, T("运行失败:", "run failed:"), err)
		os.Exit(1)
	}
}
