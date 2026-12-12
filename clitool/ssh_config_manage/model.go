package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"sshconfig-manage/internal/sshconfig"
)

type mode int

const (
	modeList mode = iota
	modeForm
	modeBulk
	modeTemplateForm
	modeTemplatePick
	modeGroupSelect
	modeGroupPick
	modeGroupNew
	modeConfirmDelete
	modeConfirmDeleteTemplate
	modeConfirmQuit
)

var knownKeys = []string{"HostName", "User", "Port", "IdentityFile", "IdentitiesOnly", "ProxyJump"}

const (
	identitiesOnlyInputIndex = 5
	proxyJumpInputIndex      = 6

	bulkIdentitiesOnlyInputIndex = 3
	bulkProxyJumpInputIndex      = 4
)

var groupInputIndex = len(knownKeys) + 1

var identitiesOnlyStates = []string{"", "yes", "no"}

type model struct {
	path      string
	cfg       *sshconfig.Config
	mode      mode
	dirty     bool
	msg       string
	isErr     bool
	cursor    int
	collapsed map[string]bool

	inputs  []textinput.Model
	labels  []string
	extra   textarea.Model
	focus   int
	editing *sshconfig.Host

	bulkInputs []textinput.Model
	bulkLabels []string
	bulkHosts  textarea.Model

	templateInputs  []textinput.Model
	templateLabels  []string
	templateEditing int
	pickCursor      int

	groupSel        map[int]bool
	groupHostCursor int
	groupTarget     []int
	groupPickCursor int
	groupNewInput   textinput.Model

	width  int
	height int
}

func newModel(path string, cfg *sshconfig.Config) model {
	m := model{path: path, cfg: cfg, width: 80, height: 24, collapsed: map[string]bool{}}
	m.extra = textarea.New()
	m.extra.Placeholder = T("每行一条，例如：\nForwardAgent yes\nLocalForward 8080 localhost:80", "One per line, e.g.:\nForwardAgent yes\nLocalForward 8080 localhost:80")
	m.extra.ShowLineNumbers = false
	m.extra.SetHeight(4)
	m.bulkHosts = textarea.New()
	m.bulkHosts.Placeholder = T("每行一台，例如：\nweb-1 10.0.0.1\nweb-2 10.0.0.2 root 22\n10.0.0.3", "One host per line, e.g.:\nweb-1 10.0.0.1\nweb-2 10.0.0.2 root 22\n10.0.0.3")
	m.bulkHosts.ShowLineNumbers = false
	m.bulkHosts.SetHeight(8)
	m.groupNewInput = textinput.New()
	m.groupNewInput.Placeholder = T("例如：prod", "e.g. prod")
	m.groupNewInput.Prompt = ""
	m.groupNewInput.CharLimit = 64
	m.clampCursor()
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m *model) newInputs() {
	defs := []struct{ label, placeholder string }{
		{T("Host (别名)", "Host (alias)"), "myserver"},
		{"HostName", "192.168.1.10"},
		{"User", "root"},
		{"Port", "22"},
		{"IdentityFile", "~/.ssh/id_rsa"},
		{T("仅用指定密钥", "IdentitiesOnly"), T("留空=不设置，←/→ 切换", "empty=unset, ←/→ cycle")},
		{"ProxyJump", T("如：bastion，←/→ 从主机选", "e.g. bastion, ←/→ pick from hosts")},
		{T("分组", "Group"), T("prod，←/→ 选择分组，留空为未分组", "prod, ←/→ select, empty = ungrouped")},
	}
	m.inputs = make([]textinput.Model, len(defs))
	m.labels = make([]string, len(defs))
	for i, d := range defs {
		ti := textinput.New()
		ti.Placeholder = d.placeholder
		ti.Prompt = ""
		ti.CharLimit = 256
		m.inputs[i] = ti
		m.labels[i] = d.label
	}
}

func (m *model) loadHostIntoForm(h *sshconfig.Host) {
	m.newInputs()
	if h != nil {
		vals := []string{h.Name, h.Get("HostName"), h.Get("User"), h.Get("Port"), h.Get("IdentityFile"), strings.ToLower(h.Get("IdentitiesOnly")), h.Get("ProxyJump"), h.Group}
		for i, v := range vals {
			m.inputs[i].SetValue(v)
		}
		var extraLines []string
		for _, o := range h.Options {
			if !isKnown(o.Key) {
				extraLines = append(extraLines, o.Key+" "+o.Value)
			}
		}
		m.extra.SetValue(strings.Join(extraLines, "\n"))
	} else {
		m.extra.SetValue("")
	}
	m.focus = 0
	m.inputs[0].Focus()
}

func (m *model) loadBulkForm() {
	defs := []struct{ label, placeholder string }{
		{"User", "root"},
		{"Port", "22"},
		{"IdentityFile", "~/.ssh/id_rsa"},
		{T("仅用指定密钥", "IdentitiesOnly"), T("留空=不设置，←/→ 切换", "empty=unset, ←/→ cycle")},
		{"ProxyJump", T("如：bastion，←/→ 从主机选", "e.g. bastion, ←/→ pick from hosts")},
	}
	m.bulkInputs = make([]textinput.Model, len(defs))
	m.bulkLabels = make([]string, len(defs))
	for i, d := range defs {
		ti := textinput.New()
		ti.Placeholder = d.placeholder
		ti.Prompt = ""
		ti.CharLimit = 256
		m.bulkInputs[i] = ti
		m.bulkLabels[i] = d.label
	}
	if idx, ok := m.selectedHost(); ok {
		h := m.cfg.Hosts[idx]
		vals := []string{h.Get("User"), h.Get("Port"), h.Get("IdentityFile"), strings.ToLower(h.Get("IdentitiesOnly")), h.Get("ProxyJump")}
		for i, v := range vals {
			m.bulkInputs[i].SetValue(v)
		}
	}
	m.bulkHosts.SetValue("")
	m.focus = 0
	m.bulkInputs[0].Focus()
}

func isKnown(key string) bool {
	for _, k := range knownKeys {
		if strings.EqualFold(k, key) {
			return true
		}
	}
	return false
}

