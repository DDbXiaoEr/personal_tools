package hosts

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const (
	MarkerStart = "# >>> hosts_manage >>>"
	MarkerEnd   = "# <<< hosts_manage <<<"
)

type Group struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type Entry struct {
	Group   string `json:"group"`
	IP      string `json:"ip"`
	Host    string `json:"host"`
	Comment string `json:"comment,omitempty"`
}

type Store struct {
	ConfigPath string   `json:"-"`
	HostsPath  string   `json:"-"`
	Groups     []*Group `json:"groups"`
	Entries    []*Entry `json:"entries"`
}

func DefaultConfigPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "hosts_manage", "hosts.json")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".config", "hosts_manage", "hosts.json")
	}
	return filepath.Join(home, ".config", "hosts_manage", "hosts.json")
}

func DefaultHostsPath() string {
	return "/etc/hosts"
}

func Load(configPath, hostsPath string) (*Store, error) {
	s := &Store{
		ConfigPath: configPath,
		HostsPath:  hostsPath,
		Groups:     []*Group{},
		Entries:    []*Entry{},
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return nil, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return s, nil
	}
	var raw Store
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf(T("解析 %s 失败: %w", "failed to parse %s: %w"), configPath, err)
	}
	seen := map[string]bool{}
	for _, g := range raw.Groups {
		if g == nil {
			continue
		}
		name := strings.TrimSpace(g.Name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		s.Groups = append(s.Groups, &Group{Name: name, Enabled: g.Enabled})
	}
	for _, e := range raw.Entries {
		if e == nil {
			continue
		}
		entry, err := NormalizeEntry(e)
		if err != nil || !seen[entry.Group] {
			continue
		}
		s.Entries = append(s.Entries, entry)
	}
	return s, nil
}

func NormalizeEntry(e *Entry) (*Entry, error) {
	out := &Entry{
		Group:   strings.TrimSpace(e.Group),
		IP:      strings.TrimSpace(e.IP),
		Host:    strings.Join(strings.Fields(e.Host), " "),
		Comment: strings.TrimSpace(strings.ReplaceAll(e.Comment, "\n", " ")),
	}
	if err := ValidateEntry(out); err != nil {
		return nil, err
	}
	return out, nil
}

func ValidateGroupName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New(T("分组名不能为空", "group name is required"))
	}
	if strings.ContainsAny(name, "\r\n") {
		return errors.New(T("分组名不能包含换行", "group name must not contain newlines"))
	}
	return nil
}

func ValidateEntry(e *Entry) error {
	if strings.TrimSpace(e.Group) == "" {
		return errors.New(T("分组不能为空", "group is required"))
	}
	ip := strings.TrimSpace(e.IP)
	if ip == "" {
		return errors.New(T("IP 不能为空", "IP is required"))
	}
	if net.ParseIP(ip) == nil {
		return fmt.Errorf(T("无效的 IP: %s", "invalid IP: %s"), ip)
	}
	if len(strings.Fields(e.Host)) == 0 {
		return errors.New(T("主机名不能为空", "hostname is required"))
	}
	if strings.ContainsAny(e.Host, "\r\n") || strings.ContainsAny(e.Comment, "\r\n") {
		return errors.New(T("内容不能包含换行", "value must not contain newlines"))
	}
	return nil
}

func (s *Store) Group(name string) *Group {
	for _, g := range s.Groups {
		if g.Name == name {
			return g
		}
	}
	return nil
}

func (s *Store) HasGroup(name string) bool {
	return s.Group(name) != nil
}

func (s *Store) EntryCount(group string) int {
	n := 0
	for _, e := range s.Entries {
		if e.Group == group {
			n++
		}
	}
	return n
}

func (s *Store) DeleteGroup(name string) {
	groups := s.Groups[:0]
	for _, g := range s.Groups {
		if g.Name != name {
			groups = append(groups, g)
		}
	}
	s.Groups = groups
	entries := s.Entries[:0]
	for _, e := range s.Entries {
		if e.Group != name {
			entries = append(entries, e)
		}
	}
	s.Entries = entries
}

func (s *Store) DeleteEntry(target *Entry) bool {
	for i, e := range s.Entries {
		if e == target {
			s.Entries = append(s.Entries[:i], s.Entries[i+1:]...)
			return true
		}
	}
	return false
}

func (s *Store) OrderedEntries() []*Entry {
	var out []*Entry
	for _, g := range s.Groups {
		for _, e := range s.Entries {
			if e.Group == g.Name {
				out = append(out, e)
			}
		}
	}
	return out
}

func (s *Store) RenderManaged() string {
	var lines []string
	for _, g := range s.Groups {
		if !g.Enabled {
			continue
		}
		var entries []*Entry
		for _, e := range s.Entries {
			if e.Group == g.Name {
				entries = append(entries, e)
			}
		}
		if len(entries) == 0 {
			continue
		}
		lines = append(lines, "# ===== "+g.Name+" =====")
		for _, e := range entries {
			line := strings.TrimSpace(e.IP) + " " + strings.Join(strings.Fields(e.Host), " ")
			if c := strings.TrimSpace(e.Comment); c != "" {
				line += "  # " + c
			}
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(MarkerStart)
	b.WriteByte('\n')
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString(MarkerEnd)
	b.WriteByte('\n')
	return b.String()
}

func MergeHosts(existing, block string) string {
	start := strings.Index(existing, MarkerStart)
	if start >= 0 {
		rel := strings.Index(existing[start:], MarkerEnd)
		if rel >= 0 {
			end := start + rel + len(MarkerEnd)
			prefix := existing[:start]
			suffix := existing[end:]
			suffix = strings.TrimPrefix(suffix, "\n")
			if block == "" {
				head := strings.TrimRight(prefix, "\n")
				tail := strings.TrimLeft(suffix, "\n")
				switch {
				case head == "":
					return tail
				case tail == "":
					return head + "\n"
				default:
					return head + "\n" + tail
				}
			}
			return prefix + block + suffix
		}
	}
	if block == "" {
		return existing
	}
	base := strings.TrimRight(existing, "\n")
	if base == "" {
		return block
	}
	return base + "\n\n" + block
}

func (s *Store) Save() error {
	if err := WriteWithBackup(s.ConfigPath, []byte(s.encode()), 0644); err != nil {
		return fmt.Errorf(T("保存配置失败: %w", "failed to save config: %w"), err)
	}
	existing := ""
	mode := os.FileMode(0644)
	if data, err := os.ReadFile(s.HostsPath); err == nil {
		existing = string(data)
		if info, statErr := os.Stat(s.HostsPath); statErr == nil {
			mode = info.Mode().Perm()
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf(T("读取 %s 失败: %w", "failed to read %s: %w"), s.HostsPath, err)
	}
	merged := MergeHosts(existing, s.RenderManaged())
	if merged != existing {
		if err := WriteWithBackup(s.HostsPath, []byte(merged), mode); err != nil {
			return fmt.Errorf(T("写入 %s 失败: %w", "failed to write %s: %w"), s.HostsPath, err)
		}
	}
	return nil
}

func (s *Store) encode() string {
	if s.Groups == nil {
		s.Groups = []*Group{}
	}
	if s.Entries == nil {
		s.Entries = []*Entry{}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "{}\n"
	}
	return string(data) + "\n"
}

func WriteWithBackup(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	if old, err := os.ReadFile(path); err == nil {
		if err := os.WriteFile(path+".bak", old, mode); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(path, data, mode)
}
