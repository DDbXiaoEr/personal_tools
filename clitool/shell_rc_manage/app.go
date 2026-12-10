package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"shellrc-manage/internal/shellrc"
)

type uiMode int

const (
	modeList uiMode = iota
	modeForm
	modeConfirm
)

type pendingKind int

const (
	pendingNone pendingKind = iota
	pendingDelete
	pendingQuit
	pendingSwitchShell
)

type listRow struct {
	header bool
	cat    string
	index  int
}

type model struct {
	dir   string
	store *shellrc.Store

	tab    shellrc.Kind
	mode   uiMode
	cursor int

	dirty map[shellrc.Kind]bool

	form    form
	editIdx int

	pending      pendingKind
	pendingShell string

	status   string
	isErr    bool
	showHelp bool

	width  int
	height int
}

func newModel(dir string, store *shellrc.Store) model {
	return model{
		dir:     dir,
		store:   store,
		tab:     shellrc.KindAlias,
		dirty:   map[shellrc.Kind]bool{},
		width:   100,
		height:  30,
		editIdx: -1,
	}
}

func (m *model) setOK(msg string)  { m.status, m.isErr = msg, false }
func (m *model) setErr(msg string) { m.status, m.isErr = msg, true }

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m *model) file() *shellrc.File {
	return m.store.File(m.tab)
}

func (m *model) items() []*shellrc.Item {
	return m.file().Items
}

func (m *model) rows() []listRow {
	items := m.items()
	var out []listRow
	for _, cat := range shellrc.CategoryOrder(items) {
		out = append(out, listRow{header: true, cat: cat, index: -1})
		for i, it := range items {
			if it.Cat() == cat {
				out = append(out, listRow{cat: cat, index: i})
			}
		}
	}
	return out
}

func (m *model) currentItem() *shellrc.Item {
	items := m.items()
	if m.cursor < 0 || m.cursor >= len(items) {
		return nil
	}
	return items[m.cursor]
}

func (m *model) anyDirty() bool {
	for _, k := range shellrc.AllKinds() {
		if m.dirty[k] {
			return true
		}
	}
	return false
}

func (m *model) clampCursor() {
	n := len(m.items())
	if n == 0 {
		m.cursor = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m *model) moveCursor(delta int) {
	n := len(m.items())
	if n == 0 {
		m.cursor = 0
		return
	}
	m.cursor += delta
	m.clampCursor()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		switch m.mode {
		case modeForm:
			return m.updateForm(msg)
		case modeConfirm:
			return m.updateConfirm(msg)
		default:
			return m.updateList(msg)
		}
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		if m.anyDirty() {
			m.pending = pendingQuit
			m.mode = modeConfirm
			return m, nil
		}
		return m, tea.Quit
	case "1":
		m.tab = shellrc.KindAlias
		m.clampCursor()
	case "2":
		m.tab = shellrc.KindEnv
		m.clampCursor()
	case "3":
		m.tab = shellrc.KindFunctions
		m.clampCursor()
	case "tab":
		if m.cycleEnv(1) {
			return m, nil
		}
		m.nextTab()
	case "shift+tab":
		if m.cycleEnv(-1) {
			return m, nil
		}
		m.prevTab()
	case " ":
		if m.cycleEnv(1) {
			return m, nil
		}
	case "?":
		m.showHelp = !m.showHelp
	case "o":
		m.startSwitchShell()
	case "r":
		m.reload()
	case "s":
		m.save()
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		if n := len(m.items()); n > 0 {
			m.cursor = n - 1
		}
	case "a":
		m.startAdd()
		return m, textinput.Blink
	case "enter", "e":
		m.startEdit()
		return m, textinput.Blink
	case "d", "delete", "backspace":
		if m.currentItem() != nil {
			m.pending = pendingDelete
			m.mode = modeConfirm
		}
	}
	return m, nil
}