func normalizeGroupName(s string) string {
	if s == sshconfig.GroupUngrouped || strings.EqualFold(s, "ungrouped") {
		return ""
	}
	return s
}

func (m model) groupFormOptions() []string {
	return append(m.cfg.Groups(), sshconfig.GroupUngrouped)
}

func (m *model) cycleGroupChoice(delta int) {
	cycleTextChoice(&m.inputs[groupInputIndex], m.groupFormOptions(), delta)
}

func cycleTextChoice(ti *textinput.Model, opts []string, delta int) {
	if len(opts) == 0 {
		return
	}
	cur := strings.TrimSpace(ti.Value())
	idx := -1
	for i, o := range opts {
		if o == cur {
			idx = i
			break
		}
	}
	next := 0
	if idx >= 0 {
		next = (idx + delta + len(opts)) % len(opts)
	} else if delta < 0 {
		next = len(opts) - 1
	}
	ti.SetValue(opts[next])
}

func (m model) jumpHostOptions(exclude *sshconfig.Host) []string {
	var opts []string
	for _, h := range m.cfg.Hosts {
		if h == exclude {
			continue
		}
		opts = append(opts, h.Name)
	}
	return opts
}

func (m *model) cycleIdentitiesOnly(delta int) {
	cycleTextChoice(&m.inputs[identitiesOnlyInputIndex], identitiesOnlyStates, delta)
}

func (m *model) cycleProxyJump(delta int) {
	cycleTextChoice(&m.inputs[proxyJumpInputIndex], m.jumpHostOptions(m.editing), delta)
}

func (m *model) cycleBulkIdentitiesOnly(delta int) {
	cycleTextChoice(&m.bulkInputs[bulkIdentitiesOnlyInputIndex], identitiesOnlyStates, delta)
}

func (m *model) cycleBulkProxyJump(delta int) {
	cycleTextChoice(&m.bulkInputs[bulkProxyJumpInputIndex], m.jumpHostOptions(nil), delta)
}

func (m model) totalItems() int {
	return len(m.cfg.Templates) + len(m.cfg.Hosts)
}

type rowKind int

const (
	rowSection rowKind = iota
	rowGroup
	rowTemplate
	rowHost
)

type listRow struct {
	kind      rowKind
	name      string
	detail    string
	tmplIdx   int
	hostIdx   int
	count     int
	collapsed bool
}

func (m model) hostRow(i int) listRow {
	h := m.cfg.Hosts[i]
	return listRow{kind: rowHost, hostIdx: i, name: h.Name, detail: hostDetail(h)}
}

func (m model) listRows() []listRow {
	var rows []listRow
	if len(m.cfg.Templates) > 0 {
		rows = append(rows, listRow{kind: rowSection, name: T("── 模板 ──", "── Templates ──")})
		for i, t := range m.cfg.Templates {
			rows = append(rows, listRow{kind: rowTemplate, tmplIdx: i, name: t.Name, detail: templateDetail(t)})
		}
	}
	if len(m.cfg.Hosts) == 0 {
		return rows
	}
	rows = append(rows, listRow{kind: rowSection, name: T("── 主机 ──", "── Hosts ──")})
	groups := m.cfg.Groups()
	if len(groups) == 0 {
		for i := range m.cfg.Hosts {
			rows = append(rows, m.hostRow(i))
		}
		return rows
	}
	byGroup := map[string][]int{}
	var order []string
	for i, h := range m.cfg.Hosts {
		if _, ok := byGroup[h.Group]; !ok {
			order = append(order, h.Group)
		}
		byGroup[h.Group] = append(byGroup[h.Group], i)
	}
	for _, g := range order {
		key := g
		if key == "" {
			key = sshconfig.GroupUngrouped
		}
		collapsedHere := m.collapsed[key]
		rows = append(rows, listRow{kind: rowGroup, name: key, count: len(byGroup[g]), collapsed: collapsedHere})
		if collapsedHere {
			continue
		}
		for _, i := range byGroup[g] {
			rows = append(rows, m.hostRow(i))
		}
	}
	return rows
}

func firstSelectableRow(rows []listRow) int {
	for i, r := range rows {
		if r.kind != rowSection {
			return i
		}
	}
	return 0
}

func lastSelectableRow(rows []listRow) int {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].kind != rowSection {
			return i
		}
	}
	return 0
}

func (m *model) clampCursor() {
	rows := m.listRows()
	if len(rows) == 0 {
		m.cursor = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(rows) {
		m.cursor = len(rows) - 1
	}
	for m.cursor < len(rows) && rows[m.cursor].kind == rowSection {
		m.cursor++
	}
	if m.cursor >= len(rows) {
		m.cursor = lastSelectableRow(rows)
	}
}

func (m *model) moveCursor(delta int) {
	rows := m.listRows()
	pos := m.cursor
	for step := 0; step < len(rows); step++ {
		pos += delta
		if pos < 0 || pos >= len(rows) {
			return
		}
		if rows[pos].kind != rowSection {
			m.cursor = pos
			return
		}
	}
}

func (m *model) selectTemplate(index int) {
	rows := m.listRows()
	for i, r := range rows {
		if r.kind == rowTemplate && r.tmplIdx == index {
			m.cursor = i
			return
		}
	}
	m.clampCursor()
}

func (m *model) selectHost(index int) {
	if index >= 0 && index < len(m.cfg.Hosts) {
		key := m.cfg.Hosts[index].Group
		if key == "" {
			key = sshconfig.GroupUngrouped
		}
		delete(m.collapsed, key)
	}
	rows := m.listRows()
	for i, r := range rows {
		if r.kind == rowHost && r.hostIdx == index {
			m.cursor = i
			return
		}
	}
	m.clampCursor()
}

func (m *model) toggleGroup() {
	rows := m.listRows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return
	}
	row := rows[m.cursor]
	key := ""
	switch row.kind {
	case rowGroup:
		key = row.name
	case rowHost:
		key = sshconfig.GroupUngrouped
		if g := m.cfg.Hosts[row.hostIdx].Group; g != "" {
			key = g
		}
	default:
		return
	}
	if m.collapsed[key] {
		delete(m.collapsed, key)
	} else {
		m.collapsed[key] = true
	}
	rows = m.listRows()
	for i, r := range rows {
		if r.kind == rowGroup && r.name == key {
			m.cursor = i
			return
		}
	}
	m.clampCursor()
}

