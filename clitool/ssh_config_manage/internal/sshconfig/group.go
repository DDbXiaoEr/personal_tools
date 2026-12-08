package sshconfig

import "strings"

const GroupUngrouped = "未分组"

var groupSeparators = []string{":", "：", "="}

func ParseGroupComment(trimmed string) (string, bool) {
	if !strings.HasPrefix(trimmed, "#") {
		return "", false
	}
	rest := strings.TrimSpace(trimmed[1:])
	for _, prefix := range []string{"group", "分组"} {
		if len(rest) <= len(prefix) || !strings.EqualFold(rest[:len(prefix)], prefix) {
			continue
		}
		tail := strings.TrimLeft(rest[len(prefix):], " \t")
		sep := ""
		for _, s := range groupSeparators {
			if strings.HasPrefix(tail, s) {
				sep = s
				break
			}
		}
		if sep == "" {
			continue
		}
		name := strings.TrimSpace(strings.TrimPrefix(tail, sep))
		if name == "" {
			continue
		}
		if name == GroupUngrouped {
			name = ""
		}
		return name, true
	}
	return "", false
}

func (c *Config) Groups() []string {
	var groups []string
	seen := make(map[string]bool)
	for _, h := range c.Hosts {
		if h.Group == "" || seen[h.Group] {
			continue
		}
		seen[h.Group] = true
		groups = append(groups, h.Group)
	}
	return groups
}
