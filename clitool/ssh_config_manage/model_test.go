package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"sshconfig-manage/internal/sshconfig"
)

func debugModel() model {
	cfg := &sshconfig.Config{
		Templates: []*sshconfig.Template{{Name: "prod", Port: "22"}},
		Hosts: []*sshconfig.Host{
			{Name: "web-1", Group: "prod"},
			{Name: "web-2", Group: "prod"},
			{Name: "db-1", Group: "数据库"},
			{Name: "lone"},
		},
	}
	m := newModel("/tmp/config", cfg)
	m.width, m.height = 120, 40
	return m
}

func hostIdxAt(m model, row int) (int, bool) {
	rows := m.listRows()
	if row < 0 || row >= len(rows) || rows[row].kind != rowHost {
		return 0, false
	}
	return rows[row].hostIdx, true
}

func TestListRowsGrouping(t *testing.T) {
	m := debugModel()
	var headers []string
	for _, r := range m.listRows() {
		if r.kind == rowGroup {
			headers = append(headers, r.name)
		}
	}
	if strings.Join(headers, ",") != "prod,数据库,未分组" {
		t.Fatalf("headers = %v", headers)
	}
	if !strings.Contains(m.listView(), "▾ prod (2)") {
		t.Fatal("missing expanded header")
	}
}

func TestToggleGroupCollapses(t *testing.T) {
	m := debugModel()
	m.moveCursor(2)
	if !m.cursorOnGroup() {
		t.Fatalf("kind = %v", m.listRows()[m.cursor].kind)
	}
	m.toggleGroup()
	if !m.collapsed["prod"] {
		t.Fatal("prod not collapsed")
	}
	out := m.listView()
	if strings.Contains(out, "web-1") || !strings.Contains(out, "▸ prod (2)") {
		t.Fatalf("collapse render broken:\n%s", out)
	}
	if !m.cursorOnGroup() {
		t.Fatal("cursor should stay on group header")
	}
	m.toggleGroup()
	if m.collapsed["prod"] {
		t.Fatal("prod not expanded")
	}
}

func TestToggleGroupFromHostRow(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	if idx, ok := hostIdxAt(m, m.cursor); !ok || idx != 0 {
		t.Fatalf("expected web-1 under cursor, got %d %v", idx, ok)
	}
	m.toggleGroup()
	if !m.collapsed["prod"] || !m.cursorOnGroup() {
		t.Fatalf("collapsed=%v onGroup=%v", m.collapsed["prod"], m.cursorOnGroup())
	}
}

func TestSelectHostExpandsGroup(t *testing.T) {
	m := debugModel()
	m.collapsed["prod"] = true
	m.selectHost(0)
	if m.collapsed["prod"] {
		t.Fatal("selectHost should expand target group")
	}
	rows := m.listRows()
	if rows[m.cursor].kind != rowHost || rows[m.cursor].hostIdx != 0 {
		t.Fatalf("cursor = %d kind = %v", m.cursor, rows[m.cursor].kind)
	}
}

func TestMoveCursorBounds(t *testing.T) {
	m := debugModel()
	for i := 0; i < 20; i++ {
		m.moveCursor(1)
	}
	if m.cursor != len(m.listRows())-1 {
		t.Fatalf("cursor = %d, last = %d", m.cursor, len(m.listRows())-1)
	}
	last := len(m.listRows()) - 1
	m.moveCursor(-1)
	if m.cursor != last-1 {
		t.Fatalf("cursor = %d", m.cursor)
	}
	m.moveCursor(-100)
	if m.cursor != last-1 {
		t.Fatalf("out of range move should be no-op, cursor = %d", m.cursor)
	}
}

func TestClampAfterHostsRemoved(t *testing.T) {
	m := debugModel()
	m.clampCursor()
	m.cfg.Hosts = nil
	m.clampCursor()
	rows := m.listRows()
	if m.cursor != firstSelectableRow(rows) || rows[m.cursor].kind != rowTemplate {
		t.Fatalf("cursor = %d", m.cursor)
	}
}

func TestDeleteSelectedHostClamps(t *testing.T) {
	m := debugModel()
	for i := 0; i < len(m.listRows())-1; i++ {
		m.moveCursor(1)
	}
	m.mode = modeConfirmDelete
	m2, _ := m.updateConfirm(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	got := m2.(model)
	if got.mode != modeList || got.cursor >= len(got.listRows()) {
		t.Fatalf("mode = %v cursor = %d", got.mode, got.cursor)
	}
	if got.listRows()[got.cursor].kind == rowSection {
		t.Fatal("cursor clamped onto section row")
	}
}

func TestBuildHostFromFormGroup(t *testing.T) {
	m := debugModel()
	m.loadHostIntoForm(nil)
	m.inputs[0].SetValue("web-9")
	m.inputs[groupInputIndex].SetValue("prod")
	h := m.buildHostFromForm()
	if h.Group != "prod" {
		t.Fatalf("group = %q", h.Group)
	}
	m.inputs[groupInputIndex].SetValue("未分组")
	if h = m.buildHostFromForm(); h.Group != "" {
		t.Fatalf("normalized group = %q", h.Group)
	}
}

func TestEditHostMovesGroup(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	if idx, ok := m.selectedHost(); !ok || idx != 0 {
		t.Fatalf("selected host = %d %v", idx, ok)
	}
	m2, _ := m.updateList(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	got := m2.(model)
	if got.mode != modeForm || got.editing == nil {
		t.Fatalf("mode = %v", got.mode)
	}
	got.inputs[groupInputIndex].SetValue("数据库")
	m3, _ := got.updateForm(tea.KeyMsg{Type: tea.KeyCtrlS})
	final := m3.(model)
	if final.mode != modeList || final.editing.Group != "数据库" {
		t.Fatalf("mode = %v group = %q", final.mode, final.editing.Group)
	}
	rows := final.listRows()
	if rows[final.cursor].kind != rowHost || rows[final.cursor].hostIdx != 0 {
		t.Fatalf("cursor = %d kind = %v", final.cursor, rows[final.cursor].kind)
	}
}
