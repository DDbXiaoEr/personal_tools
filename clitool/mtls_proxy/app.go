package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"mtlsproxy/internal/mtls"
)

type uiMode int

const (
	modeList uiMode = iota
	modeForm
	modeConfirm
	modeFilePick
)

const (
	actionPickCert = "pick-cert"
	actionPickKey  = "pick-key"
	actionPickCA   = "pick-ca"
)

type pendingKind int

const (
	pendingNone pendingKind = iota
	pendingDelete
	pendingQuit
)

const (
	fwName = iota
	fwMode
	fwListen
	fwTarget
	fwCert
	fwKey
	fwCA
	fwSNI
	fwALPN
	fwTimeout
	fwInsecure
)

type model struct {
	ctl      *mtls.Control
	forwards []mtls.ForwardStatus

	mode    uiMode
	pending pendingKind
	cursor  int
	form    form
	editID  string

	filePicker filepicker.Model
	pickTarget int

	status   string
	isErr    bool
	showHelp bool

	width  int
	height int
}

type tickMsg time.Time

func newModel(ctl *mtls.Control) model {
	m := model{
		ctl:    ctl,
		width:  100,
		height: 30,
	}
	m.filePicker = newFilePicker()
	m.refresh()
	return m
}

func newFilePicker() filepicker.Model {
	fp := filepicker.New()
	if dir := defaultPickDir(); dir != "" {
		fp.CurrentDirectory = dir
	}
	fp.ShowHidden = true
	fp.FileAllowed = true
	fp.DirAllowed = false
	fp.AutoHeight = false
	fp.SetHeight(20)
	return fp
}

func (m *model) setOK(msg string)  { m.status, m.isErr = msg, false }
func (m *model) setErr(msg string) { m.status, m.isErr = msg, true }

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tickCmd())
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		h := m.height - 8
		if h < 5 {
			h = 5
		}
		m.filePicker.SetHeight(h)
		return m, nil
	case tickMsg:
		m.refresh()
		return m, tickCmd()
	case tea.KeyMsg:
		switch m.mode {
		case modeForm:
			return m.updateForm(msg)
		case modeConfirm:
			return m.updateConfirm(msg)
		case modeFilePick:
			return m.updateFilePick(msg)
		default:
			return m.updateList(msg)
		}
	default:
		if m.mode == modeFilePick {
			return m.updateFilePick(msg)
		}
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m.requestQuit()
	case "?":
		m.showHelp = !m.showHelp
	case "r":
		m.refresh()
		m.setOK(T("已刷新", "refreshed"))
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		if n := len(m.forwards); n > 0 {
			m.cursor = n - 1
		}
	case "a":
		cmd := m.startAdd()
		return m, cmd
	case "e", "enter":
		cmd := m.startEdit()
		return m, cmd
	case " ":
		m.toggleCurrent()
	case "d", "delete", "backspace":
		if len(m.forwards) > 0 {
			m.pending = pendingDelete
			m.mode = modeConfirm
		}
	}
	return m, nil
}

func (m model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if fld := m.form.focused(); fld != nil && fld.kind == kindButton {
		switch msg.String() {
		case "enter", " ":
			return m.activateAction(fld.action)
		}
	}
	switch msg.String() {
	case "ctrl+c":
		return m.requestQuit()
	case "esc":
		m.mode = modeList
		m.editID = ""
		m.status = ""
		return m, nil
	case "ctrl+o":
		if target, ok := pathFieldForPick(m.form.focusedIndex()); ok {
			return m.openFilePick(target)
		}
		m.setErr(T("请先把光标移到证书/私钥/CA 路径字段", "focus a cert/key/CA path field first"))
		return m, nil
	case "tab":
		cmd := m.form.next()
		return m, cmd
	case "shift+tab":
		cmd := m.form.prev()
		return m, cmd
	case "up":
		if moved, cmd := m.form.moveUp(); moved {
			return m, cmd
		}
	case "down":
		if moved, cmd := m.form.moveDown(); moved {
			return m, cmd
		}
	case "ctrl+s":
		editing := m.editID != ""
		wasRunning := false
		if editing {
			if fw := m.currentForward(); fw != nil {
				wasRunning = fw.Running
			}
		}
		if err := m.submitForward(); err != nil {
			m.setErr(err.Error())
			return m, nil
		}
		m.editID = ""
		m.mode = modeList
		if !editing {
			m.setOK(T("已添加配置，按空格启动", "added, press space to start"))
		} else if wasRunning {
			m.setOK(T("已更新配置并停止，按空格重新启动", "updated and stopped, press space to restart"))
		} else {
			m.setOK(T("已更新配置，按空格启动", "updated, press space to start"))
		}
		return m, nil
	}
	cmd := m.form.updateFocused(msg)
	return m, cmd
}

