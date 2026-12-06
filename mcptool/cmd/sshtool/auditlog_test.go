package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readLogFile(t *testing.T, dir, host string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, sanitizeLogName(host)+".log"))
	if err != nil {
		t.Fatalf("read log for %s: %v", host, err)
	}
	return string(b)
}

func TestAuditLoggerPerHostAppend(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	logger, err := newAuditLogger(dir)
	if err != nil {
		t.Fatal(err)
	}

	web := sshConnArgs{alias: "web", host: "10.0.0.1", user: "deploy", port: 2222}
	db := sshConnArgs{alias: "db", host: "10.0.0.2", user: "root", port: 22}
	logger.logCommand(web, "uptime", 0, "")
	logger.logCommand(db, "df -h", 1, "")
	logger.logCommand(web, "hostname", 0, "")

	webLog := readLogFile(t, dir, "web")
	lines := strings.Split(strings.TrimSuffix(webLog, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 entries for web, got %d: %q", len(lines), webLog)
	}
	if !strings.Contains(lines[0], "\tweb\trunsshcommand\tdeploy@10.0.0.1:2222\tcmd=uptime\texit=0") {
		t.Fatalf("first entry out of order or malformed: %q", lines[0])
	}
	if !strings.Contains(lines[1], "cmd=hostname") {
		t.Fatalf("second entry out of order: %q", lines[1])
	}
	if !strings.HasPrefix(lines[0], "20") {
		t.Fatalf("entry missing timestamp: %q", lines[0])
	}

	dbLog := readLogFile(t, dir, "db")
	if !strings.Contains(dbLog, "\troot@10.0.0.2:22\tcmd=df -h\texit=1") {
		t.Fatalf("db entry malformed: %q", dbLog)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected one file per host, got %d", len(entries))
	}
}

func TestAuditLoggerTransferAndErrors(t *testing.T) {
	dir := t.TempDir()
	logger, err := newAuditLogger(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := sshConnArgs{alias: "web", host: "10.0.0.1", user: "deploy", port: 22}

	result := sftpTransferResult{
		Action:     "upload",
		LocalPath:  "/tmp/src",
		RemotePath: "/srv/src",
		Bytes:      2048,
		Files:      3,
	}
	logger.logTransfer(cfg, "upload", result.LocalPath, result.RemotePath, &result, "")
	logger.logTransfer(cfg, "download", "/tmp/dst", "/srv/dst", nil, "remote file not found")
	logger.logCommand(cfg, "printf 'a\nb'", 2, "")
	logger.logBlockedCommand("web", "rm -rf /", "command \"rm\" is blocked for security reasons")

	content := readLogFile(t, dir, "web")
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 entries, got %d: %q", len(lines), content)
	}
	if !strings.Contains(lines[0], "\tupload\tdeploy@10.0.0.1:22\tlocal=/tmp/src\tremote=/srv/src\tbytes=2048\tfiles=3") {
		t.Fatalf("upload entry malformed: %q", lines[0])
	}
	if !strings.Contains(lines[1], "\tdownload\tdeploy@10.0.0.1:22\tlocal=/tmp/dst\tremote=/srv/dst\terror=remote file not found") {
		t.Fatalf("failed download entry malformed: %q", lines[1])
	}
	if strings.Contains(lines[2], "\n") || !strings.Contains(lines[2], "cmd=printf 'a\\nb'\texit=2") {
		t.Fatalf("multiline command not escaped: %q", lines[2])
	}
	if !strings.Contains(lines[3], "cmd=rm -rf /\terror=command \"rm\" is blocked") {
		t.Fatalf("blocked entry malformed: %q", lines[3])
	}
}

func TestSanitizeLogName(t *testing.T) {
	cases := map[string]string{
		"web":          "web",
		"10.0.0.1":     "10.0.0.1",
		"web/prod":     "web_prod",
		"user@host:22": "user_host_22",
		"  ..web..  ":  "web",
		"主机":           "",
	}
	for in, want := range cases {
		if got := sanitizeLogName(in); got != want {
			t.Fatalf("sanitizeLogName(%q) = %q, want %q", in, got, want)
		}
	}
	if logFileName("") != "unknown" || logFileName("主机") != "unknown" {
		t.Fatal("logFileName fallback is wrong")
	}
}

func TestNewAuditLoggerRejectsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newAuditLogger(file); err == nil {
		t.Fatal("expected error for log dir pointing at a file")
	}
}