func (m *model) cycleEnv(delta int) bool {
	if m.tab != shellrc.KindEnv {
		return false
	}
	it := m.currentItem()
	if it == nil || !it.Cycle(delta) {
		return false
	}
	m.dirty[m.tab] = true
	cur, total := it.ValueIndex()
	m.setOK(fmt.Sprintf(T("%s → %s  (%d/%d)，按 s 保存", "%s → %s  (%d/%d), press 's' to save"), it.Name, it.Value, cur, total))
	return true
}

func (m *model) nextTab() {
	switch m.tab {
	case shellrc.KindAlias:
		m.tab = shellrc.KindEnv
	case shellrc.KindEnv:
		m.tab = shellrc.KindFunctions
	default:
		m.tab = shellrc.KindAlias
	}
	m.clampCursor()
}

func (m *model) prevTab() {
	switch m.tab {
	case shellrc.KindAlias:
		m.tab = shellrc.KindFunctions
	case shellrc.KindEnv:
		m.tab = shellrc.KindAlias
	default:
		m.tab = shellrc.KindEnv
	}
	m.clampCursor()
}

func (m *model) startSwitchShell() {
	next := "bash"
	if m.store.Shell == "bash" {
		next = "zsh"
	}
	if m.anyDirty() {
		m.pending = pendingSwitchShell
		m.pendingShell = next
		m.mode = modeConfirm
		return
	}
	m.switchShell(next)
}

func (m *model) switchShell(shell string) {
	store, err := shellrc.Load(m.dir, shell)
	if err != nil {
		m.setErr(T("切换失败: ", "switch failed: ") + err.Error())
		return
	}
	m.store = store
	m.dirty = map[shellrc.Kind]bool{}
	m.cursor = 0
	m.setOK(T("已切换到 ", "switched to ") + store.Shell)
}

func (m *model) reload() {
	store, err := shellrc.Load(m.dir, m.store.Shell)
	if err != nil {
		m.setErr(T("重载失败: ", "reload failed: ") + err.Error())
		return
	}
	m.store = store
	m.dirty = map[shellrc.Kind]bool{}
	m.clampCursor()
	m.setOK(T("已从文件重载", "Reloaded from file"))
}

func (m *model) save() {
	f := m.file()
	if err := f.Save(); err != nil {
		m.setErr(T("保存失败: ", "save failed: ") + err.Error())
		return
	}
	m.dirty[m.tab] = false
	m.setOK(T("已保存到 ", "Saved to ") + f.Path)
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "y" || msg.String() == "Y" {
		switch m.pending {
		case pendingDelete:
			m.deleteCurrent()
		case pendingQuit:
			return m, tea.Quit
		case pendingSwitchShell:
			m.switchShell(m.pendingShell)
		}
	}
	m.pending = pendingNone
	m.pendingShell = ""
	m.mode = modeList
	return m, nil
}

func (m *model) deleteCurrent() {
	items := m.items()
	if m.cursor < 0 || m.cursor >= len(items) {
		return
	}
	name := items[m.cursor].DisplayName()
	m.file().Items = append(items[:m.cursor], items[m.cursor+1:]...)
	m.dirty[m.tab] = true
	m.clampCursor()
	m.setOK(T("已删除 ", "Deleted ") + name + T("，按 s 保存", ", press 's' to save"))
}

func (m *model) startAdd() {
	m.editIdx = -1
	m.buildForm(nil)
	m.mode = modeForm
	m.status = ""
}

func (m *model) startEdit() {
	it := m.currentItem()
	if it == nil {
		return
	}
	m.editIdx = m.cursor
	m.buildForm(it)
	m.mode = modeForm
	m.status = ""
}

