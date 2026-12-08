package commands

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseDatabaseURL(t *testing.T) {
	conn, err := parseDatabaseURL("mariadb://wms_user:s3cr3t@127.0.0.1:3307/wms_db?parseTime=true")
	if err != nil {
		t.Fatalf("parseDatabaseURL failed: %v", err)
	}
	if conn.Host != "127.0.0.1" || conn.Port != "3307" || conn.User != "wms_user" || conn.Password != "s3cr3t" || conn.Database != "wms_db" {
		t.Fatalf("unexpected parsed conn: %+v", conn)
	}

	connDefaultPort, err := parseDatabaseURL("mysql://root@localhost/laravel_go")
	if err != nil {
		t.Fatalf("parseDatabaseURL default port failed: %v", err)
	}
	if connDefaultPort.Port != "3306" || connDefaultPort.Password != "" {
		t.Fatalf("unexpected default port conn: %+v", connDefaultPort)
	}

	for _, bad := range []string{"", "postgres://user:pass@localhost/db", "mariadb://user@localhost/"} {
		if _, err := parseDatabaseURL(bad); err == nil {
			t.Errorf("expected error for %q, got nil", bad)
		}
	}
}

func TestPruneBackupsKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"wms-20261201-010000.sql.gz",
		"wms-20261202-010000.sql.gz",
		"wms-20261203-010000.sql.gz",
		"wms-20261204-010000.sql.gz",
	}
	baseTime := time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC)
	for i, name := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
		ts := baseTime.Add(time.Duration(i) * 24 * time.Hour)
		if err := os.Chtimes(p, ts, ts); err != nil {
			t.Fatal(err)
		}
	}

	// Non-backup marker should remain untouched.
	marker := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(marker, []byte("*\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	removed, err := pruneBackups(dir, 2)
	if err != nil {
		t.Fatalf("pruneBackups failed: %v", err)
	}
	if len(removed) != 2 {
		t.Fatalf("expected 2 pruned files, got %v", removed)
	}

	remaining, err := listBackups(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 2 || remaining[0].Name != files[3] || remaining[1].Name != files[2] {
		t.Fatalf("unexpected remaining backups: %+v", remaining)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("expected marker file to stay: %v", err)
	}
}

func TestResolveBackupFileGuardsTraversal(t *testing.T) {
	dir := t.TempDir()
	latest := filepath.Join(dir, "db-20261208-020000.sql.gz")
	if err := os.WriteFile(latest, []byte("gz"), 0o600); err != nil {
		t.Fatal(err)
	}

	gotLatest, err := resolveBackupFile(dir, "")
	if err != nil || gotLatest != latest {
		t.Fatalf("expected latest %q, got %q (err=%v)", latest, gotLatest, err)
	}

	gotNamed, err := resolveBackupFile(dir, "db-20261208-020000.sql.gz")
	if err != nil || gotNamed != latest {
		t.Fatalf("expected named %q, got %q (err=%v)", latest, gotNamed, err)
	}

	if _, err := resolveBackupFile(dir, ".."); err == nil {
		t.Fatal("expected error for traversal arg '..'")
	}
	if _, err := resolveBackupFile(dir, "missing.sql.gz"); err == nil {
		t.Fatal("expected error for missing backup file")
	}
}