var groupNewEntry = T("＋ 新建分组…", "＋ New group…")

func (m *model) startGroupSelect() {
	m.groupSel = map[int]bool{}
	rows := m.listRows()
	if m.cursor >= 0 && m.cursor < len(rows) {
		row := rows[m.cursor]
		if row.kind == rowHost {
			m.groupSel[row.hostIdx] = true
		} else if row.kind == rowGroup {
			g := row.name
			if g == sshconfig.GroupUngrouped {
				g = ""
			}
			for i, h := range m.cfg.Hosts {
				if h.Group == g {
					m.groupSel[i] = true
				}
			}
		}
	}
	m.groupHostCursor = 0
	m.mode = modeGroupSelect
	m.msg = ""
	m.isErr = false
}

func (m model) groupPickEntries() []string {
	entries := append([]string{}, m.cfg.Groups()...)
	return append(entries, groupNewEntry, sshconfig.GroupUngrouped)
}

func (m *model) confirmGroupPick(index int) {
	entries := m.groupPickEntries()
	if index < 0 || index >= len(entries) {
		return
	}
	name := entries[index]
	if name == groupNewEntry {
		m.mode = modeGroupNew
		m.groupNewInput.SetValue("")
		m.groupNewInput.Focus()
		m.msg = ""
		m.isErr = false
		return
	}
	m.applyGroupMove(name)
}

func (m *model) applyGroupMove(group string) {
	group = normalizeGroupName(strings.TrimSpace(group))
	for _, idx := range m.groupTarget {
		if idx >= 0 && idx < len(m.cfg.Hosts) {
			m.cfg.Hosts[idx].Group = group
		}
	}
	count := len(m.groupTarget)
	if count > 0 {
		m.selectHost(m.groupTarget[count-1])
	}
	m.dirty = true
	m.mode = modeList
	if group == "" {
		m.msg = fmt.Sprintf(T("已将 %d 台主机移出分组，按 s 保存到文件", "Moved %d hosts out of groups, press 's' to save"), count)
	} else {
		m.msg = fmt.Sprintf(T("已将 %d 台主机移至分组 %s，按 s 保存到文件", "Moved %d hosts to group %s, press 's' to save"), count, group)
	}
	m.isErr = false
}

func (m model) selectedTemplate() (int, bool) {
	rows := m.listRows()
	if m.cursor >= 0 && m.cursor < len(rows) && rows[m.cursor].kind == rowTemplate {
		return rows[m.cursor].tmplIdx, true
	}
	return 0, false
}

func (m model) selectedHost() (int, bool) {
	rows := m.listRows()
	if m.cursor >= 0 && m.cursor < len(rows) && rows[m.cursor].kind == rowHost {
		return rows[m.cursor].hostIdx, true
	}
	return 0, false
}

func (m model) cursorOnGroup() bool {
	rows := m.listRows()
	return m.cursor >= 0 && m.cursor < len(rows) && rows[m.cursor].kind == rowGroup
}

func hostDetail(h *sshconfig.Host) string {
	detail := h.Get("HostName")
	if u := h.Get("User"); u != "" {
		detail = u + "@" + detail
	}
	if p := h.Get("Port"); p != "" && p != "22" {
		detail += ":" + p
	}
	return detail
}

func (m *model) startNewHost(tpl *sshconfig.Template) {
	m.mode = modeForm
	m.editing = nil
	m.msg = ""
	var h *sshconfig.Host
	if tpl != nil {
		h = &sshconfig.Host{}
		tpl.ApplyTo(h)
	}
	m.loadHostIntoForm(h)
	if tpl != nil {
		m.inputs[0].Placeholder = T("留空则使用主机名/IP", "Empty to use host/IP")
		m.focus = 1
		m.focusHostInputs()
		m.msg = T("已套用模板 ", "Applied template ") + tpl.Name + T("，填写 HostName 后按 ctrl+s 保存", ", set HostName then press ctrl+s to save")
		m.isErr = false
	}
}