func (m *model) buildForm(it *shellrc.Item) {
	cat := ""
	if it != nil {
		cat = it.Category
		if cat == shellrc.Uncategorized {
			cat = ""
		}
	} else if cur := m.currentItem(); cur != nil && cur.Cat() != shellrc.Uncategorized {
		cat = cur.Cat()
	}

	f := form{}
	switch m.tab {
	case shellrc.KindAlias:
		title := T("新增别名", "Add alias")
		if it != nil {
			title = T("编辑别名: ", "Edit alias: ") + it.Name
		}
		name := newText(T("名称", "Name"), "ll")
		cmd := newText(T("命令", "Command"), "ls -la")
		category := newText(T("分类", "Category"), T("文件与目录", "Files & dirs"))
		if it != nil {
			name.setText(it.Name)
			cmd.setText(it.Value)
			category.setText(cat)
		} else {
			category.setText(cat)
		}
		f.title = title
		f.add(category, name, cmd)
	case shellrc.KindEnv:
		title := T("新增环境变量", "Add env var")
		if it != nil {
			if it.Style == shellrc.StylePath {
				title = T("编辑 PATH: ", "Edit PATH: ") + it.Value
			} else {
				title = T("编辑环境变量: ", "Edit env var: ") + it.DisplayName()
			}
		}
		styleIdx := 0
		if it != nil {
			switch it.Style {
			case shellrc.StyleAssign:
				styleIdx = 1
			case shellrc.StyleSnippet:
				styleIdx = 2
			case shellrc.StylePath:
				styleIdx = 3
			}
		}
		category := newText(T("分类", "Category"), "Go")
		style := newChoice(T("类型", "Type"), []string{"export", "assign", "snippet", "path"}, styleIdx)
		name := newText(T("名称", "Name"), "GOPATH")
		value := newText(T("值", "Value"), "$HOME/bin:$PATH")
		body := newArea(T("内容", "Content"), "[ -s \"$NVM_DIR/nvm.sh\" ] && . \"$NVM_DIR/nvm.sh\"", 8)
		alts := newArea(T("备选值", "Alternates"), T("每行一个，例如：\nhttp://127.0.0.1:7890\nsocks5://127.0.0.1:1080", "one per line, e.g.:\nhttp://127.0.0.1:7890\nsocks5://127.0.0.1:1080"), 5)
		if it != nil {
			category.setText(cat)
			name.setText(it.Name)
			if it.Style == shellrc.StyleSnippet {
				body.setArea(it.Value)
			} else {
				value.setText(it.Value)
				if others := shellrc.NormalizeAlts(it.Value, it.Alts); len(others) > 0 {
					alts.setArea(strings.Join(others, "\n"))
				}
			}
		} else {
			category.setText(cat)
		}
		applyEnvVisibility := func(frm *form) {
			styleName := frm.fields[1].choiceValue()
			snippet := styleName == "snippet"
			path := styleName == "path"
			frm.fields[2].hidden = path
			frm.fields[3].hidden = snippet
			frm.fields[4].hidden = !snippet
			frm.fields[5].hidden = snippet || path
			switch {
			case snippet:
				frm.fields[2].label = T("标签", "Tag")
				frm.fields[2].input.Placeholder = "nvm"
			case path:
				frm.fields[3].label = T("路径", "Path")
				frm.fields[3].input.Placeholder = "$HOME/go/bin"
			default:
				frm.fields[2].label = T("名称", "Name")
				frm.fields[2].input.Placeholder = "GOPATH"
				frm.fields[3].label = T("值", "Value")
				frm.fields[3].input.Placeholder = "$HOME/bin:$PATH"
			}
		}
		style.onChoice = applyEnvVisibility
		f.title = title
		f.add(category, style, name, value, body, alts)
		applyEnvVisibility(&f)
	case shellrc.KindFunctions:
		title := T("新增函数", "Add function")
		if it != nil {
			title = T("编辑函数: ", "Edit function: ") + it.Name
		}
		category := newText(T("分类", "Category"), T("工具", "Tools"))
		name := newText(T("名称", "Name"), "ip")
		body := newArea(T("函数体", "Body"), "echo hi", 10)
		if it != nil {
			category.setText(cat)
			name.setText(it.Name)
			body.setArea(it.Value)
		} else {
			category.setText(cat)
		}
		f.title = title
		f.add(category, name, body)
	}
	f.focusFirst()
	m.form = f
}

func (m model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		return m, nil
	case "tab":
		m.form.next()
		return m, nil
	case "shift+tab":
		m.form.prev()
		return m, nil
	case "up":
		if m.form.moveUp() {
			return m, nil
		}
	case "down":
		if m.form.moveDown() {
			return m, nil
		}
	case "ctrl+s":
		if err := m.submitForm(); err != nil {
			m.setErr(err.Error())
			return m, nil
		}
		m.mode = modeList
		m.setOK(T("已更新，按 s 保存到文件", "Updated, press 's' to save to file"))
		return m, nil
	}
	return m, m.form.updateFocused(msg)
}

