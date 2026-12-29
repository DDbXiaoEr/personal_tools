package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"hosts-manage/internal/hosts"
)

type uiMode int

const (
	modeList uiMode = iota
	modeForm
	modeConfirm
)

type tabKind int

const (
	tabGroups tabKind = iota
	tabEntries
)

type pendingKind int

const (
	pendingNone pendingKind = iota
	pendingDeleteGroup
	pendingDeleteEntry
	pendingQuit
)

type listRow struct {
	header bool
	group  string
	index  int
}

type model struct {
	store *hosts.Store

	tab    tabKind
	mode   uiMode
	cursor int
	dirty  bool

	form         form
	editGroupIdx int
	editEntry    *hosts.Entry
	pending      pendingKind
	status       string
	isErr        bool
	showHelp     bool
	width        int
	height       int
}

func newModel(store *hosts.Store) model {
	return model{
		store:        store,
		tab:          tabGroups,
		width:        100,
		height:       30,
		editGroupIdx: -1,
	}
}

func (m *model) setOK(msg string)  { m.status, m.isErr = msg, false }
func (m *model) setErr(msg string) { m.status, m.isErr = msg, true }

func (m model) Init() tea.Cmd { return textinput.Blink }

func (m *model) ordered() []*hosts.Entry {
	return m.store.OrderedEntries()
}

func (m *model) currentGroup() *hosts.Group {
	if m.cursor < 0 || m.cursor >= len(m.store.Groups) {
		return nil
	}
	return m.store.Groups[m.cursor]
}

func (m *model) currentEntry() *hosts.Entry {
	ordered := m.ordered()
	if m.cursor < 0 || m.cursor >= len(ordered) {
		return nil
	}
	return ordered[m.cursor]
}

func (m *model) tabLen() int {
	if m.tab == tabGroups {
		return len(m.store.Groups)
	}
	return len(m.ordered())
}

func (m *model) clampCursor() {
	n := m.tabLen()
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
	m.cursor += delta
	m.clampCursor()
}

func (m *model) rows() []listRow {
	if m.tab == tabGroups {
		out := make([]listRow, 0, len(m.store.Groups))
		for i := range m.store.Groups {
			out = append(out, listRow{index: i})
		}
		return out
	}
	var out []listRow
	idx := 0
	for _, g := range m.store.Groups {
		count := m.store.EntryCount(g.Name)
		if count == 0 {
			continue
		}
		out = append(out, listRow{header: true, group: g.Name, index: -1})
		for i := 0; i < count; i++ {
			out = append(out, listRow{index: idx})
			idx++
		}
	}
	return out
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
		if m.dirty {
			m.pending = pendingQuit
			m.mode = modeConfirm
			return m, nil
		}
		return m, tea.Quit
	case "1":
		m.switchTab(tabGroups)
	case "2":
		m.switchTab(tabEntries)
	case "tab":
		if m.tab == tabGroups {
			m.switchTab(tabEntries)
		} else {
			m.switchTab(tabGroups)
		}
	case "shift+tab":
		if m.tab == tabGroups {
			m.switchTab(tabEntries)
		} else {
			m.switchTab(tabGroups)
		}
	case "?":
		m.showHelp = !m.showHelp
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
		if n := m.tabLen(); n > 0 {
			m.cursor = n - 1
		}
	case " ":
		if m.tab == tabGroups {
			m.toggleGroup()
		}
	case "a":
		if m.tab == tabGroups {
			return m, m.startAddGroup()
		}
		return m, m.startAddEntry()
	case "enter", "e":
		if m.tab == tabGroups {
			return m, m.startEditGroup()
		}
		return m, m.startEditEntry()
	case "d", "delete", "backspace":
		if m.tab == tabGroups {
			if m.currentGroup() != nil {
				m.pending = pendingDeleteGroup
				m.mode = modeConfirm
			}
		} else if m.currentEntry() != nil {
			m.pending = pendingDeleteEntry
			m.mode = modeConfirm
		}
	}
	return m, nil
}

func (m *model) switchTab(tab tabKind) {
	m.tab = tab
	m.clampCursor()
}

func (m *model) toggleGroup() {
	g := m.currentGroup()
	if g == nil {
		return
	}
	g.Enabled = !g.Enabled
	m.dirty = true
	state := T("已启用", "enabled")
	if !g.Enabled {
		state = T("已禁用", "disabled")
	}
	m.setOK(fmt.Sprintf(T("%s %s，按 s 保存", "%s %s, press 's' to save"), g.Name, state))
}