func (m *model) focusHostInputs() {
	for i := range m.inputs {
		if i == m.focus {
			m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
}

func (m *model) newTemplateInputs() {
	defs := []struct{ label, placeholder string }{
		{T("模板名", "Template"), "prod"},
		{"User", "root"},
		{"Port", "22"},
		{"IdentityFile", "~/.ssh/id_rsa"},
	}
	m.templateInputs = make([]textinput.Model, len(defs))
	m.templateLabels = make([]string, len(defs))
	for i, d := range defs {
		ti := textinput.New()
		ti.Placeholder = d.placeholder
		ti.Prompt = ""
		ti.CharLimit = 256
		m.templateInputs[i] = ti
		m.templateLabels[i] = d.label
	}
}

func (m *model) loadTemplateIntoForm(index int) {
	m.newTemplateInputs()
	m.templateEditing = index
	if t := m.cfg.TemplateAt(index); t != nil {
		vals := []string{t.Name, t.User, t.Port, t.IdentityFile}
		for i, v := range vals {
			m.templateInputs[i].SetValue(v)
		}
		m.focus = 1
	} else {
		m.templateEditing = -1
		m.focus = 0
	}
	m.focusTemplateInputs()
}

func (m *model) focusTemplateInputs() {
	for i := range m.templateInputs {
		if i == m.focus && !(m.templateEditing >= 0 && i == 0) {
			m.templateInputs[i].Focus()
		} else {
			m.templateInputs[i].Blur()
		}
	}
}

func (m *model) templateFocusIndexes() []int {
	if m.templateEditing >= 0 {
		return []int{1, 2, 3}
	}
	return []int{0, 1, 2, 3}
}

func (m *model) moveTemplateFocus(delta int) {
	indexes := m.templateFocusIndexes()
	for i, idx := range indexes {
		if idx == m.focus {
			next := (i + delta + len(indexes)) % len(indexes)
			m.focus = indexes[next]
			return
		}
	}
	m.focus = indexes[0]
}

func (m *model) startTemplateFromHost(h *sshconfig.Host) {
	if h == nil {
		return
	}
	m.mode = modeTemplateForm
	m.msg = ""
	m.loadTemplateIntoForm(-1)
	m.templateInputs[0].SetValue(sshconfig.UniqueTemplateName(m.cfg.Templates, h.Name))
	m.templateInputs[1].SetValue(h.Get("User"))
	m.templateInputs[2].SetValue(h.Get("Port"))
	m.templateInputs[3].SetValue(h.Get("IdentityFile"))
	m.focus = 0
	m.focusTemplateInputs()
}

func (m *model) submitTemplate() {
	name := strings.TrimSpace(m.templateInputs[0].Value())
	if name == "" {
		m.msg = T("模板名不能为空", "Template name required")
		m.isErr = true
		return
	}
	if m.templateEditing < 0 && m.cfg.HasTemplate(name) {
		m.msg = fmt.Sprintf(T("模板 %q 已存在", "Template %q exists"), name)
		m.isErr = true
		return
	}
	user := strings.TrimSpace(m.templateInputs[1].Value())
	port := strings.TrimSpace(m.templateInputs[2].Value())
	identity := strings.TrimSpace(m.templateInputs[3].Value())
	if m.templateEditing >= 0 && m.templateEditing < len(m.cfg.Templates) {
		t := m.cfg.Templates[m.templateEditing]
		t.User = user
		t.Port = port
		t.IdentityFile = identity
		m.selectTemplate(m.templateEditing)
	} else {
		m.cfg.Templates = append(m.cfg.Templates, &sshconfig.Template{Name: name, User: user, Port: port, IdentityFile: identity})
		m.selectTemplate(len(m.cfg.Templates) - 1)
	}
	m.dirty = true
	m.mode = modeList
	m.msg = T("模板已更新，按 s 保存到文件", "Template updated, press 's' to save to file")
	m.isErr = false
}

func (m *model) buildHostFromForm() *sshconfig.Host {
	name := strings.TrimSpace(m.inputs[0].Value())
	if name == "" {
		name = strings.TrimSpace(m.inputs[1].Value())
	}
	if name == "" {
		name = "unnamed"
	}
	h := &sshconfig.Host{Name: name, Group: normalizeGroupName(strings.TrimSpace(m.inputs[groupInputIndex].Value()))}
	for i, key := range knownKeys {
		v := strings.TrimSpace(m.inputs[i+1].Value())
		if key == "IdentitiesOnly" {
			v = strings.ToLower(v)
		}
		if v != "" {
			h.Options = append(h.Options, sshconfig.Option{Key: key, Value: v})
		}
	}
	for _, line := range strings.Split(m.extra.Value(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		key := fields[0]
		val := strings.TrimSpace(strings.TrimPrefix(line, key))
		h.Options = append(h.Options, sshconfig.Option{Key: key, Value: val})
	}
	return h
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case modeList:
			return m.updateList(msg)
		case modeForm:
			return m.updateForm(msg)
		case modeBulk:
			return m.updateBulk(msg)
		case modeTemplateForm:
			return m.updateTemplateForm(msg)
		case modeTemplatePick:
			return m.updateTemplatePick(msg)
		case modeGroupSelect:
			return m.updateGroupSelect(msg)
		case modeGroupPick:
			return m.updateGroupPick(msg)
		case modeGroupNew:
			return m.updateGroupNew(msg)
		case modeConfirmDelete, modeConfirmDeleteTemplate, modeConfirmQuit:
			return m.updateConfirm(msg)
		}
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.clampCursor()
	switch msg.String() {
	case "q", "ctrl+c":
		if m.dirty {
			m.mode = modeConfirmQuit
			return m, nil
		}
		return m, tea.Quit
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "g", "home":
		m.cursor = firstSelectableRow(m.listRows())
	case "G", "end":
		m.cursor = lastSelectableRow(m.listRows())
	case " ", "space", "z":
		m.toggleGroup()
	case "a":
		m.startNewHost(nil)
		return m, textinput.Blink
	case "t":
		if len(m.cfg.Templates) == 0 {
			m.msg = T("暂无模板，按 n 新建模板", "No templates yet, press 'n' to create")
			m.isErr = false
			return m, nil
		}
		m.mode = modeTemplatePick
		m.pickCursor = 0
		m.msg = ""
		return m, nil
	case "n":
		m.loadTemplateIntoForm(-1)
		m.mode = modeTemplateForm
		m.msg = ""
		return m, textinput.Blink
	case "T":
		if index, ok := m.selectedHost(); ok {
			m.startTemplateFromHost(m.cfg.Hosts[index])
			return m, textinput.Blink
		}
		m.msg = T("请先选择一台主机", "Select a host first")
		m.isErr = false
	case "c":
		if index, ok := m.selectedHost(); ok {
			src := m.cfg.Hosts[index]
			dup := src.Clone()
			dup.Name = sshconfig.UniqueHostName(m.cfg.Hosts, src.Name)
			m.mode = modeForm
			m.editing = nil
			m.msg = ""
			m.loadHostIntoForm(dup)
			return m, textinput.Blink
		}
		m.msg = T("请先选择一台主机", "Select a host first")
		m.isErr = false
	case "A":
		m.mode = modeBulk
		m.msg = ""
		m.loadBulkForm()
		return m, textinput.Blink
	case "m":
		if len(m.cfg.Hosts) == 0 {
			m.msg = T("暂无主机，按 'a' 新增", "No hosts yet, press 'a' to add")
			m.isErr = false
			return m, nil
		}
		m.startGroupSelect()
		return m, nil
	case "enter", "e":
		if m.cursorOnGroup() {
			m.toggleGroup()
			return m, nil
		}
		if index, ok := m.selectedTemplate(); ok {
			m.loadTemplateIntoForm(index)
			m.mode = modeTemplateForm
			m.msg = ""
			return m, textinput.Blink
		}
		if index, ok := m.selectedHost(); ok {
			m.mode = modeForm
			m.editing = m.cfg.Hosts[index]
			m.msg = ""
			m.loadHostIntoForm(m.editing)
			return m, textinput.Blink
		}
	case "d", "delete", "backspace":
		if _, ok := m.selectedTemplate(); ok {
			m.mode = modeConfirmDeleteTemplate
		} else if _, ok := m.selectedHost(); ok {
			m.mode = modeConfirmDelete
		} else {
			m.msg = T("光标在分组行，按 space 折叠或展开", "On a group row, press space to toggle")
			m.isErr = false
		}
	case "s":
		m.save()
	}
	return m, nil
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	confirmMode := m.mode
	key := msg.String()
	confirmed := key == "y" || key == "Y"
	if confirmMode == modeConfirmDelete || confirmMode == modeConfirmDeleteTemplate {
		if key == "d" || key == "delete" || key == "backspace" {
			confirmed = true
		}
	}
	if confirmed {
		switch confirmMode {
		case modeConfirmQuit:
			return m, tea.Quit
		case modeConfirmDeleteTemplate:
			if index, ok := m.selectedTemplate(); ok {
				m.cfg.Templates = append(m.cfg.Templates[:index], m.cfg.Templates[index+1:]...)
				m.dirty = true
				m.msg = T("已删除模板，按 s 保存", "Deleted template, press 's' to save")
				m.isErr = false
			}
		case modeConfirmDelete:
			if index, ok := m.selectedHost(); ok {
				m.cfg.Hosts = append(m.cfg.Hosts[:index], m.cfg.Hosts[index+1:]...)
				m.dirty = true
				m.msg = T("已删除，按 s 保存", "Deleted, press 's' to save")
				m.isErr = false
			}
		}
	}
	m.clampCursor()
	m.mode = modeList
	return m, nil
}

func (m model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.inputs) + 1
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		return m, nil
	case "ctrl+s":
		h := m.buildHostFromForm()
		if m.editing == nil && m.cfg.HasHost(h.Name) {
			m.msg = fmt.Sprintf(T("别名 %q 已存在", "Alias %q exists"), h.Name)
			m.isErr = true
			return m, nil
		}
		if pj := h.Get("ProxyJump"); pj != "" && strings.EqualFold(pj, h.Name) {
			m.msg = T("跳板机不能是主机自身", "ProxyJump cannot be the host itself")
			m.isErr = true
			return m, nil
		}
		if m.editing != nil {
			m.editing.Name = h.Name
			m.editing.Group = h.Group
			m.editing.Options = h.Options
			for i, hh := range m.cfg.Hosts {
				if hh == m.editing {
					m.selectHost(i)
					break
				}
			}
		} else {
			m.cfg.Hosts = append(m.cfg.Hosts, h)
			m.selectHost(len(m.cfg.Hosts) - 1)
		}
		m.dirty = true
		m.mode = modeList
		m.msg = T("已更新，按 s 保存到文件", "Updated, press 's' to save to file")
		m.isErr = false
		return m, nil
	case "tab", "down":
		m.focus = (m.focus + 1) % total
	case "shift+tab", "up":
		m.focus = (m.focus - 1 + total) % total
	case "enter":
		if m.focus < len(m.inputs) {
			m.focus++
			if m.focus > len(m.inputs)-1 {
				m.focus = len(m.inputs)
			}
		}
	}

	switch m.focus {
	case groupInputIndex:
		switch msg.String() {
		case "left":
			m.cycleGroupChoice(-1)
			return m, nil
		case "right":
			m.cycleGroupChoice(1)
			return m, nil
		}
	case identitiesOnlyInputIndex:
		switch msg.String() {
		case "left":
			m.cycleIdentitiesOnly(-1)
			return m, nil
		case "right":
			m.cycleIdentitiesOnly(1)
			return m, nil
		}
	case proxyJumpInputIndex:
		switch msg.String() {
		case "left":
			m.cycleProxyJump(-1)
			return m, nil
		case "right":
			m.cycleProxyJump(1)
			return m, nil
		}
	}

	for i := range m.inputs {
		if i == m.focus {
			m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	var cmd tea.Cmd
	if m.focus < len(m.inputs) {
		m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	} else {
		m.extra.Focus()
		m.extra, cmd = m.extra.Update(msg)
	}
	return m, cmd
}

func (m model) updateBulk(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.bulkInputs) + 1
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		return m, nil
	case "ctrl+s":
		if err := m.submitBulk(); err != nil {
			m.msg = err.Error()
			m.isErr = true
			return m, nil
		}
		return m, nil
	case "tab", "down":
		m.focus = (m.focus + 1) % total
	case "shift+tab", "up":
		m.focus = (m.focus - 1 + total) % total
	case "enter":
		if m.focus < len(m.bulkInputs) {
			m.focus++
			if m.focus > len(m.bulkInputs)-1 {
				m.focus = len(m.bulkInputs)
			}
		}
	}

	switch m.focus {
	case bulkIdentitiesOnlyInputIndex:
		switch msg.String() {
		case "left":
			m.cycleBulkIdentitiesOnly(-1)
			return m, nil
		case "right":
			m.cycleBulkIdentitiesOnly(1)
			return m, nil
		}
	case bulkProxyJumpInputIndex:
		switch msg.String() {
		case "left":
			m.cycleBulkProxyJump(-1)
			return m, nil
		case "right":
			m.cycleBulkProxyJump(1)
			return m, nil
		}
	}

	for i := range m.bulkInputs {
		if i == m.focus {
			m.bulkInputs[i].Focus()
		} else {
			m.bulkInputs[i].Blur()
		}
	}
	var cmd tea.Cmd
	if m.focus < len(m.bulkInputs) {
		m.bulkInputs[m.focus], cmd = m.bulkInputs[m.focus].Update(msg)
		m.bulkHosts.Blur()
	} else {
		m.bulkHosts.Focus()
		m.bulkHosts, cmd = m.bulkHosts.Update(msg)
	}
	return m, cmd
}