func (m *model) submitForm() error {
	it, err := m.itemFromForm()
	if err != nil {
		return err
	}
	f := m.file()
	if m.editIdx >= 0 && m.editIdx < len(f.Items) {
		f.Items[m.editIdx] = it
		m.cursor = m.editIdx
	} else {
		f.Items = append(f.Items, it)
		m.cursor = len(f.Items) - 1
	}
	if m.tab == shellrc.KindEnv {
		f.Items = shellrc.ConvertPATHItems(f.Items)
		m.clampCursor()
	}
	m.dirty[m.tab] = true
	return nil
}

func (m *model) itemFromForm() (*shellrc.Item, error) {
	switch m.tab {
	case shellrc.KindAlias:
		name := m.form.fields[1].text()
		if name == "" {
			return nil, fmt.Errorf("%s", T("名称不能为空", "name is required"))
		}
		cmd := m.form.fields[2].text()
		if cmd == "" {
			return nil, fmt.Errorf("%s", T("命令不能为空", "command is required"))
		}
		return &shellrc.Item{
			Category: m.form.fields[0].text(),
			Name:     name,
			Value:    cmd,
			Style:    shellrc.StyleAlias,
			Quote:    shellrc.QuoteSingle,
		}, nil
	case shellrc.KindEnv:
		styleName := m.form.fields[1].choiceValue()
		cat := m.form.fields[0].text()
		switch styleName {
		case "snippet":
			body := m.form.fields[4].areaText()
			if strings.TrimSpace(body) == "" {
				return nil, fmt.Errorf("%s", T("snippet 内容不能为空", "snippet content is required"))
			}
			return &shellrc.Item{
				Category: cat,
				Name:     m.form.fields[2].text(),
				Value:    body,
				Style:    shellrc.StyleSnippet,
			}, nil
		case "path":
			return pathItemFromValue(cat, m.form.fields[3].input.Value())
		case "assign":
			name := m.form.fields[2].text()
			if name == "" {
				return nil, fmt.Errorf("%s", T("名称不能为空", "name is required"))
			}
			val := m.form.fields[3].input.Value()
			if name == shellrc.PathVarName {
				return pathItemFromValue(cat, val)
			}
			return &shellrc.Item{
				Category: cat,
				Name:     name,
				Value:    val,
				Alts:     shellrc.NormalizeAlts("", append([]string{val}, shellrc.ParseAltLines(m.form.fields[5].areaText())...)),
				Style:    shellrc.StyleAssign,
				Quote:    inferQuote(val),
			}, nil
		default:
			name := m.form.fields[2].text()
			if name == "" {
				return nil, fmt.Errorf("%s", T("名称不能为空", "name is required"))
			}
			val := m.form.fields[3].input.Value()
			if name == shellrc.PathVarName {
				return pathItemFromValue(cat, val)
			}
			return &shellrc.Item{
				Category: cat,
				Name:     name,
				Value:    val,
				Alts:     shellrc.NormalizeAlts("", append([]string{val}, shellrc.ParseAltLines(m.form.fields[5].areaText())...)),
				Style:    shellrc.StyleExport,
				Quote:    inferQuote(val),
			}, nil
		}
	default:
		name := m.form.fields[1].text()
		if name == "" {
			return nil, fmt.Errorf("%s", T("名称不能为空", "name is required"))
		}
		body := m.form.fields[2].areaText()
		return &shellrc.Item{
			Category: m.form.fields[0].text(),
			Name:     name,
			Value:    body,
			Style:    shellrc.StyleFunction,
		}, nil
	}
}

