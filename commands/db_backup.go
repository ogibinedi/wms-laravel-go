package commands

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
)

const defaultBackupDir = "storage/backups"

type dbConnInfo struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type backupEntry struct {
	Name    string
	Path    string
	Size    int64
	ModTime time.Time
}

// DBBackup exports the MariaDB/MySQL database into a gzipped SQL dump with rotation.
type DBBackup struct {
	dir  string
	keep int
}

func (*DBBackup) Name() string        { return "db:backup" }
func (*DBBackup) Description() string { return "Create a compressed MariaDB backup in storage/backups" }

func (b *DBBackup) Flags(flags *flag.FlagSet) {
	flags.StringVar(&b.dir, "dir", defaultBackupDir, "Directory to write backup files")
	flags.IntVar(&b.keep, "keep", 7, "Number of recent backups to retain (0 disables pruning)")
}

func (b *DBBackup) Run(ctx context.Context, c *console.Console) error {
	conn, err := parseDatabaseURL(config.From(ctx).Database.URL)
	if err != nil {
		return err
	}

	dumpBin, err := resolveBinary("mariadb-dump", "mysqldump")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(b.dir, 0o755); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	now := date.Now(ctx)
	targetPath := uniqueBackupPath(b.dir, conn.Database, now)
	tmpPath := targetPath + ".tmp"

	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create temp backup file: %w", err)
	}

	cleanupTmp := func() {
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
	}

	args := []string{
		"--single-transaction",
		"--quick",
		"--routines",
		"--triggers",
		"--hex-blob",
		"--host=" + conn.Host,
		"--port=" + conn.Port,
		"--user=" + conn.User,
		conn.Database,
	}

	cmd := exec.CommandContext(ctx, dumpBin, args...)
	if conn.Password != "" {
		cmd.Env = append(os.Environ(), "MYSQL_PWD="+conn.Password)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cleanupTmp()
		return fmt.Errorf("open dump stdout: %w", err)
	}

	if err := cmd.Start(); err != nil {
		cleanupTmp()
		return fmt.Errorf("start %s: %w", filepath.Base(dumpBin), err)
	}

	gz := gzip.NewWriter(outFile)
	_, copyErr := io.Copy(gz, stdout)
	closeGzErr := gz.Close()
	waitErr := cmd.Wait()

	if copyErr != nil || closeGzErr != nil || waitErr != nil {
		cleanupTmp()
		errDetail := strings.TrimSpace(stderr.String())
		if waitErr != nil {
			if errDetail != "" {
				return fmt.Errorf("%s failed: %w (%s)", filepath.Base(dumpBin), waitErr, errDetail)
			}
			return fmt.Errorf("%s failed: %w", filepath.Base(dumpBin), waitErr)
		}
		if copyErr != nil {
			return fmt.Errorf("compress dump: %w", copyErr)
		}
		return fmt.Errorf("finalize gzip stream: %w", closeGzErr)
	}

	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close backup file: %w", err)
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("finalize backup file: %w", err)
	}

	info, err := os.Stat(targetPath)
	var size int64
	if err == nil {
		size = info.Size()
	}

	pruned, err := pruneBackups(b.dir, b.keep)
	if err != nil {
		return fmt.Errorf("prune old backups: %w", err)
	}

	c.Successf("Backup created: %s (%s)", targetPath, formatBytes(size))
	if len(pruned) > 0 {
		c.Infof("Pruned %d older backup(s).", len(pruned))
	}

	return nil
}

// DBBackups lists available backup archives in storage/backups.
type DBBackups struct {
	dir string
}

func (*DBBackups) Name() string        { return "db:backups" }
func (*DBBackups) Description() string { return "List available MariaDB backups" }

func (b *DBBackups) Flags(flags *flag.FlagSet) {
	flags.StringVar(&b.dir, "dir", defaultBackupDir, "Directory containing backup files")
}

func (b *DBBackups) Run(_ context.Context, c *console.Console) error {
	entries, err := listBackups(b.dir)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		c.Infof("No backups found in %s.", b.dir)
		return nil
	}

	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, []string{
			e.Name,
			formatBytes(e.Size),
			e.ModTime.UTC().Format("2006-01-02 15:04:05 UTC"),
		})
	}

	c.Table([]string{"File", "Size", "Modified"}, rows)

	return nil
}

// DBRestore imports a compressed (.sql.gz) or plain (.sql) MariaDB dump.
type DBRestore struct {
	dir   string
	force bool
}

func (*DBRestore) Name() string        { return "db:restore" }
func (*DBRestore) Description() string { return "Restore the MariaDB database from a backup file" }

func (r *DBRestore) Flags(flags *flag.FlagSet) {
	flags.StringVar(&r.dir, "dir", defaultBackupDir, "Directory to search for backup files")
	flags.BoolVar(&r.force, "force", false, "Restore without confirmation prompt")
}

func (*DBRestore) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FILE", Description: "Backup filename or path (defaults to latest backup)", Required: false},
	}
}

