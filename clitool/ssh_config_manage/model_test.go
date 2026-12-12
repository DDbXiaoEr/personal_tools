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

func keyRunes(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestGroupSelectPreselectsHostAndMoves(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('m'))
	got := m2.(model)
	if got.mode != modeGroupSelect || !got.groupSel[0] || len(got.groupSel) != 1 {
		t.Fatalf("mode = %v sel = %v", got.mode, got.groupSel)
	}
	m3, _ := got.updateGroupSelect(keyRunes('a'))
	got = m3.(model)
	if len(got.groupSel) != 4 {
		t.Fatalf("select all got %v", got.groupSel)
	}
	m3, _ = got.updateGroupSelect(tea.KeyMsg{Type: tea.KeyEnter})
	got = m3.(model)
	if got.mode != modeGroupPick || len(got.groupTarget) != 4 {
		t.Fatalf("mode = %v target = %v", got.mode, got.groupTarget)
	}
	entries := got.groupPickEntries()
	if entries[len(entries)-2] != groupNewEntry || entries[len(entries)-1] != sshconfig.GroupUngrouped {
		t.Fatalf("entries = %v", entries)
	}
	got.groupPickCursor = 0
	m4, _ := got.updateGroupPick(tea.KeyMsg{Type: tea.KeyEnter})
	final := m4.(model)
	if final.mode != modeList || !final.dirty {
		t.Fatalf("mode = %v dirty = %v", final.mode, final.dirty)
	}
	for _, h := range final.cfg.Hosts {
		if h.Group != "prod" {
			t.Fatalf("host %s group = %q", h.Name, h.Group)
		}
	}
	if !strings.Contains(strings.Join([]string{final.msg}, " "), "prod") {
		t.Fatalf("msg = %q", final.msg)
	}
}

func TestGroupMoveToNewGroup(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('m'))
	got := m2.(model)
	m3, _ := got.updateGroupSelect(tea.KeyMsg{Type: tea.KeyEnter})
	got = m3.(model)
	got.groupPickCursor = len(got.groupPickEntries()) - 2
	m4, _ := got.updateGroupPick(tea.KeyMsg{Type: tea.KeyEnter})
	got = m4.(model)
	if got.mode != modeGroupNew {
		t.Fatalf("mode = %v", got.mode)
	}
	got.groupNewInput.SetValue("staging")
	m5, _ := got.updateGroupNew(tea.KeyMsg{Type: tea.KeyEnter})
	final := m5.(model)
	if final.mode != modeList || final.cfg.Hosts[0].Group != "staging" || !final.dirty {
		t.Fatalf("mode = %v group = %q dirty = %v", final.mode, final.cfg.Hosts[0].Group, final.dirty)
	}
	if final.listRows()[final.cursor].kind != rowHost || final.listRows()[final.cursor].hostIdx != 0 {
		t.Fatal("cursor should stay on moved host")
	}
}

func TestGroupMoveToUngrouped(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('m'))
	got := m2.(model)
	m3, _ := got.updateGroupSelect(tea.KeyMsg{Type: tea.KeyEnter})
	got = m3.(model)
	got.groupPickCursor = len(got.groupPickEntries()) - 1
	m4, _ := got.updateGroupPick(tea.KeyMsg{Type: tea.KeyEnter})
	final := m4.(model)
	if final.mode != modeList || final.cfg.Hosts[0].Group != "" {
		t.Fatalf("mode = %v group = %q", final.mode, final.cfg.Hosts[0].Group)
	}
}

func TestGroupSelectFromGroupRowPreselectsWholeGroup(t *testing.T) {
	m := debugModel()
	m.moveCursor(1)
	if !m.cursorOnGroup() {
		t.Fatalf("kind = %v", m.listRows()[m.cursor].kind)
	}
	m2, _ := m.updateList(keyRunes('m'))
	got := m2.(model)
	if got.mode != modeGroupSelect || len(got.groupSel) != 2 || !got.groupSel[0] || !got.groupSel[1] {
		t.Fatalf("mode = %v sel = %v", got.mode, got.groupSel)
	}
	m3, _ := got.updateGroupSelect(tea.KeyMsg{Type: tea.KeyEnter})
	got = m3.(model)
	if len(got.groupTarget) != 2 {
		t.Fatalf("target = %v", got.groupTarget)
	}
}

func TestGroupSelectEmptyBlocksWithHint(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('m'))
	got := m2.(model)
	got.groupSel = map[int]bool{}
	m3, _ := got.updateGroupSelect(tea.KeyMsg{Type: tea.KeyEnter})
	got = m3.(model)
	if got.mode != modeGroupSelect || got.msg == "" {
		t.Fatalf("mode = %v msg = %q", got.mode, got.msg)
	}
	if got.groupNewView() == "" || got.groupPickView() == "" || got.groupSelectView() == "" {
		t.Fatal("views should render")
	}
}

func TestFormGroupChoiceCycle(t *testing.T) {
	m := debugModel()
	m.loadHostIntoForm(nil)
	m.focus = groupInputIndex
	right := tea.KeyMsg{Type: tea.KeyRight}
	left := tea.KeyMsg{Type: tea.KeyLeft}

	m2, _ := m.updateForm(right)
	got := m2.(model)
	if v := got.inputs[groupInputIndex].Value(); v != "prod" {
		t.Fatalf("right from empty = %q", v)
	}
	for i, want := range []string{"数据库", sshconfig.GroupUngrouped, "prod"} {
		m3, _ := got.updateForm(right)
		got = m3.(model)
		if v := got.inputs[groupInputIndex].Value(); v != want {
			t.Fatalf("right #%d = %q, want %q", i+1, v, want)
		}
	}
	m4, _ := got.updateForm(left)
	got = m4.(model)
	if v := got.inputs[groupInputIndex].Value(); v != sshconfig.GroupUngrouped {
		t.Fatalf("left = %q", v)
	}
	m5, _ := got.updateForm(left)
	got = m5.(model)
	if v := got.inputs[groupInputIndex].Value(); v != "数据库" {
		t.Fatalf("left from ungrouped = %q", v)
	}
}