func pathItemFromValue(cat, val string) (*shellrc.Item, error) {
	parts := shellrc.SplitPATH(val)
	if len(parts) == 0 {
		return nil, fmt.Errorf("%s", T("路径不能为空", "path is required"))
	}
	return &shellrc.Item{
		Category: cat,
		Name:     shellrc.PathVarName,
		Value:    strings.Join(parts, ":"),
		Style:    shellrc.StylePath,
	}, nil
}

func inferQuote(v string) shellrc.Quote {
	if strings.ContainsAny(v, "$`") {
		return shellrc.QuoteDouble
	}
	return shellrc.QuoteSingle
}

func (m model) View() string {
	switch m.mode {
	case modeForm:
		out := boxStyle.Render(m.form.View())
		if m.status != "" {
			if m.isErr {
				out += "\n" + errStyle.Render(m.status)
			} else {
				out += "\n" + okStyle.Render(m.status)
			}
		}
		return out
	case modeConfirm:
		return m.listView() + "\n\n" + errStyle.Render(m.confirmText()+" (y/n)")
	default:
		return m.listView()
	}
}

func (m model) confirmText() string {
	switch m.pending {
	case pendingDelete:
		if it := m.currentItem(); it != nil {
			return fmt.Sprintf(T("确定删除 %q ?", `Delete %q?`), it.DisplayName())
		}
		return T("确定删除该项 ?", "Delete this item?")
	case pendingQuit:
		return T("有未保存的修改，确定退出 ?", "Unsaved changes, quit anyway?")
	case pendingSwitchShell:
		return fmt.Sprintf(T("有未保存的修改，确定切换到 %s ?", "Unsaved changes, switch to %s anyway?"), m.pendingShell)
	}
	return T("确定 ?", "Confirm?")
}

func (m model) listView() string {
	var b strings.Builder
	b.WriteString(m.headerView())
	b.WriteString("\n\n")
	b.WriteString(m.bodyView())
	b.WriteString("\n")
	if m.status != "" {
		if m.isErr {
			b.WriteString(errStyle.Render(m.status))
		} else {
			b.WriteString(okStyle.Render(m.status))
		}
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(m.helpLine()))
	if m.showHelp {
		b.WriteString("\n\n")
		b.WriteString(m.helpView())
	}
	return b.String()
}

func (m model) headerView() string {
	var parts []string
	for _, k := range shellrc.AllKinds() {
		label := k.TabLabel()
		if m.dirty[k] {
			label += "*"
		}
		if k == m.tab {
			parts = append(parts, activeTabStyle.Render(label))
		} else {
			parts = append(parts, inactiveTabStyle.Render(label))
		}
	}
	path := m.file().Path
	mark := ""
	if m.dirty[m.tab] {
		mark = " *"
	}
	return titleStyle.Render("shellman  "+m.store.Shell) + "  " + strings.Join(parts, "") + dimStyle.Render("  "+path+mark)
}

func catDisplay(cat string) string {
	if cat == shellrc.Uncategorized {
		return T("未分类", "Uncategorized")
	}
	return cat
}