func (m model) updateTemplateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
		return m, nil
	case "ctrl+s":
		m.submitTemplate()
		return m, nil
	case "tab", "down":
		m.moveTemplateFocus(1)
	case "shift+tab", "up":
		m.moveTemplateFocus(-1)
	case "enter":
		if m.focus < len(m.templateInputs)-1 {
			m.moveTemplateFocus(1)
		}
	}

	m.focusTemplateInputs()
	var cmd tea.Cmd
	if m.focus >= 0 && m.focus < len(m.templateInputs) && !(m.templateEditing >= 0 && m.focus == 0) {
		m.templateInputs[m.focus], cmd = m.templateInputs[m.focus].Update(msg)
	}
	return m, cmd
}

func (m model) updateTemplatePick(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.cfg.Templates)
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
	case "up", "k":
		if m.pickCursor > 0 {
			m.pickCursor--
		}
	case "down", "j":
		if m.pickCursor < total-1 {
			m.pickCursor++
		}
	case "g", "home":
		m.pickCursor = 0
	case "G", "end":
		if total > 0 {
			m.pickCursor = total - 1
		}
	case "enter":
		if m.pickCursor >= 0 && m.pickCursor < total {
			m.startNewHost(m.cfg.Templates[m.pickCursor])
			return m, textinput.Blink
		}
	}
	return m, nil
}

