package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// auditLogger appends one line per operation to a per-host log file.
// Nothing is written when the logger is nil (i.e. -logdir not set).
type auditLogger struct {
	dir string
	mu  sync.Mutex
}

var auditLog *auditLogger

func newAuditLogger(dir string) (*auditLogger, error) {
	expanded, err := expandLocalPath(dir)
	if err != nil {
		return nil, fmt.Errorf("log directory: %w", err)
	}
	if err := os.MkdirAll(expanded, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create log directory %s: %w", expanded, err)
	}
	info, err := os.Stat(expanded)
	if err != nil {
		return nil, fmt.Errorf("log directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("log directory %s is not a directory", expanded)
	}
	return &auditLogger{dir: expanded}, nil
}

// record writes a single tab-separated entry. Writes never fail the tool call:
// logging problems are reported on stderr so the MCP stdout stream is untouched.
func (l *auditLogger) record(host, action, target string, fields ...string) {
	if l == nil {
		return
	}
	name := logFileName(host)
	hostCol := strings.TrimSpace(host)
	if hostCol == "" {
		hostCol = "-"
	}
	parts := []string{time.Now().Format("2006-01-02 15:04:05 -0700"), escapeLogField(hostCol), action, target}
	for _, f := range fields {
		parts = append(parts, escapeLogField(f))
	}
	line := strings.Join(parts, "\t") + "\n"

	l.mu.Lock()
	defer l.mu.Unlock()

	path := filepath.Join(l.dir, name+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		log.Printf("audit log: failed to open %s: %v", path, err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(line); err != nil {
		log.Printf("audit log: failed to write %s: %v", path, err)
	}
}

func (l *auditLogger) logCommand(cfg sshConnArgs, command string, exitCode int, errMsg string) {
	if l == nil {
		return
	}
	fields := []string{"cmd=" + command}
	if exitCode >= 0 {
		fields = append(fields, "exit="+strconv.Itoa(exitCode))
	}
	if errMsg != "" {
		fields = append(fields, "error="+errMsg)
	}
	l.record(cfg.alias, "runsshcommand", sshTarget(cfg), fields...)
}

func (l *auditLogger) logBlockedCommand(host, command, reason string) {
	if l == nil {
		return
	}
	l.record(host, "runsshcommand", "-", "cmd="+command, "error="+reason)
}

func (l *auditLogger) logTransfer(cfg sshConnArgs, action, localPath, remotePath string, result *sftpTransferResult, errMsg string) {
	if l == nil {
		return
	}
	fields := []string{
		"local=" + localPath,
		"remote=" + remotePath,
	}
	if result != nil {
		fields = append(fields, fmt.Sprintf("bytes=%d", result.Bytes))
		if result.Files > 0 {
			fields = append(fields, fmt.Sprintf("files=%d", result.Files))
		}
		if result.Skipped > 0 {
			fields = append(fields, fmt.Sprintf("skipped=%d", result.Skipped))
		}
	}
	if errMsg != "" {
		fields = append(fields, "error="+errMsg)
	}
	l.record(cfg.alias, action, sshTarget(cfg), fields...)
}

func sshTarget(cfg sshConnArgs) string {
	host := cfg.host
	if host == "" {
		host = cfg.alias
	}
	addr := net.JoinHostPort(host, strconv.Itoa(cfg.port))
	if cfg.user == "" {
		return addr
	}
	return cfg.user + "@" + addr
}

// sanitizeLogName turns a host alias into a safe file name.
func sanitizeLogName(host string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(host) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "._")
}

// logFileName returns the per-host file name, falling back to "unknown".
func logFileName(host string) string {
	if name := sanitizeLogName(host); name != "" {
		return name
	}
	return "unknown"
}

func escapeLogField(s string) string {
	if !strings.ContainsAny(s, "\\\t\r\n") {
		return s
	}
	r := strings.NewReplacer(
		"\\", "\\\\",
		"\t", "\\t",
		"\r", "\\r",
		"\n", "\\n",
	)
	return r.Replace(s)
}