func (m *model) reload() {
	if m.dirty {
		m.setErr(T("有未保存的修改，请先保存再重载", "Unsaved changes; save first before reload"))
		return
	}
	store, err := hosts.Load(m.store.ConfigPath, m.store.HostsPath)
	if err != nil {
		m.setErr(T("重载失败: ", "reload failed: ") + err.Error())
		return
	}
	m.store = store
	m.clampCursor()
	m.setOK(T("已从文件重载", "Reloaded from file"))
}

func (m *model) save() {
	if !m.dirty {
		m.setOK(T("没有需要保存的修改", "No changes to save"))
		return
	}
	if err := m.store.Save(); err != nil {
		m.setErr(T("保存失败: ", "save failed: ") + err.Error())
		return
	}
	m.dirty = false
	m.setOK(T("已保存到 ", "Saved to ") + m.store.HostsPath)
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "y" || msg.String() == "Y" {
		switch m.pending {
		case pendingDeleteGroup:
			m.deleteCurrentGroup()
		case pendingDeleteEntry:
			m.deleteCurrentEntry()
		case pendingQuit:
			return m, tea.Quit
		}
	}
	m.pending = pendingNone
	m.mode = modeList
	return m, nil
}

func (m *model) deleteCurrentGroup() {
	g := m.currentGroup()
	if g == nil {
		return
	}
	name := g.Name
	m.store.DeleteGroup(name)
	m.dirty = true
	m.clampCursor()
	m.setOK(T("已删除分组 ", "Deleted group ") + name + T("，按 s 保存", ", press 's' to save"))
}

func (m *model) deleteCurrentEntry() {
	e := m.currentEntry()
	if e == nil {
		return
	}
	label := e.IP + " " + e.Host
	m.store.DeleteEntry(e)
	m.dirty = true
	m.clampCursor()
	m.setOK(T("已删除 ", "Deleted ") + label + T("，按 s 保存", ", press 's' to save"))
}

func (m *model) startAddGroup() tea.Cmd {
	m.editGroupIdx = -1
	m.buildGroupForm(nil)
	m.mode = modeForm
	m.status = ""
	return m.form.focusFirst()
}

func (m *model) startEditGroup() tea.Cmd {
	g := m.currentGroup()
	if g == nil {
		return nil
	}
	m.editGroupIdx = m.cursor
	m.buildGroupForm(g)
	m.mode = modeForm
	m.status = ""
	return m.form.focusFirst()
}

func (m *model) buildGroupForm(g *hosts.Group) {
	var f form
	title := T("新增分组", "Add group")
	name := newText(T("分组名", "Name"), "local")
	enabled := newBool(T("启用", "Enabled"), true)
	if g != nil {
		title = T("编辑分组: ", "Edit group: ") + g.Name
		name.setText(g.Name)
		name.readOnly = true
		enabled.boolean = g.Enabled
	}
	f.title = title
	f.add(name, enabled)
	m.form = f
}

func (m *model) startAddEntry() tea.Cmd {
	if len(m.store.Groups) == 0 {
		m.setErr(T("请先在分组页创建分组", "Create a group first on the Groups tab"))
		return nil
	}
	m.editEntry = nil
	m.buildEntryForm(nil)
	m.mode = modeForm
	m.status = ""
	return m.form.focusFirst()
}

func (m *model) startEditEntry() tea.Cmd {
	e := m.currentEntry()
	if e == nil {
		return nil
	}
	m.editEntry = e
	m.buildEntryForm(e)
	m.mode = modeForm
	m.status = ""
	return m.form.focusFirst()
}

func (m *model) groupNames() []string {
	names := make([]string, 0, len(m.store.Groups))
	for _, g := range m.store.Groups {
		names = append(names, g.Name)
	}
	return names
}