func (m model) updateGroupSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.cfg.Hosts)
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
	case "up", "k":
		if m.groupHostCursor > 0 {
			m.groupHostCursor--
		}
	case "down", "j":
		if m.groupHostCursor < total-1 {
			m.groupHostCursor++
		}
	case "g", "home":
		m.groupHostCursor = 0
	case "G", "end":
		if total > 0 {
			m.groupHostCursor = total - 1
		}
	case " ", "space":
		if m.groupSel[m.groupHostCursor] {
			delete(m.groupSel, m.groupHostCursor)
		} else {
			m.groupSel[m.groupHostCursor] = true
		}
	case "a":
		if len(m.groupSel) == total {
			m.groupSel = map[int]bool{}
		} else {
			for i := 0; i < total; i++ {
				m.groupSel[i] = true
			}
		}
	case "enter":
		m.groupTarget = nil
		for i := 0; i < total; i++ {
			if m.groupSel[i] {
				m.groupTarget = append(m.groupTarget, i)
			}
		}
		if len(m.groupTarget) == 0 {
			m.msg = T("请先用 space 勾选要移动的主机", "Select hosts with space first")
			m.isErr = false
			return m, nil
		}
		m.groupPickCursor = 0
		m.mode = modeGroupPick
		m.msg = ""
	}
	return m, nil
}

func (m model) updateGroupPick(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.groupPickEntries())
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.mode = modeList
	case "up", "k":
		if m.groupPickCursor > 0 {
			m.groupPickCursor--
		}
	case "down", "j":
		if m.groupPickCursor < total-1 {
			m.groupPickCursor++
		}
	case "g", "home":
		m.groupPickCursor = 0
	case "G", "end":
		if total > 0 {
			m.groupPickCursor = total - 1
		}
	case "enter":
		m.confirmGroupPick(m.groupPickCursor)
	}
	return m, nil
}

func (m model) updateGroupNew(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.groupNewInput.Blur()
		m.mode = modeGroupPick
		return m, nil
	case "enter":
		name := strings.TrimSpace(m.groupNewInput.Value())
		if name == "" {
			m.msg = T("分组名不能为空", "Group name required")
			m.isErr = true
			return m, nil
		}
		m.applyGroupMove(name)
		return m, nil
	}
	m.groupNewInput.Focus()
	var cmd tea.Cmd
	m.groupNewInput, cmd = m.groupNewInput.Update(msg)
	return m, cmd
}

func (m *model) submitBulk() error {
	entries, err := sshconfig.ParseBulkLines(m.bulkHosts.Value())
	if err != nil {
		return err
	}
	for _, e := range entries {
		if m.cfg.HasHost(e.Alias) {
			return fmt.Errorf(T("别名 %q 已存在", "Alias %q exists"), e.Alias)
		}
	}
	shared := m.bulkSharedOptions()
	for _, e := range entries {
		m.cfg.Hosts = append(m.cfg.Hosts, e.ToHost(shared))
	}
	m.selectHost(len(m.cfg.Hosts) - 1)
	m.dirty = true
	m.mode = modeList
	m.msg = fmt.Sprintf(T("已添加 %d 台主机，按 s 保存到文件", "Added %d hosts, press 's' to save to file"), len(entries))
	m.isErr = false
	return nil
}

func (m *model) bulkSharedOptions() []sshconfig.Option {
	keys := []string{"User", "Port", "IdentityFile", "IdentitiesOnly", "ProxyJump"}
	var opts []sshconfig.Option
	for i, key := range keys {
		v := strings.TrimSpace(m.bulkInputs[i].Value())
		if key == "IdentitiesOnly" {
			v = strings.ToLower(v)
		}
		if v != "" {
			opts = append(opts, sshconfig.Option{Key: key, Value: v})
		}
	}
	return opts
}

func (m *model) save() {
	if err := m.cfg.SaveFile(m.path); err != nil {
		m.msg = T("保存失败: ", "Save failed: ") + err.Error()
		m.isErr = true
		return
	}
	m.dirty = false
	m.msg = T("已保存到 ", "Saved to ") + m.path
	m.isErr = false
}

func (m model) View() string {
	switch m.mode {
	case modeForm:
		return m.formView()
	case modeBulk:
		return m.bulkView()
	case modeTemplateForm:
		return m.templateFormView()
	case modeTemplatePick:
		return m.templatePickView()
	case modeGroupSelect:
		return m.groupSelectView()
	case modeGroupPick:
		return m.groupPickView()
	case modeGroupNew:
		return m.groupNewView()
	case modeConfirmDelete:
		base := m.listView()
		if index, ok := m.selectedHost(); ok {
			return base + "\n\n" + errStyle.Render(fmt.Sprintf(T("确定删除 %q ? 再按 d 或 y 确认，其他键取消", "Delete %q? Press d or y again to confirm, other key cancels"), m.cfg.Hosts[index].Name))
		}
		return base
	case modeConfirmDeleteTemplate:
		base := m.listView()
		if index, ok := m.selectedTemplate(); ok {
			return base + "\n\n" + errStyle.Render(fmt.Sprintf(T("确定删除模板 %q ? 再按 d 或 y 确认，其他键取消", "Delete template %q? Press d or y again to confirm, other key cancels"), m.cfg.Templates[index].Name))
		}
		return base
	case modeConfirmQuit:
		return m.listView() + "\n\n" + errStyle.Render(T("有未保存的修改，确定退出 ? (y/n)", "Unsaved changes, quit anyway? (y/n)"))
	default:
		return m.listView()
	}
}