func (r *DBRestore) Run(ctx context.Context, c *console.Console) error {
	conn, err := parseDatabaseURL(config.From(ctx).Database.URL)
	if err != nil {
		return err
	}

	mysqlBin, err := resolveBinary("mariadb", "mysql")
	if err != nil {
		return err
	}

	var arg string
	if len(c.Args) > 0 {
		arg = c.Args[0]
	}

	backupPath, err := resolveBackupFile(r.dir, arg)
	if err != nil {
		return err
	}

	if !r.force {
		ok, err := c.Confirm(ctx, fmt.Sprintf("Restore database %q from %s? Existing tables will be overwritten.", conn.Database, backupPath), false)
		if err != nil {
			return err
		}
		if !ok {
			c.Info("Restore cancelled.")
			return nil
		}
	}

	f, err := os.Open(backupPath)
	if err != nil {
		return fmt.Errorf("open backup file: %w", err)
	}
	defer f.Close()

	var reader io.Reader = f
	if strings.HasSuffix(strings.ToLower(backupPath), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("open gzip backup: %w", err)
		}
		defer gz.Close()
		reader = gz
	}

	args := []string{
		"--host=" + conn.Host,
		"--port=" + conn.Port,
		"--user=" + conn.User,
		conn.Database,
	}

	cmd := exec.CommandContext(ctx, mysqlBin, args...)
	if conn.Password != "" {
		cmd.Env = append(os.Environ(), "MYSQL_PWD="+conn.Password)
	}
	cmd.Stdin = reader

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errDetail := strings.TrimSpace(stderr.String())
		if errDetail != "" {
			return fmt.Errorf("%s failed: %w (%s)", filepath.Base(mysqlBin), err, errDetail)
		}
		return fmt.Errorf("%s failed: %w", filepath.Base(mysqlBin), err)
	}

	_ = cache.Flush(ctx)

	c.Successf("Database %q restored from %s.", conn.Database, backupPath)

	return nil
}

func parseDatabaseURL(rawURL string) (dbConnInfo, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return dbConnInfo{}, errors.New("DATABASE_URL is empty")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return dbConnInfo{}, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "mariadb" && scheme != "mysql" {
		return dbConnInfo{}, fmt.Errorf("unsupported database scheme %q (expected mariadb or mysql)", u.Scheme)
	}

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return dbConnInfo{}, errors.New("DATABASE_URL missing database name")
	}

	host := u.Hostname()
	if host == "" {
		host = "127.0.0.1"
	}

	port := u.Port()
	if port == "" {
		port = "3306"
	}

	user := "root"
	var password string
	if u.User != nil {
		if name := u.User.Username(); name != "" {
			user = name
		}
		password, _ = u.User.Password()
	}

	return dbConnInfo{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Database: dbName,
	}, nil
}

func resolveBinary(candidates ...string) (string, error) {
	for _, name := range candidates {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("none of [%s] found in PATH", strings.Join(candidates, ", "))
}

func uniqueBackupPath(dir, dbName string, now time.Time) string {
	stamp := now.UTC().Format("20060102-150405")
	base := fmt.Sprintf("%s-%s", dbName, stamp)
	candidate := filepath.Join(dir, base+".sql.gz")
	if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
		return candidate
	}
	for i := 1; i < 1000; i++ {
		candidate = filepath.Join(dir, base+"-"+strconv.Itoa(i)+".sql.gz")
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d.sql.gz", base, now.UnixNano()))
}

func listBackups(dir string) ([]backupEntry, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read backup directory: %w", err)
	}

	entries := make([]backupEntry, 0, len(items))
	for _, item := range items {
		if item.IsDir() || !strings.HasSuffix(strings.ToLower(item.Name()), ".sql.gz") {
			continue
		}
		info, err := item.Info()
		if err != nil {
			continue
		}
		entries = append(entries, backupEntry{
			Name:    item.Name(),
			Path:    filepath.Join(dir, item.Name()),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if !entries[i].ModTime.Equal(entries[j].ModTime) {
			return entries[i].ModTime.After(entries[j].ModTime)
		}
		return entries[i].Name > entries[j].Name
	})

	return entries, nil
}

func pruneBackups(dir string, keep int) ([]string, error) {
	if keep <= 0 {
		return nil, nil
	}

	entries, err := listBackups(dir)
	if err != nil {
		return nil, err
	}
	if len(entries) <= keep {
		return nil, nil
	}

	var removed []string
	for _, entry := range entries[keep:] {
		if err := os.Remove(entry.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return removed, err
		}
		removed = append(removed, entry.Name)
	}
	return removed, nil
}

func resolveBackupFile(dir, arg string) (string, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		entries, err := listBackups(dir)
		if err != nil {
			return "", err
		}
		if len(entries) == 0 {
			return "", fmt.Errorf("no backup files found in %s", dir)
		}
		return entries[0].Path, nil
	}

	// Bare filename resolves inside dir with traversal guard; paths with separators
	// are accepted only when the file already exists on disk.
	if !strings.ContainsRune(arg, filepath.Separator) && !strings.ContainsRune(arg, '/') {
		if arg == "." || arg == ".." || strings.Contains(arg, "..") {
			return "", fmt.Errorf("invalid backup filename %q", arg)
		}
		candidate := filepath.Join(dir, arg)
		cleanDir := filepath.Clean(dir)
		cleanCand := filepath.Clean(candidate)
		if !strings.HasPrefix(cleanCand, cleanDir+string(filepath.Separator)) {
			return "", fmt.Errorf("invalid backup filename %q", arg)
		}
		if info, err := os.Stat(cleanCand); err == nil && !info.IsDir() {
			return cleanCand, nil
		}
		return "", fmt.Errorf("backup file %q not found in %s", arg, dir)
	}

	info, err := os.Stat(arg)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("backup file %q not found", arg)
	}
	return arg, nil
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