func (m model) bodyView() string {
	rows := m.rows()
	if len(rows) == 0 {
		return dimStyle.Render(T("暂无条目，按 'a' 新增。", "No entries yet, press 'a' to add.")) + "\n"
	}
	visible := m.listRows()
	start, end := windowRows(rows, m.cursor, visible)
	nameWidth := nameColWidth(m.items(), m.width)
	var b strings.Builder
	for i := start; i < end; i++ {
		row := rows[i]
		if row.header {
			b.WriteString(catStyle.Render("── " + catDisplay(row.cat) + " ──"))
			b.WriteString("\n")
			continue
		}
		it := m.items()[row.index]
		name := padName(it.DisplayName(), nameWidth)
		preview := it.Preview()
		tag := styleTag(it)
		plain := fmt.Sprintf("%s  %s%s", name, preview, tag)
		if row.index == m.cursor {
			b.WriteString(selectedStyle.Render("› " + plain))
		} else {
			b.WriteString("  " + name + "  " + dimStyle.Render(preview) + tag)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func styleTag(it *shellrc.Item) string {
	var parts []string
	if it.CanCycle() {
		cur, total := it.ValueIndex()
		parts = append(parts, fmt.Sprintf("%d/%d", cur, total))
	}
	switch it.Style {
	case shellrc.StyleAssign:
		parts = append(parts, "assign")
	case shellrc.StyleSnippet:
		parts = append(parts, "snippet")
	case shellrc.StylePath:
		parts = append(parts, "path")
	}
	if len(parts) == 0 {
		return ""
	}
	return dimStyle.Render("  " + strings.Join(parts, " "))
}

func (m model) listRows() int {
	rows := m.height - 8
	if m.showHelp {
		rows -= 8
	}
	if rows < 3 {
		rows = 3
	}
	return rows
}

func (m model) helpLine() string {
	if m.tab == shellrc.KindEnv {
		return T("1/2/3 切换 · tab/空格 切值 · a 新增 · enter/e 编辑 · d 删除 · s 保存 · r 重载 · o 切换 shell · ? 帮助 · q 退出",
			"1/2/3 switch · tab/space cycle value · a add · enter/e edit · d delete · s save · r reload · o switch shell · ? help · q quit")
	}
	return T("1/2/3 切换 · a 新增 · enter/e 编辑 · d 删除 · s 保存 · r 重载 · o 切换 shell · ? 帮助 · q 退出",
		"1/2/3 switch · a add · enter/e edit · d delete · s save · r reload · o switch shell · ? help · q quit")
}

func (m model) helpView() string {
	return dimStyle.Render(T(
		"提示：\n"+
			"  · 文件：~/.{zsh,bash}_{alias,env,functions}，按分类注释分组写出。\n"+
			"  · 修改先留在内存，按 s 只写回当前标签对应文件，并生成 .bak。\n"+
			"  · Env 类型：export / assign / snippet / path（按分类追加到 PATH）。\n"+
			"  · PATH 按分类写成 # path:，保存时在文件末尾统一 export PATH=\"...:$PATH\"。\n"+
			"  · export/assign 可写多个备选值，列表中 tab / shift+tab / 空格循环切换。\n"+
			"  · 无备选值时 tab 仍切换标签页。备选值以 # alt: 写在变量下一行。\n"+
			"  · 函数体和 snippet 在表单 textarea 中编辑，ctrl+s 应用。\n"+
			"  · 本工具不修改 ~/.zshrc / ~/.bashrc，请自行 source 这些文件。",
		"Tips:\n"+
			"  · Files: ~/.{zsh,bash}_{alias,env,functions}, grouped by category comments.\n"+
			"  · Edits stay in memory; 's' writes only the current tab's file and creates a .bak.\n"+
			"  · Env styles: export / assign / snippet / path (appends per category to PATH).\n"+
			"  · PATH is written per category as # path:; on save one export PATH=\"...:$PATH\" is added at the end.\n"+
			"  · export/assign can hold multiple values; tab / shift+tab / space cycles them in the list.\n"+
			"  · With no alternatives tab still switches tabs. Alternatives go on the next line as # alt:.\n"+
			"  · Function bodies and snippets are edited in the form textarea, ctrl+s to apply.\n"+
			"  · This tool never edits ~/.zshrc / ~/.bashrc; source them yourself."))
}

func windowRows(rows []listRow, cursor, visible int) (int, int) {
	focus := 0
	for i, r := range rows {
		if !r.header && r.index == cursor {
			focus = i
			break
		}
	}
	if visible >= len(rows) {
		return 0, len(rows)
	}
	start := focus - visible/3
	if start < 0 {
		start = 0
	}
	end := start + visible
	if end > len(rows) {
		end = len(rows)
		start = end - visible
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

func nameColWidth(items []*shellrc.Item, total int) int {
	w := 8
	for _, it := range items {
		n := utf8.RuneCountInString(it.DisplayName())
		if n > w {
			w = n
		}
	}
	if w > 28 {
		w = 28
	}
	if total > 0 && w > total/3 {
		w = total / 3
		if w < 8 {
			w = 8
		}
	}
	return w
}

func padName(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		r := []rune(s)
		if len(r) > width {
			return string(r[:width])
		}
		return s
	}
	return s + strings.Repeat(" ", width-n)
}