func (m model) listView() string {
	var b strings.Builder
	title := "SSH Config"
	if m.dirty {
		title += " *"
	}
	b.WriteString(titleStyle.Render(title))
	b.WriteString(dimStyle.Render("  " + m.path))
	b.WriteString("\n\n")

	if m.totalItems() == 0 {
		b.WriteString(dimStyle.Render(T("暂无条目，按 'a' 新增主机，按 'n' 新建模板。", "No entries yet, press 'a' to add host, 'n' for template.")))
		b.WriteString("\n")
	}

	rows := m.listRows()
	visible := m.height - 8
	if visible < 3 {
		visible = 3
	}
	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}
	end := start + visible
	if end > len(rows) {
		end = len(rows)
	}
	for i := start; i < end; i++ {
		row := rows[i]
		switch {
		case row.kind == rowSection:
			b.WriteString(catStyle.Render(row.name))
		case row.kind == rowGroup:
			arrow := "▾"
			if row.collapsed {
				arrow = "▸"
			}
			text := fmt.Sprintf("%s %s (%d)", arrow, row.name, row.count)
			if i == m.cursor {
				b.WriteString(selectedStyle.Render("› " + text))
			} else {
				b.WriteString("  ")
				b.WriteString(catStyle.Render(text))
			}
		case i == m.cursor && row.kind == rowTemplate:
			b.WriteString(selectedStyle.Render(fmt.Sprintf("› ◆ %-20s %s", row.name, row.detail)))
		case i == m.cursor:
			b.WriteString(selectedStyle.Render(fmt.Sprintf("› ● %-20s %s", row.name, row.detail)))
		case row.kind == rowTemplate:
			b.WriteString(fmt.Sprintf("  %s %-20s %s", catStyle.Render("◆"), row.name, dimStyle.Render(row.detail)))
		default:
			b.WriteString(fmt.Sprintf("  ● %-20s %s", row.name, dimStyle.Render(row.detail)))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.msg != "" {
		if m.isErr {
			b.WriteString(errStyle.Render(m.msg))
		} else {
			b.WriteString(okStyle.Render(m.msg))
		}
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("a 新增 · n 新建模板 · t 模板主机 · T 存为模板 · A 批量 · c 复制 · m 移动分组", "a add · n new template · t from template · T as template · A bulk · c copy · m move group")))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render(T("↑/↓ 选择 · space/z 折叠或展开分组 · enter/e 编辑 · 连按 d 删除 · s 保存 · q 退出", "↑/↓ select · space/z toggle group · enter/e edit · dd delete · s save · q quit")))
	return b.String()
}

func (m model) groupSelectView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(T("移动主机到分组", "Move hosts to group")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf(T("已选 %d / %d 台，space 勾选或取消，选好后按 enter 选择目标分组。", "%d / %d selected, space to toggle, enter to pick target group."), len(m.groupSel), len(m.cfg.Hosts))))
	b.WriteString("\n\n")

	total := len(m.cfg.Hosts)
	visible := m.height - 10
	if visible < 3 {
		visible = 3
	}
	start := 0
	if m.groupHostCursor >= visible {
		start = m.groupHostCursor - visible + 1
	}
	end := start + visible
	if end > total {
		end = total
	}
	for i := start; i < end; i++ {
		mark := "[ ]"
		if m.groupSel[i] {
			mark = "[x]"
		}
		line := fmt.Sprintf("%s ● %-20s %s", mark, m.cfg.Hosts[i].Name, hostDetail(m.cfg.Hosts[i]))
		if i == m.groupHostCursor {
			b.WriteString(selectedStyle.Render("› " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.msg != "" {
		if m.isErr {
			b.WriteString(errStyle.Render(m.msg))
		} else {
			b.WriteString(okStyle.Render(m.msg))
		}
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("↑/↓ 选择 · space 勾选 · a 全选/清空 · enter 下一步 · esc 取消", "↑/↓ select · space toggle · a all/none · enter next · esc cancel")))
	return b.String()
}

func (m model) groupPickView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(T("移动到分组", "Move to group")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf(T("将已选 %d 台主机移动到所选分组。", "Move %d selected hosts to the chosen group."), len(m.groupTarget))))
	b.WriteString("\n\n")

	entries := m.groupPickEntries()
	visible := m.height - 10
	if visible < 3 {
		visible = 3
	}
	start := 0
	if m.groupPickCursor >= visible {
		start = m.groupPickCursor - visible + 1
	}
	end := start + visible
	if end > len(entries) {
		end = len(entries)
	}
	for i := start; i < end; i++ {
		text := entries[i]
		if text == sshconfig.GroupUngrouped {
			text = T("未分组（移出分组）", "Ungrouped (remove)")
		}
		if i == m.groupPickCursor {
			b.WriteString(selectedStyle.Render("› " + text))
		} else {
			b.WriteString("  ")
			if text == groupNewEntry {
				b.WriteString(okStyle.Render(text))
			} else {
				b.WriteString(catStyle.Render(text))
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.msg != "" && m.isErr {
		b.WriteString(errStyle.Render(m.msg))
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("↑/↓ 选择 · enter 确认 · esc 取消", "↑/↓ select · enter confirm · esc cancel")))
	return b.String()
}

func (m model) groupNewView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(T("新建分组", "New group")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf(T("为已选 %d 台主机创建新分组；与现有分组同名会并入该分组。", "Create a new group for %d selected hosts; same name merges into it."), len(m.groupTarget))))
	b.WriteString("\n\n")
	b.WriteString(labelStyle.Render(T("分组名", "Group name")))
	b.WriteString(m.groupNewInput.View())
	b.WriteString("\n\n")
	if m.msg != "" && m.isErr {
		b.WriteString(errStyle.Render(m.msg))
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("enter 确认 · esc 返回", "enter confirm · esc back")))
	return b.String()
}