func pathFieldForPick(idx int) (int, bool) {
	switch idx {
	case fwCert, fwKey, fwCA:
		return idx, true
	}
	return 0, false
}

func (m model) activateAction(action string) (tea.Model, tea.Cmd) {
	switch action {
	case actionPickCert:
		return m.openFilePick(fwCert)
	case actionPickKey:
		return m.openFilePick(fwKey)
	case actionPickCA:
		return m.openFilePick(fwCA)
	}
	return m, nil
}

func (m model) openFilePick(target int) (tea.Model, tea.Cmd) {
	m.pickTarget = target
	m.mode = modeFilePick
	m.status = ""
	m.isErr = false
	dir := m.pickStartDir(target)
	if dir == "" {
		dir = defaultPickDir()
	}
	if dir != "" {
		m.filePicker.CurrentDirectory = dir
	}
	return m, m.filePicker.Init()
}

// defaultPickDir 返回程序启动时的工作目录，作为文件选择器的默认目录。
func defaultPickDir() string {
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return wd
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}

func (m model) pickStartDir(target int) string {
	if target >= 0 && target < len(m.form.fields) {
		if v := m.form.fields[target].text(); v != "" {
			if st, err := os.Stat(v); err == nil {
				if st.IsDir() {
					return v
				}
				return filepath.Dir(v)
			}
			if dir := filepath.Dir(v); dir != "" && dir != "." {
				if st, err := os.Stat(dir); err == nil && st.IsDir() {
					return dir
				}
			}
		}
	}
	return ""
}

func (m model) updateFilePick(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "esc":
			m.mode = modeForm
			return m, nil
		case "ctrl+c":
			return m.requestQuit()
		}
	}
	var cmd tea.Cmd
	m.filePicker, cmd = m.filePicker.Update(msg)
	if didSelect, path := m.filePicker.DidSelectFile(msg); didSelect {
		m.applyPickedFile(path)
		m.mode = modeForm
		if m.pickTarget >= 0 && m.pickTarget < len(m.form.fields) {
			m.form.focus = m.pickTarget
		}
		return m, m.form.applyFocus()
	}
	return m, cmd
}

func (m *model) applyPickedFile(path string) {
	if m.pickTarget < 0 || m.pickTarget >= len(m.form.fields) {
		return
	}
	m.form.fields[m.pickTarget].setText(path)
}

func (m model) filePickView() string {
	header := titleStyle.Render(pickTitle(m.pickTarget))
	dir := dimStyle.Render(m.filePicker.CurrentDirectory)
	return header + "\n" + dir + "\n\n" + m.filePicker.View() + "\n" +
		helpStyle.Render(T("↑↓ 移动 · enter 进入目录/选择文件 · ←/backspace 上级目录 · esc 取消", "↑↓ move · enter open dir/select file · ←/backspace up · esc cancel"))
}

func pickTitle(target int) string {
	switch target {
	case fwCert:
		return T("选择客户端证书", "Select client cert")
	case fwKey:
		return T("选择客户端私钥", "Select client key")
	case fwCA:
		return T("选择 CA 证书", "Select CA cert")
	}
	return T("选择证书文件", "Select certificate file")
}

