package sshconfig

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Option struct {
	Key   string
	Value string
}

type Host struct {
	Name    string
	Group   string
	Options []Option
}

func (h *Host) Get(key string) string {
	for _, o := range h.Options {
		if strings.EqualFold(o.Key, key) {
			return o.Value
		}
	}
	return ""
}

func (h *Host) Set(key, value string) {
	for i := range h.Options {
		if strings.EqualFold(h.Options[i].Key, key) {
			if value == "" {
				h.Options = append(h.Options[:i], h.Options[i+1:]...)
				return
			}
			h.Options[i].Value = value
			return
		}
	}
	if value == "" {
		return
	}
	h.Options = append(h.Options, Option{Key: key, Value: value})
}

func (h *Host) Clone() *Host {
	if h == nil {
		return &Host{}
	}
	c := &Host{Name: h.Name, Group: h.Group}
	if len(h.Options) > 0 {
		c.Options = make([]Option, len(h.Options))
		copy(c.Options, h.Options)
	}
	return c
}

func (c *Config) HasHost(name string) bool {
	for _, h := range c.Hosts {
		if h.Name == name {
			return true
		}
	}
	return false
}

func UniqueHostName(hosts []*Host, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "host"
	}
	used := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		used[h.Name] = true
	}
	if !used[base] {
		return base
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", base, i)
		if !used[cand] {
			return cand
		}
	}
}

type Config struct {
	Templates []*Template
	Prologue  []string
	Hosts     []*Host
}

func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "~/.ssh/config"
	}
	return filepath.Join(home, ".ssh", "config")
}

func ParseFile(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}
	defer f.Close()

	cfg := &Config{}
	var current *Host
	group := ""
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if t, ok := ParseTemplateLine(trimmed); ok {
			cfg.Templates = append(cfg.Templates, t)
			continue
		}

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			if g, ok := ParseGroupComment(trimmed); ok {
				group = g
				continue
			}
			if current == nil {
				cfg.Prologue = append(cfg.Prologue, line)
			}
			continue
		}

		fields := strings.Fields(trimmed)
		key := fields[0]
		if strings.EqualFold(key, "Host") && len(fields) >= 2 {
			current = &Host{Name: strings.Join(fields[1:], " "), Group: group}
			cfg.Hosts = append(cfg.Hosts, current)
			continue
		}

		if current == nil {
			cfg.Prologue = append(cfg.Prologue, line)
			continue
		}

		val := ""
		if idx := strings.IndexAny(trimmed, " \t="); idx >= 0 {
			val = strings.TrimSpace(strings.TrimLeft(trimmed[idx:], " \t="))
		}
		current.Options = append(current.Options, Option{Key: key, Value: val})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) String() string {
	var b strings.Builder
	for _, t := range c.Templates {
		b.WriteString(t.Line())
		b.WriteByte('\n')
	}
	if len(c.Templates) > 0 && (len(c.Prologue) > 0 || len(c.Hosts) > 0) {
		b.WriteByte('\n')
	}
	for _, line := range c.Prologue {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if len(c.Prologue) > 0 && len(c.Hosts) > 0 {
		b.WriteByte('\n')
	}
	group := ""
	for i, h := range c.Hosts {
		if i > 0 {
			b.WriteByte('\n')
		}
		if h.Group != group {
			if h.Group != "" {
				b.WriteString("# group: ")
				b.WriteString(h.Group)
				b.WriteByte('\n')
			} else {
				b.WriteString("# group: ")
				b.WriteString(GroupUngrouped)
				b.WriteByte('\n')
			}
		}
		group = h.Group
		b.WriteString("Host ")
		b.WriteString(h.Name)
		b.WriteByte('\n')
		for _, o := range h.Options {
			b.WriteString("    ")
			b.WriteString(o.Key)
			b.WriteByte(' ')
			b.WriteString(o.Value)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (c *Config) SaveFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(c.String()), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
