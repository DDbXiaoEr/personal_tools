package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"hosts-manage/internal/hosts"
)

func key(s string) tea.KeyMsg {
	switch s {
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestToggleGroupAndSave(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "hosts.json")
	hostsPath := filepath.Join(dir, "hosts")
	if err := os.WriteFile(hostsPath, []byte("127.0.0.1 localhost\n"), 0644); err != nil {
		t.Fatal(err)
	}
	store := &hosts.Store{
		ConfigPath: cfg,
		HostsPath:  hostsPath,
		Groups:     []*hosts.Group{{Name: "local", Enabled: true}},
		Entries:    []*hosts.Entry{{Group: "local", IP: "127.0.0.1", Host: "foo.local"}},
	}
	m := newModel(store)
	updated, _ := m.Update(key(" "))
	mm := updated.(model)
	if !mm.dirty || mm.store.Groups[0].Enabled {
		t.Fatalf("toggle failed: dirty=%v enabled=%v", mm.dirty, mm.store.Groups[0].Enabled)
	}
	updated, _ = mm.Update(key("s"))
	mm = updated.(model)
	if mm.dirty || mm.isErr {
		t.Fatalf("save failed: dirty=%v status=%q", mm.dirty, mm.status)
	}
	data, err := os.ReadFile(hostsPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "foo.local") {
		t.Fatalf("disabled group written:\n%s", data)
	}
	if !strings.Contains(string(data), "127.0.0.1 localhost") {
		t.Fatalf("existing hosts lost:\n%s", data)
	}
}

func TestAddEntryForm(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "hosts.json")
	hostsPath := filepath.Join(dir, "hosts")
	store := &hosts.Store{
		ConfigPath: cfg,
		HostsPath:  hostsPath,
		Groups:     []*hosts.Group{{Name: "local", Enabled: true}},
	}
	m := newModel(store)
	m.tab = tabEntries
	updated, _ := m.Update(key("a"))
	mm := updated.(model)
	if mm.mode != modeForm {
		t.Fatalf("mode = %v, want form", mm.mode)
	}
	mm.form.fields[1].setText("127.0.0.1")
	mm.form.fields[2].setText("a.local  b.local")
	updated, _ = mm.Update(key("ctrl+s"))
	mm = updated.(model)
	if mm.mode != modeList {
		t.Fatalf("mode = %v, status=%q", mm.mode, mm.status)
	}
	if len(mm.store.Entries) != 1 || mm.store.Entries[0].Host != "a.local b.local" || !mm.dirty {
		t.Fatalf("entry not added: %+v dirty=%v", mm.store.Entries, mm.dirty)
	}
}

func TestDeleteGroupConfirm(t *testing.T) {
	store := &hosts.Store{
		ConfigPath: filepath.Join(t.TempDir(), "hosts.json"),
		HostsPath:  filepath.Join(t.TempDir(), "hosts"),
		Groups:     []*hosts.Group{{Name: "local", Enabled: true}},
		Entries:    []*hosts.Entry{{Group: "local", IP: "127.0.0.1", Host: "foo.local"}},
	}
	m := newModel(store)
	updated, _ := m.Update(key("d"))
	mm := updated.(model)
	if mm.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", mm.mode)
	}
	updated, _ = mm.Update(key("n"))
	mm = updated.(model)
	if len(mm.store.Groups) != 1 || mm.dirty {
		t.Fatal("cancel should keep group")
	}
	updated, _ = mm.Update(key("d"))
	mm = updated.(model)
	updated, _ = mm.Update(key("y"))
	mm = updated.(model)
	if len(mm.store.Groups) != 0 || len(mm.store.Entries) != 0 || !mm.dirty {
		t.Fatalf("group not deleted: groups=%d entries=%d", len(mm.store.Groups), len(mm.store.Entries))
	}
}