func (m model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	kind := m.pending
	m.pending = pendingNone
	if msg.String() == "y" || msg.String() == "Y" {
		switch kind {
		case pendingDelete:
			m.deleteCurrent()
		case pendingQuit:
			m.ctl.Close()
			return m, tea.Quit
		}
	}
	m.mode = modeList
	return m, nil
}

func (m model) requestQuit() (tea.Model, tea.Cmd) {
	if m.runningCount() > 0 {
		m.pending = pendingQuit
		m.mode = modeConfirm
		return m, nil
	}
	m.ctl.Close()
	return m, tea.Quit
}

func (m *model) startAdd() tea.Cmd {
	m.form = forwardForm()
	m.editID = ""
	m.mode = modeForm
	m.status = ""
	m.isErr = false
	return m.form.focusFirst()
}

func (m *model) startEdit() tea.Cmd {
	fw := m.currentForward()
	if fw == nil {
		return nil
	}
	m.form = forwardFormFromStatus(*fw)
	m.editID = fw.ID
	m.mode = modeForm
	m.status = ""
	m.isErr = false
	return m.form.focusFirst()
}

func forwardFormFromStatus(fw mtls.ForwardStatus) form {
	f := forwardForm()
	f.title = T("编辑转发配置: ", "Edit forward: ") + forwardName(fw)
	f.fields[fwName].setText(fw.Name)
	if fw.Mode == "tcp" {
		f.fields[fwMode].choice = 1
	}
	f.fields[fwListen].setText(fw.Listen)
	f.fields[fwTarget].setText(fw.Target)
	f.fields[fwCert].setText(fw.CertPath)
	f.fields[fwKey].setText(fw.KeyPath)
	f.fields[fwCA].setText(fw.CAPath)
	f.fields[fwSNI].setText(fw.SNI)
	f.fields[fwALPN].setText(fw.ALPN)
	timeout := fw.TimeoutSeconds
	if timeout <= 0 {
		timeout = 10
	}
	f.fields[fwTimeout].setText(strconv.Itoa(timeout))
	f.fields[fwInsecure].boolean = fw.Insecure
	return f
}

func forwardForm() form {
	name := newText(T("名称", "Name"), T("测试环境 API", "e.g. staging API"))
	mode := newChoice(T("模式", "Mode"), []string{T("HTTP 反向代理", "HTTP reverse proxy"), T("TCP 隧道", "TCP tunnel")}, 0)
	listen := newText(T("监听地址", "Listen"), "127.0.0.1:8000")
	target := newText(T("目标地址", "Target"), "https://api.example.com:8443")
	cert := newText(T("证书路径", "Cert path"), "/path/client.crt")
	key := newText(T("私钥路径", "Key path"), T("留空则与证书相同", "empty = same as cert"))
	ca := newText(T("CA 路径", "CA path"), "/path/ca.crt")
	sni := newText(T("SNI 覆盖", "SNI override"), T("默认取目标主机名", "defaults to target host"))
	alpn := newText("ALPN", T("gRPC 用 h2", "h2 for gRPC"))
	timeout := newText(T("超时（秒）", "Timeout (s)"), "10")
	timeout.setText("10")
	insecure := newBool(T("跳过校验", "Skip verify"), false)

	f := form{title: T("新增转发配置", "Add forward")}
	f.add(name, mode, listen, target, cert, key, ca, sni, alpn, timeout, insecure,
		newButton(T("选择证书文件…", "Pick cert file…"), actionPickCert),
		newButton(T("选择私钥文件…", "Pick key file…"), actionPickKey),
		newButton(T("选择 CA 文件…", "Pick CA file…"), actionPickCA),
	)
	return f
}

func (m *model) submitForward() error {
	req, err := m.formRequest()
	if err != nil {
		return err
	}
	var fw mtls.ForwardStatus
	if m.editID != "" {
		fw, err = m.ctl.Update(m.editID, req)
	} else {
		fw, err = m.ctl.Add(req)
	}
	if err != nil {
		return err
	}
	m.refresh()
	for i, item := range m.forwards {
		if item.ID == fw.ID {
			m.cursor = i
			break
		}
	}
	return nil
}

