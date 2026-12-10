package sshconfig

import (
	"errors"
	"fmt"
	"strings"
)

type BulkEntry struct {
	Alias    string
	HostName string
	User     string
	Port     string
}

func ParseBulkLines(text string) ([]BulkEntry, error) {
	var out []BulkEntry
	seen := make(map[string]int)
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		e, err := parseBulkFields(fields)
		if err != nil {
			return nil, fmt.Errorf(T("第 %d 行: %w", "line %d: %w"), i+1, err)
		}
		if prev, ok := seen[e.Alias]; ok {
			return nil, fmt.Errorf(T("第 %d 行: 别名 %q 与第 %d 行重复", "line %d: alias %q duplicates line %d"), i+1, e.Alias, prev)
		}
		seen[e.Alias] = i + 1
		out = append(out, e)
	}
	if len(out) == 0 {
		return nil, errors.New(T("没有有效的主机行", "no valid host lines"))
	}
	return out, nil
}

func parseBulkFields(fields []string) (BulkEntry, error) {
	var e BulkEntry
	switch len(fields) {
	case 1:
		e.Alias = fields[0]
		e.HostName = fields[0]
	case 2:
		e.Alias = fields[0]
		e.HostName = fields[1]
	default:
		e.Alias = fields[0]
		e.HostName = fields[1]
		e.User = fields[2]
		if len(fields) > 3 {
			e.Port = fields[3]
		}
		if len(fields) > 4 {
			return BulkEntry{}, errors.New(T("字段过多，格式为 别名 [主机 [用户 [端口]]]", "too many fields, format: alias [host [user [port]]]"))
		}
	}
	if e.Alias == "" {
		return BulkEntry{}, errors.New(T("别名为空", "alias is empty"))
	}
	return e, nil
}

func (e BulkEntry) ToHost(shared []Option) *Host {
	h := &Host{Name: e.Alias}
	if len(shared) > 0 {
		h.Options = make([]Option, len(shared))
		copy(h.Options, shared)
	}
	if e.HostName != "" {
		h.Set("HostName", e.HostName)
	}
	if e.User != "" {
		h.Set("User", e.User)
	}
	if e.Port != "" {
		h.Set("Port", e.Port)
	}
	return h
}