func TestFormCycleThenSubmitUsesGroup(t *testing.T) {
	m := debugModel()
	m.loadHostIntoForm(nil)
	m.inputs[0].SetValue("web-9")
	m.focus = groupInputIndex
	m2, _ := m.updateForm(tea.KeyMsg{Type: tea.KeyRight})
	got := m2.(model)
	if got.inputs[groupInputIndex].Value() != "prod" {
		t.Fatalf("cycled value = %q", got.inputs[groupInputIndex].Value())
	}
	m3, _ := got.updateForm(tea.KeyMsg{Type: tea.KeyCtrlS})
	final := m3.(model)
	last := final.cfg.Hosts[len(final.cfg.Hosts)-1]
	if last.Name != "web-9" || last.Group != "prod" {
		t.Fatalf("name = %q group = %q", last.Name, last.Group)
	}
}

func TestFormIdentitiesOnlyCycle(t *testing.T) {
	m := debugModel()
	m.loadHostIntoForm(nil)
	m.focus = identitiesOnlyInputIndex
	right := tea.KeyMsg{Type: tea.KeyRight}
	left := tea.KeyMsg{Type: tea.KeyLeft}

	m2, _ := m.updateForm(right)
	got := m2.(model)
	if v := got.inputs[identitiesOnlyInputIndex].Value(); v != "yes" {
		t.Fatalf("right from empty = %q", v)
	}
	m3, _ := got.updateForm(right)
	got = m3.(model)
	if v := got.inputs[identitiesOnlyInputIndex].Value(); v != "no" {
		t.Fatalf("right #2 = %q", v)
	}
	m4, _ := got.updateForm(right)
	got = m4.(model)
	if v := got.inputs[identitiesOnlyInputIndex].Value(); v != "" {
		t.Fatalf("right #3 = %q", v)
	}
	m5, _ := got.updateForm(left)
	got = m5.(model)
	if v := got.inputs[identitiesOnlyInputIndex].Value(); v != "no" {
		t.Fatalf("left from empty = %q", v)
	}
}

func TestBuildHostFromFormIdentitiesOnly(t *testing.T) {
	m := debugModel()
	m.loadHostIntoForm(nil)
	m.inputs[0].SetValue("web-9")
	m.inputs[identitiesOnlyInputIndex].SetValue("YES")
	h := m.buildHostFromForm()
	if v := h.Get("IdentitiesOnly"); v != "yes" {
		t.Fatalf("IdentitiesOnly = %q", v)
	}
	m.inputs[identitiesOnlyInputIndex].SetValue("")
	if h = m.buildHostFromForm(); h.Get("IdentitiesOnly") != "" {
		t.Fatalf("empty IdentitiesOnly = %q", h.Get("IdentitiesOnly"))
	}
}

func TestFormProxyJumpCycleSkipsSelf(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('e'))
	got := m2.(model)
	if got.editing == nil || got.editing.Name != "web-1" {
		t.Fatalf("editing = %v", got.editing)
	}
	got.focus = proxyJumpInputIndex
	right := tea.KeyMsg{Type: tea.KeyRight}

	m3, _ := got.updateForm(right)
	final := m3.(model)
	if v := final.inputs[proxyJumpInputIndex].Value(); v != "web-2" {
		t.Fatalf("right from empty = %q, want web-2", v)
	}
	for i, want := range []string{"db-1", "lone", "web-2"} {
		m4, _ := final.updateForm(right)
		final = m4.(model)
		if v := final.inputs[proxyJumpInputIndex].Value(); v != want {
			t.Fatalf("right #%d = %q, want %q", i+1, v, want)
		}
	}
}

func TestFormProxyJumpSelfRejected(t *testing.T) {
	m := debugModel()
	m.moveCursor(3)
	m2, _ := m.updateList(keyRunes('e'))
	got := m2.(model)
	got.inputs[proxyJumpInputIndex].SetValue("web-1")
	m3, _ := got.updateForm(tea.KeyMsg{Type: tea.KeyCtrlS})
	final := m3.(model)
	if final.mode != modeForm || !final.isErr || final.msg == "" {
		t.Fatalf("mode = %v isErr = %v msg = %q", final.mode, final.isErr, final.msg)
	}
	if final.cfg.Hosts[0].Get("ProxyJump") != "" {
		t.Fatal("self ProxyJump should not be applied")
	}
}

func TestBulkSharedIdentitiesOnly(t *testing.T) {
	m := debugModel()
	m.mode = modeBulk
	m.loadBulkForm()
	m.bulkInputs[bulkIdentitiesOnlyInputIndex].SetValue("yes")
	m.bulkHosts.SetValue("n1 10.0.0.1\nn2 10.0.0.2")
	if err := m.submitBulk(); err != nil {
		t.Fatalf("submitBulk = %v", err)
	}
	for _, h := range m.cfg.Hosts[len(m.cfg.Hosts)-2:] {
		if v := h.Get("IdentitiesOnly"); v != "yes" {
			t.Fatalf("%s IdentitiesOnly = %q", h.Name, v)
		}
	}
}