func (m model) formRequest() (mtls.ForwardRequest, error) {
	fields := m.form.fields
	if len(fields) <= fwInsecure {
		return mtls.ForwardRequest{}, fmt.Errorf("%s", T("表单字段不完整", "form fields incomplete"))
	}
	listen := fields[fwListen].text()
	if listen == "" {
		return mtls.ForwardRequest{}, fmt.Errorf("%s", T("请填写监听地址", "listen address is required"))
	}
	target := fields[fwTarget].text()
	if target == "" {
		return mtls.ForwardRequest{}, fmt.Errorf("%s", T("请填写目标地址", "target address is required"))
	}
	timeout := 10
	if v := fields[fwTimeout].text(); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return mtls.ForwardRequest{}, fmt.Errorf("%s", T("超时必须是正整数秒", "timeout must be a positive integer of seconds"))
		}
		timeout = n
	}
	mode := "http"
	if fields[fwMode].choice == 1 {
		mode = "tcp"
	}
	return mtls.ForwardRequest{
		Name:           fields[fwName].text(),
		Mode:           mode,
		Listen:         listen,
		Target:         target,
		CertPath:       fields[fwCert].text(),
		KeyPath:        fields[fwKey].text(),
		CAPath:         fields[fwCA].text(),
		SNI:            fields[fwSNI].text(),
		ALPN:           fields[fwALPN].text(),
		TimeoutSeconds: timeout,
		Insecure:       fields[fwInsecure].boolean,
	}, nil
}

func (m *model) toggleCurrent() {
	fw := m.currentForward()
	if fw == nil {
		return
	}
	name := forwardName(*fw)
	if fw.Running {
		if _, err := m.ctl.StopForward(fw.ID); err != nil {
			m.setErr(T("停止失败: ", "stop failed: ") + err.Error())
			return
		}
		m.setOK(T("已停止 ", "stopped ") + name)
	} else {
		st, err := m.ctl.StartForward(fw.ID)
		if err != nil {
			m.setErr(T("启动失败: ", "start failed: ") + err.Error())
			return
		}
		listen := st.ActualListen
		if listen == "" {
			listen = st.Listen
		}
		m.setOK(T("已启动 ", "started ") + name + T("，监听 ", ", listen ") + listen)
	}
	m.refresh()
}

func (m *model) deleteCurrent() {
	fw := m.currentForward()
	if fw == nil {
		return
	}
	name := forwardName(*fw)
	if err := m.ctl.DeleteForward(fw.ID); err != nil {
		m.setErr(T("删除失败: ", "delete failed: ") + err.Error())
		return
	}
	m.refresh()
	m.setOK(T("已删除 ", "deleted ") + name)
}

func (m *model) refresh() {
	m.forwards = m.ctl.Status().Forwards
	m.clampCursor()
}

func (m *model) clampCursor() {
	n := len(m.forwards)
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
	n := len(m.forwards)
	if n == 0 {
		m.cursor = 0
		return
	}
	m.cursor += delta
	m.clampCursor()
}

func (m model) currentForward() *mtls.ForwardStatus {
	if m.cursor < 0 || m.cursor >= len(m.forwards) {
		return nil
	}
	fw := m.forwards[m.cursor]
	return &fw
}

func (m model) runningCount() int {
	n := 0
	for _, fw := range m.forwards {
		if fw.Running {
			n++
		}
	}
	return n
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
		return fitHeight(out, m.height)
	case modeConfirm:
		return m.listViewWith(errStyle.Render(m.confirmText() + " (y/n)"))
	case modeFilePick:
		return fitHeight(m.filePickView(), m.height)
	default:
		return m.listView()
	}
}