func templateDetail(t *sshconfig.Template) string {
	detail := ""
	if t.User != "" {
		detail = t.User
	}
	if t.Port != "" {
		if detail != "" {
			detail += ":"
		}
		detail += t.Port
	}
	if t.IdentityFile != "" {
		if detail != "" {
			detail += "  "
		}
		detail += t.IdentityFile
	}
	return detail
}

func (m model) templatePickView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(T("从模板创建主机", "New host from template")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render(T("选择模板后进入编辑界面，User/Port/IdentityFile 自动带入。", "Pick a template to edit; User/Port/IdentityFile pre-filled.")))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(T("只需填写 HostName（IP 或主机名），别名留空会自动使用 HostName。", "Only HostName (IP or host) is required; empty alias uses HostName.")))
	b.WriteString("\n\n")

	rows := make([]string, 0, len(m.cfg.Templates))
	for _, t := range m.cfg.Templates {
		rows = append(rows, fmt.Sprintf("◆ %-20s %s", t.Name, templateDetail(t)))
	}
	if len(rows) == 0 {
		b.WriteString(dimStyle.Render(T("暂无模板，按 n 新建模板。", "No templates yet, press 'n' to create.")))
		b.WriteString("\n")
	}
	visible := m.height - 10
	if visible < 1 {
		visible = 1
	}
	offset := 0
	if m.pickCursor >= visible {
		offset = m.pickCursor - visible + 1
	}
	end := offset + visible
	if end > len(rows) {
		end = len(rows)
	}
	for i := offset; i < end; i++ {
		if i == m.pickCursor {
			b.WriteString(selectedStyle.Render("› " + rows[i]))
		} else {
			b.WriteString("  ")
			b.WriteString(catStyle.Render("◆"))
			b.WriteString(strings.TrimPrefix(rows[i], "◆"))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render(T("↑/↓ 选择 · enter 使用 · esc 取消", "↑/↓ select · enter use · esc cancel")))
	return b.String()
}

func (m model) templateFormView() string {
	var b strings.Builder
	action := T("新增模板", "New template")
	if m.templateEditing >= 0 {
		action = T("编辑模板: ", "Edit template: ") + m.cfg.Templates[m.templateEditing].Name
	}
	b.WriteString(titleStyle.Render(action))
	b.WriteString("\n\n")

	for i, in := range m.templateInputs {
		label := labelStyle
		if i == m.focus {
			label = focusedLabel
		}
		b.WriteString(label.Render(m.templateLabels[i]))
		if i == 0 && m.templateEditing >= 0 {
			b.WriteString(dimStyle.Render(in.Value()))
		} else {
			b.WriteString(in.View())
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.msg != "" && m.isErr {
		b.WriteString(errStyle.Render(m.msg))
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("tab/shift+tab 切换 · ctrl+s 确认 · esc 取消", "tab/shift+tab switch · ctrl+s save · esc cancel")))
	return b.String()
}

func (m model) formView() string {
	var b strings.Builder
	action := T("新增主机", "New host")
	if m.editing != nil {
		action = T("编辑主机: ", "Edit host: ") + m.editing.Name
	}
	b.WriteString(titleStyle.Render(action))
	b.WriteString("\n\n")

	for i, in := range m.inputs {
		label := labelStyle
		if i == m.focus {
			label = focusedLabel
		}
		b.WriteString(label.Render(m.labels[i]))
		b.WriteString(in.View())
		b.WriteString("\n")
	}

	label := labelStyle
	if m.focus >= len(m.inputs) {
		label = focusedLabel
	}
	b.WriteString("\n")
	b.WriteString(label.Render(T("其他选项", "Other options")))
	b.WriteString("\n")
	b.WriteString(m.extra.View())
	b.WriteString("\n")
	if m.msg != "" {
		if m.isErr {
			b.WriteString(errStyle.Render(m.msg))
		} else {
			b.WriteString(okStyle.Render(m.msg))
		}
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("tab/shift+tab 切换 · ←/→ 选分组/跳板机/开关 · ctrl+s 确认 · esc 取消", "tab/shift+tab move · ←/→ pick group/jump/toggle · ctrl+s save · esc cancel")))
	return b.String()
}

func (m model) bulkView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(T("批量新增主机", "Bulk add hosts")))
	b.WriteString("\n\n")
	b.WriteString(dimStyle.Render(T("公共选项应用到每一台；主机行可覆盖 User / Port。", "Shared options apply to all; host lines can override User / Port.")))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(T("每行格式：别名 [主机 [用户 [端口]]]，仅填一项时别名与 HostName 相同。", "Each line: alias [host [user [port]]]; one value only means alias = HostName.")))
	b.WriteString("\n\n")

	for i, in := range m.bulkInputs {
		label := labelStyle
		if i == m.focus {
			label = focusedLabel
		}
		b.WriteString(label.Render(m.bulkLabels[i]))
		b.WriteString(in.View())
		b.WriteString("\n")
	}

	label := labelStyle
	if m.focus >= len(m.bulkInputs) {
		label = focusedLabel
	}
	b.WriteString("\n")
	b.WriteString(label.Render(T("主机列表", "Hosts")))
	b.WriteString("\n")
	b.WriteString(m.bulkHosts.View())
	b.WriteString("\n")
	if m.msg != "" && m.isErr {
		b.WriteString(errStyle.Render(m.msg))
		b.WriteString("\n")
	}
	b.WriteString(helpStyle.Render(T("tab/shift+tab 切换 · ←/→ 选跳板机/开关 · ctrl+s 确认 · esc 取消", "tab/shift+tab move · ←/→ pick jump/toggle · ctrl+s save · esc cancel")))
	return b.String()
}
