package sshconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseGroupComment(t *testing.T) {
	cases := []struct {
		line string
		want string
		ok   bool
	}{
		{"# group: prod", "prod", true},
		{"#group:prod", "prod", true},
		{"# GROUP: web", "web", true},
		{"# 分组: 生产环境", "生产环境", true},
		{"# 分组：测试", "测试", true},
		{"# group = db", "db", true},
		{"# group: 未分组", "", true},
		{"# group:", "", false},
		{"# group", "", false},
		{"# groupx: y", "", false},
		{"# 备注 group: x", "", false},
		{"# sshman-template: t\troot\t22", "", false},
		{"Host web", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := ParseGroupComment(c.line)
		if ok != c.ok || got != c.want {
			t.Fatalf("ParseGroupComment(%q) = (%q, %v), want (%q, %v)", c.line, got, ok, c.want, c.ok)
		}
	}
}

const groupSample = `# global

# group: prod
Host web-1
    HostName 10.0.0.1

Host web-2
    HostName 10.0.0.2

# 分组: 数据库
Host db-1
    HostName 10.0.1.1

# group: 未分组
Host lone
    HostName 10.0.2.1
`

func TestParseGroups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(groupSample), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"prod", "prod", "数据库", ""}
	for i, g := range want {
		if cfg.Hosts[i].Group != g {
			t.Fatalf("host %d group = %q, want %q", i, cfg.Hosts[i].Group, g)
		}
	}
	if got := cfg.Groups(); len(got) != 2 || got[0] != "prod" || got[1] != "数据库" {
		t.Fatalf("Groups() = %v", got)
	}
	if len(cfg.Prologue) == 0 || cfg.Prologue[0] != "# global" {
		t.Fatalf("prologue = %q", cfg.Prologue)
	}
}

func TestGroupSaveRoundTrip(t *testing.T) {
	cfg := &Config{
		Hosts: []*Host{
			{Name: "web-1", Group: "prod"},
			{Name: "web-2", Group: "prod"},
			{Name: "db-1", Group: "数据库"},
			{Name: "lone"},
			{Name: "web-3", Group: "prod"},
		},
	}
	out := cfg.String()
	if strings.Count(out, "# group: prod") != 2 {
		t.Fatalf("prod marker count = %d:\n%s", strings.Count(out, "# group: prod"), out)
	}
	if !strings.Contains(out, "# group: 数据库") {
		t.Fatalf("missing 数据库 marker:\n%s", out)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(out), 0600); err != nil {
		t.Fatal(err)
	}
	cfg2, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"prod", "prod", "数据库", "", "prod"}
	for i, g := range want {
		if cfg2.Hosts[i].Group != g {
			t.Fatalf("roundtrip host %d group = %q, want %q", i, cfg2.Hosts[i].Group, g)
		}
	}
}

func TestCloneKeepsGroup(t *testing.T) {
	h := &Host{Name: "web", Group: "prod", Options: []Option{{Key: "User", Value: "root"}}}
	c := h.Clone()
	if c.Group != "prod" {
		t.Fatalf("clone group = %q", c.Group)
	}
	c.Group = "dev"
	if h.Group != "prod" {
		t.Fatalf("orig group mutated: %q", h.Group)
	}
}