// fitHeight 防止内容比终端高：超高的行会被 bubbletea 从顶部截掉，界面看起来像被顶乱。
func fitHeight(s string, height int) string {
	if height <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= height {
		return s
	}
	return strings.Join(lines[:height], "\n")
}

func (m model) confirmText() string {
	switch m.pending {
	case pendingDelete:
		if fw := m.currentForward(); fw != nil {
			return fmt.Sprintf(T("确定删除 %q ?", `Delete %q?`), forwardName(*fw))
		}
		return T("确定删除该项 ?", "Delete this item?")
	case pendingQuit:
		return T("有正在运行的转发，确定退出并停止 ?", "Forwards are running, quit and stop them?")
	}
	return T("确定 ?", "Confirm?")
}

func (m model) listView() string {
	return m.listViewWith("")
}

func (m model) listViewWith(extra string) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("mtlsproxy"))
	b.WriteString("  ")
	b.WriteString(dimStyle.Render(T("TUI 控制台 · 多路转发 · 客户端证书代持", "TUI console · multi-forward · client cert proxy")))
	b.WriteString("\n\n")
	b.WriteString(m.bodyView())
	b.WriteString("\n")
	if detail := m.detailView(); detail != "" {
		b.WriteString(detail)
		b.WriteString("\n")
	}
	if m.status != "" {
		if m.isErr {
			b.WriteString(errStyle.Render(m.status))
		} else {
			b.WriteString(okStyle.Render(m.status))
		}
		b.WriteString("\n")
	}
	content := strings.TrimRight(b.String(), "\n")
	if extra != "" {
		content += "\n\n" + extra
	}
	footer := helpStyle.Render(m.helpLine())
	if m.showHelp {
		footer += "\n\n" + m.helpView()
	}
	return fitHeight(pinBottom(content, footer, m.height), m.height)
}

func pinBottom(content, footer string, height int) string {
	pad := height - lipgloss.Height(content) - lipgloss.Height(footer)
	if pad < 0 {
		pad = 0
	}
	return content + "\n" + strings.Repeat("\n", pad) + footer
}

