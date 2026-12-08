package feature_test

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/modules/catalog"
	"app/tests"
)

func TestDBBackupCreatesGzipDumpAndRotatesOldArchives(t *testing.T) {
	client := tests.New(t)

	client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Backup Widget"
		p.SKU = "BKP-001"
	})

	dir := t.TempDir()

	client.Command("db:backup --dir=" + dir + " --keep=2").
		AssertSuccessful().
		AssertErrorOutputContains("Backup created:")

	client.Travel(2 * time.Second)
	client.Command("db:backup --dir=" + dir + " --keep=2").
		AssertSuccessful()

	client.Travel(2 * time.Second)
	client.Command("db:backup --dir=" + dir + " --keep=2").
		AssertSuccessful().
		AssertErrorOutputContains("Pruned 1 older backup(s).")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	var archives []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql.gz") {
			archives = append(archives, filepath.Join(dir, entry.Name()))
		}
	}
	if len(archives) != 2 {
		t.Fatalf("expected 2 retained backup archives, got %d (%v)", len(archives), archives)
	}

	f, err := os.Open(archives[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("invalid gzip archive: %v", err)
	}
	defer gz.Close()

	sqlBytes, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sqlBytes), "CREATE TABLE") {
		t.Fatalf("expected SQL dump to contain CREATE TABLE statements")
	}

	client.Command("db:backups --dir=" + dir).
		AssertSuccessful().
		AssertOutputContains(filepath.Base(archives[0]))
}