func (m *model) buildEntryForm(e *hosts.Entry) {
	names := m.groupNames()
	groupIdx := 0
	if e != nil {
		for i, name := range names {
			if name == e.Group {
				groupIdx = i
				break
			}
		}
	} else if cur := m.currentEntry(); cur != nil {
		for i, name := range names {
			if name == cur.Group {
				groupIdx = i
				break
			}
		}
	}
	var f form
	title := T("新增条目", "Add entry")
	group := newChoice(T("分组", "Group"), names, groupIdx)
	ip := newText("IP", "127.0.0.1")
	host := newText(T("主机名", "Hostnames"), "example.local")
	comment := newText(T("备注", "Comment"), T("可选", "optional"))
	if e != nil {
		title = T("编辑条目: ", "Edit entry: ") + e.Host
		ip.setText(e.IP)
		host.setText(e.Host)
		comment.setText(e.Comment)
	}
	f.title = title
	f.add(group, ip, host, comment)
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
		return m, m.form.next()
	case "shift+tab":
		return m, m.form.prev()
	case "up":
		if ok, cmd := m.form.moveUp(); ok {
			return m, cmd
		}
	case "down":
		if ok, cmd := m.form.moveDown(); ok {
			return m, cmd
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
	if m.tab == tabGroups {
		return m.submitGroupForm()
	}
	return m.submitEntryForm()
}

func (m *model) submitGroupForm() error {
	enabled := m.form.fields[1].boolean
	if m.editGroupIdx >= 0 && m.editGroupIdx < len(m.store.Groups) {
		m.store.Groups[m.editGroupIdx].Enabled = enabled
		m.dirty = true
		return nil
	}
	name := m.form.fields[0].text()
	if err := hosts.ValidateGroupName(name); err != nil {
		return err
	}
	if m.store.HasGroup(name) {
		return fmt.Errorf(T("分组已存在: %s", "group already exists: %s"), name)
	}
	m.store.Groups = append(m.store.Groups, &hosts.Group{Name: name, Enabled: enabled})
	m.cursor = len(m.store.Groups) - 1
	m.dirty = true
	return nil
}

func (m *model) submitEntryForm() error {
	entry := &hosts.Entry{
		Group:   m.form.fields[0].choiceValue(),
		IP:      m.form.fields[1].text(),
		Host:    m.form.fields[2].text(),
		Comment: m.form.fields[3].text(),
	}
	normalized, err := hosts.NormalizeEntry(entry)
	if err != nil {
		return err
	}
	if !m.store.HasGroup(normalized.Group) {
		return errors.New(T("分组不存在", "group does not exist"))
	}
	if m.editEntry != nil {
		m.editEntry.Group = normalized.Group
		m.editEntry.IP = normalized.IP
		m.editEntry.Host = normalized.Host
		m.editEntry.Comment = normalized.Comment
	} else {
		m.store.Entries = append(m.store.Entries, normalized)
		m.editEntry = normalized
	}
	m.dirty = true
	ordered := m.ordered()
	for i, e := range ordered {
		if e == m.editEntry {
			m.cursor = i
			break
		}
	}
	return nil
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
	case pendingDeleteGroup:
		if g := m.currentGroup(); g != nil {
			return fmt.Sprintf(T("确定删除 %q ?", `Delete %q?`), g.Name)
		}
		return T("确定删除该项 ?", "Delete this item?")
	case pendingDeleteEntry:
		if e := m.currentEntry(); e != nil {
			return fmt.Sprintf(T("确定删除 %q ?", `Delete %q?`), e.IP+" "+e.Host)
		}
		return T("确定删除该项 ?", "Delete this item?")
	case pendingQuit:
		return T("有未保存的修改，确定退出 ?", "Unsaved changes, quit anyway?")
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
	labels := []struct {
		tab   tabKind
		label string
	}{
		{tabGroups, T("1 分组", "1 Groups")},
		{tabEntries, T("2 条目", "2 Entries")},
	}
	for _, item := range labels {
		if item.tab == m.tab {
			parts = append(parts, activeTabStyle.Render(item.label))
		} else {
			parts = append(parts, inactiveTabStyle.Render(item.label))
		}
	}
	mark := ""
	if m.dirty {
		mark = " *"
	}
	return titleStyle.Render("hosts_manage") + "  " + strings.Join(parts, "") + dimStyle.Render("  "+m.store.HostsPath+mark)
}

func (m model) bodyView() string {
	if m.tab == tabGroups {
		return m.groupsBody()
	}
	return m.entriesBody()
}

func (m model) groupsBody() string {
	groups := m.store.Groups
	if len(groups) == 0 {
		return dimStyle.Render(T("暂无分组，按 'a' 新增。", "No groups yet, press 'a' to add.")) + "\n"
	}
	rows := m.rows()
	visible := m.listRows()
	start, end := windowRows(rows, m.cursor, visible)
	nameWidth := groupNameWidth(groups, m.width)
	var b strings.Builder
	for i := start; i < end; i++ {
		g := groups[rows[i].index]
		prefix := "[off]"
		if g.Enabled {
			prefix = "[on ]"
		}
		count := fmt.Sprintf(T("%d 条", "%d entries"), m.store.EntryCount(g.Name))
		plain := fmt.Sprintf("%s  %s  %s", prefix, padName(g.Name, nameWidth), count)
		if rows[i].index == m.cursor {
			b.WriteString(selectedStyle.Render("› " + plain))
		} else {
			b.WriteString("  " + prefix + "  " + padName(g.Name, nameWidth) + "  " + dimStyle.Render(count))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m model) entriesBody() string {
	ordered := m.ordered()
	if len(ordered) == 0 {
		return dimStyle.Render(T("暂无条目，按 'a' 新增。", "No entries yet, press 'a' to add.")) + "\n"
	}
	rows := m.rows()
	visible := m.listRows()
	start, end := windowRows(rows, m.cursor, visible)
	ipWidth := entryIPWidth(ordered, m.width)
	var b strings.Builder
	for i := start; i < end; i++ {
		row := rows[i]
		if row.header {
			label := "── " + row.group + " ──"
			b.WriteString(catStyle.Render(label))
			if g := m.store.Group(row.group); g != nil && !g.Enabled {
				b.WriteString(dimStyle.Render("  " + T("未启用", "disabled")))
			}
			b.WriteString("\n")
			continue
		}
		e := ordered[row.index]
		ip := padName(e.IP, ipWidth)
		comment := ""
		if e.Comment != "" {
			comment = "  # " + e.Comment
		}
		if row.index == m.cursor {
			b.WriteString(selectedStyle.Render("› " + ip + "  " + e.Host + comment))
		} else {
			b.WriteString("  " + ip + "  " + e.Host + dimStyle.Render(comment))
		}
		b.WriteString("\n")
	}
	return b.String()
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
	if m.tab == tabGroups {
		return T("1/2 切换 · space 启用/禁用 · a 新增 · enter/e 编辑 · d 删除 · s 保存 · r 重载 · ? 帮助 · q 退出",
			"1/2 switch · space enable/disable · a add · enter/e edit · d delete · s save · r reload · ? help · q quit")
	}
	return T("1/2 切换 · a 新增 · enter/e 编辑 · d 删除 · s 保存 · r 重载 · ? 帮助 · q 退出",
		"1/2 switch · a add · enter/e edit · d delete · s save · r reload · ? help · q quit")
}

func (m model) helpView() string {
	return dimStyle.Render(T(
		"提示：\n"+
			"  · 分组配置保存在 "+m.store.ConfigPath+"，启用的分组写入 "+m.store.HostsPath+" 托管区块。\n"+
			"  · 托管区块以 # >>> hosts_manage >>> / # <<< hosts_manage <<< 标记，区块外内容原样保留。\n"+
			"  · 修改先留在内存，按 s 保存配置并更新 hosts，写入前生成 .bak 备份。\n"+
			"  · 条目格式：IP 主机名 备注；多个主机名用空格分隔。\n"+
			"  · 分组页按 space 启用/禁用；禁用的分组不会写入 hosts。\n"+
			"  · 删除分组会同时删除组内所有条目。\n"+
			"  · 写入 /etc/hosts 需要相应权限。",
		"Tips:\n"+
			"  · Group config: "+m.store.ConfigPath+"; enabled groups are written to the managed block in "+m.store.HostsPath+".\n"+
			"  · The managed block is marked by # >>> hosts_manage >>> / # <<< hosts_manage <<<; content outside it is preserved.\n"+
			"  · Edits stay in memory; 's' saves the config and updates hosts, creating .bak backups first.\n"+
			"  · Entry format: IP hostnames comment; separate multiple hostnames with spaces.\n"+
			"  · Press space on the Groups tab to enable/disable; disabled groups are not written to hosts.\n"+
			"  · Deleting a group also deletes all of its entries.\n"+
			"  · Writing /etc/hosts requires appropriate permissions."))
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

func groupNameWidth(groups []*hosts.Group, total int) int {
	w := 8
	for _, g := range groups {
		n := utf8.RuneCountInString(g.Name)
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

func entryIPWidth(entries []*hosts.Entry, total int) int {
	w := 15
	for _, e := range entries {
		n := utf8.RuneCountInString(e.IP)
		if n > w {
			w = n
		}
	}
	if w > 28 {
		w = 28
	}
	if total > 0 && w > total/3 {
		w = total / 3
		if w < 12 {
			w = 12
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