func (m model) bodyView() string {
	if len(m.forwards) == 0 {
		return dimStyle.Render(T("暂无转发配置，按 'a' 新增。", "No forwards yet, press 'a' to add.")) + "\n"
	}
	names := make([]string, 0, len(m.forwards))
	for _, fw := range m.forwards {
		names = append(names, forwardName(fw))
	}
	nameWidth := nameColWidth(names, m.width)
	start, end := window(len(m.forwards), m.cursor, m.listRows())
	var b strings.Builder
	for i := start; i < end; i++ {
		fw := m.forwards[i]
		mark := "[off]"
		markStyle := dimStyle
		if fw.Running {
			mark = "[on ]"
			markStyle = okStyle
		}
		if fw.Error != "" {
			markStyle = errStyle
		}
		mode := "HTTP"
		if fw.Mode == "tcp" {
			mode = "TCP"
		}
		listen := fw.Listen
		if fw.Running && fw.ActualListen != "" {
			listen = fw.ActualListen
		}
		detail := listen + " → " + fw.Target
		if fw.Running {
			detail += "  ·  " + fmtUptime(fw.UptimeSeconds)
		}
		if fw.Error != "" {
			detail += "  ⚠"
		}
		name := padName(forwardName(fw), nameWidth)
		if i == m.cursor {
			plain := mark + " " + name + "  " + fmt.Sprintf("%-4s", mode) + "  " + detail
			b.WriteString(selectedStyle.Render("› " + truncate(plain, m.width-2)))
		} else {
			rest := fmt.Sprintf("%-4s", mode) + "  " + detail
			b.WriteString("  ")
			b.WriteString(markStyle.Render(mark))
			b.WriteString(" ")
			b.WriteString(name)
			b.WriteString("  ")
			b.WriteString(dimStyle.Render(truncate(rest, m.columnRest(nameWidth))))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m model) columnRest(nameWidth int) int {
	w := m.width - nameWidth - 10
	if w < 12 {
		return 12
	}
	return w
}

func (m model) detailView() string {
	fw := m.currentForward()
	if fw == nil {
		return ""
	}
	var lines []string
	if fw.Cert != nil {
		s := T("证书：", "cert: ") + fw.Cert.Subject
		if !fw.Cert.NotAfter.IsZero() {
			s += T("（有效期至 ", " (valid until ") + fw.Cert.NotAfter.Format("2006-01-02") + T("）", ")")
		}
		if fw.Cert.Expired {
			s += T(" 已过期", " expired")
		}
		if fw.Cert.NotYetValid {
			s += T(" 尚未生效", " not yet valid")
		}
		lines = append(lines, dimStyle.Render(truncate(s, m.width)))
	}
	if fw.Error != "" {
		lines = append(lines, errStyle.Render(truncate(T("错误：", "error: ")+fw.Error, m.width)))
	}
	return strings.Join(lines, "\n")
}

func (m model) listRows() int {
	rows := m.height - 10
	if m.showHelp {
		rows -= 8
	}
	if rows < 3 {
		rows = 3
	}
	return rows
}

func (m model) helpLine() string {
	return T("a 新增 · enter/e 编辑 · space 启停 · d 删除 · r 刷新 · ? 帮助 · q 退出", "a add · enter/e edit · space on/off · d delete · r refresh · ? help · q quit")
}

func (m model) helpView() string {
	lines := []string{
		T("提示：", "Tips:"),
		T("  · 控制台在内存中维护多条转发，退出后配置清空。", "  · Forwards live in memory and are cleared on quit."),
		T("  · 新增后按空格启动；运行中编辑会先停止，保存后需再次按空格启动。", "  · Press space to start; editing a running forward stops it, press space again after saving."),
		T("  · 删除运行中的转发会先停止它。", "  · Deleting a running forward stops it first."),
		T("  · 证书/私钥/CA 可聚焦字段按 ctrl+o 或用表单底部按钮选择文件。", "  · Focus a cert/key/CA field and press ctrl+o, or use the buttons at the form bottom."),
		T("  · HTTP 模式浏览器访问监听地址；TCP 模式客户端连明文端口，gRPC 加 ALPN=h2。", "  · HTTP: open the listen address in a browser; TCP: clients connect in plaintext, gRPC needs ALPN=h2."),
		T("  · 监听地址冲突会在启动时报错；端口 0 表示随机端口。", "  · Listen address conflicts fail at start; port 0 picks a random port."),
	}
	if path := mtls.DefaultLogPath(); path != "" {
		lines = append(lines, T("  · 运行日志写入下面的文件，不打印到界面：", "  · Run logs go to this file, not printed on screen:"), "    "+path)
	}
	for i, line := range lines {
		lines[i] = truncate(line, m.width)
	}
	return dimStyle.Render(strings.Join(lines, "\n"))
}

func forwardName(fw mtls.ForwardStatus) string {
	if fw.Name != "" {
		return fw.Name
	}
	return fw.ID
}

func fmtUptime(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf(T("%d 小时 %d 分", "%dh %dm"), h, m)
	}
	if m > 0 {
		return fmt.Sprintf(T("%d 分 %d 秒", "%dm %ds"), m, s)
	}
	return fmt.Sprintf(T("%d 秒", "%ds"), s)
}

func window(n, cursor, rows int) (int, int) {
	if n == 0 {
		return 0, 0
	}
	if rows < 1 {
		rows = 1
	}
	if cursor < 0 {
		cursor = 0
	}
	start := 0
	if cursor >= rows {
		start = cursor - rows + 1
	}
	end := start + rows
	if end > n {
		end = n
	}
	return start, end
}

func nameColWidth(names []string, total int) int {
	w := 10
	for _, n := range names {
		if c := lipgloss.Width(n); c > w {
			w = c
		}
	}
	if w > 20 {
		w = 20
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
	s = truncate(s, width)
	if w := lipgloss.Width(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > width {
		r = r[:len(r)-1]
	}
	return string(r)
}
