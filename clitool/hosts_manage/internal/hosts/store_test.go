package hosts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(filepath.Join(dir, "nope.json"), filepath.Join(dir, "hosts"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Groups) != 0 || len(s.Entries) != 0 {
		t.Fatalf("want empty store, got %+v", s)
	}
}

func TestLoadSkipsInvalidAndKeepsValid(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "hosts.json")
	src := `{
  "groups": [
    {"name": "local", "enabled": true},
    {"name": " local ", "enabled": false},
    {"name": "work", "enabled": false},
    {"name": "", "enabled": true}
  ],
  "entries": [
    {"group": "local", "ip": "127.0.0.1", "host": "a.local  b.local", "comment": "hi"},
    {"group": "missing", "ip": "127.0.0.1", "host": "x.local"},
    {"group": "work", "ip": "not-an-ip", "host": "y.local"},
    {"group": "work", "ip": "10.0.0.1", "host": "intra"}
  ]
}`
	if err := os.WriteFile(cfg, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(cfg, filepath.Join(dir, "hosts"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Groups) != 2 || s.Groups[0].Name != "local" || s.Groups[1].Name != "work" {
		t.Fatalf("groups = %+v", s.Groups)
	}
	if len(s.Entries) != 2 {
		t.Fatalf("entries = %d: %+v", len(s.Entries), s.Entries)
	}
	if s.Entries[0].Host != "a.local b.local" || s.Entries[0].Comment != "hi" {
		t.Fatalf("entry0 = %+v", s.Entries[0])
	}
	if s.Entries[1].Group != "work" {
		t.Fatalf("entry1 = %+v", s.Entries[1])
	}
}

func TestRenderManagedOnlyEnabled(t *testing.T) {
	s := &Store{
		Groups: []*Group{
			{Name: "local", Enabled: true},
			{Name: "work", Enabled: false},
			{Name: "empty", Enabled: true},
		},
		Entries: []*Entry{
			{Group: "local", IP: "127.0.0.1", Host: "a.local  www.a.local", Comment: "dev"},
			{Group: "work", IP: "10.0.0.1", Host: "intra"},
		},
	}
	got := s.RenderManaged()
	want := MarkerStart + "\n# ===== local =====\n127.0.0.1 a.local www.a.local  # dev\n" + MarkerEnd + "\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMergeHostsAppendAndReplace(t *testing.T) {
	existing := "127.0.0.1\tlocalhost\n::1 localhost\n"
	block1 := "# >>> hosts_manage >>>\n1.1.1.1 a\n# <<< hosts_manage <<<\n"
	out := MergeHosts(existing, block1)
	if !strings.HasPrefix(out, existing) {
		t.Fatalf("existing content lost:\n%s", out)
	}
	if strings.Count(out, MarkerStart) != 1 || !strings.Contains(out, "1.1.1.1 a") {
		t.Fatalf("bad append:\n%s", out)
	}
	block2 := "# >>> hosts_manage >>>\n2.2.2.2 b\n# <<< hosts_manage <<<\n"
	out2 := MergeHosts(out, block2)
	if strings.Count(out2, MarkerStart) != 1 || strings.Contains(out2, "1.1.1.1") {
		t.Fatalf("bad replace:\n%s", out2)
	}
	if !strings.Contains(out2, existing) && !strings.Contains(out2, "127.0.0.1\tlocalhost") {
		t.Fatalf("existing content lost after replace:\n%s", out2)
	}
	out3 := MergeHosts(out2, "")
	if strings.Contains(out3, MarkerStart) || strings.Contains(out3, "2.2.2.2") {
		t.Fatalf("block not removed:\n%s", out3)
	}
	if !strings.Contains(out3, "127.0.0.1\tlocalhost") || !strings.Contains(out3, "::1 localhost") {
		t.Fatalf("existing content lost after removal:\n%s", out3)
	}
}

func TestSaveWritesBothWithBackups(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config", "hosts.json")
	hostsPath := filepath.Join(dir, "hosts")
	if err := os.WriteFile(hostsPath, []byte("127.0.0.1 localhost\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(cfg, hostsPath)
	if err != nil {
		t.Fatal(err)
	}
	s.Groups = []*Group{{Name: "local", Enabled: true}}
	s.Entries = []*Entry{{Group: "local", IP: "127.0.0.1", Host: "foo.local"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	hostsData, err := os.ReadFile(hostsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hostsData), "127.0.0.1 localhost") || !strings.Contains(string(hostsData), "127.0.0.1 foo.local") {
		t.Fatalf("hosts = %s", hostsData)
	}
	if bak, err := os.ReadFile(hostsPath + ".bak"); err != nil || string(bak) != "127.0.0.1 localhost\n" {
		t.Fatalf("hosts bak = %q, err=%v", bak, err)
	}
	cfgData, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load(cfg, hostsPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Groups) != 1 || len(reloaded.Entries) != 1 {
		t.Fatalf("reloaded = %+v\n%s", reloaded, cfgData)
	}
	s.Groups[0].Enabled = false
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if bak, err := os.ReadFile(cfg + ".bak"); err != nil || !strings.Contains(string(bak), `"enabled": true`) {
		t.Fatalf("config bak = %s, err=%v", bak, err)
	}
	hostsData, err = os.ReadFile(hostsPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(hostsData), MarkerStart) {
		t.Fatalf("disabled group still in hosts:\n%s", hostsData)
	}
}

func TestValidateEntry(t *testing.T) {
	if err := ValidateEntry(&Entry{Group: "g", IP: "999.1.1.1", Host: "a"}); err == nil {
		t.Fatal("want invalid IP error")
	}
	if err := ValidateEntry(&Entry{Group: "g", IP: "::1", Host: "a"}); err != nil {
		t.Fatalf("ipv6: %v", err)
	}
	if err := ValidateEntry(&Entry{Group: "g", IP: "1.1.1.1", Host: "  "}); err == nil {
		t.Fatal("want empty host error")
	}
}
