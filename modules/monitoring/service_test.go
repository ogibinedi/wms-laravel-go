package monitoring_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/modules/monitoring"
)

type fakeErrorLogRepo struct {
	nextID  int64
	entries []*monitoring.ErrorLog
}

func (f *fakeErrorLogRepo) RecordOrIncrement(_ context.Context, entry *monitoring.ErrorLog) error {
	for _, existing := range f.entries {
		if existing.Fingerprint == entry.Fingerprint && existing.ResolvedAt == nil {
			existing.Occurrences++
			existing.LastSeenAt = entry.LastSeenAt
			existing.Message = entry.Message
			existing.StackTrace = entry.StackTrace
			return nil
		}
	}
	f.nextID++
	copyEntry := *entry
	copyEntry.ID = f.nextID
	f.entries = append(f.entries, &copyEntry)
	return nil
}

func (f *fakeErrorLogRepo) List(_ context.Context, status, level, search string, page pagination.Page) (*pagination.Paginator[monitoring.ErrorLog], error) {
	items := make([]monitoring.ErrorLog, 0, len(f.entries))
	for _, e := range f.entries {
		if status == "open" && e.ResolvedAt != nil {
			continue
		}
		if status == "resolved" && e.ResolvedAt == nil {
			continue
		}
		if level != "" && e.Level != level {
			continue
		}
		if search != "" && !strings.Contains(e.Message, search) {
			continue
		}
		items = append(items, *e)
	}
	return pagination.New(items, len(items), page), nil
}

func (f *fakeErrorLogRepo) Summary(context.Context) (monitoring.Summary, error) {
	var sum monitoring.Summary
	for _, e := range f.entries {
		if e.ResolvedAt == nil {
			sum.OpenCount++
			sum.TotalOccurrences += int64(e.Occurrences)
			if e.Level == monitoring.LevelPanic {
				sum.PanicCount++
			}
		}
	}
	return sum, nil
}

func (f *fakeErrorLogRepo) Resolve(_ context.Context, id int64, actorID *int64, now time.Time) error {
	for _, e := range f.entries {
		if e.ID == id {
			e.ResolvedAt = &now
			e.ResolvedBy = actorID
			return nil
		}
	}
	return monitoring.ErrNotFound
}

func (f *fakeErrorLogRepo) ClearResolved(context.Context) (int64, error) {
	var kept []*monitoring.ErrorLog
	var removed int64
	for _, e := range f.entries {
		if e.ResolvedAt != nil {
			removed++
			continue
		}
		kept = append(kept, e)
	}
	f.entries = kept
	return removed, nil
}

func TestRecordErrorDeduplicatesAndExtractsPanicStack(t *testing.T) {
	repo := &fakeErrorLogRepo{}
	svc := monitoring.NewService(repo, nil)
	ctx := context.Background()

	svc.RecordError(ctx, errors.New("database timeout"))
	svc.RecordError(ctx, errors.New("database timeout"))

	if len(repo.entries) != 1 {
		t.Fatalf("expected 1 deduplicated entry, got %d", len(repo.entries))
	}
	if repo.entries[0].Occurrences != 2 || repo.entries[0].Level != monitoring.LevelError {
		t.Fatalf("unexpected entry: %+v", repo.entries[0])
	}

	panicErr := &web.PanicError{
		Value: "nil pointer",
		Stack: []byte("goroutine 1 [running]:\nmain.go:42"),
	}
	svc.RecordError(ctx, panicErr)

	if len(repo.entries) != 2 {
		t.Fatalf("expected separate panic entry, got %d", len(repo.entries))
	}
	if repo.entries[1].Level != monitoring.LevelPanic || repo.entries[1].StackTrace == nil || !strings.Contains(*repo.entries[1].StackTrace, "main.go:42") {
		t.Fatalf("expected panic level and stack trace, got %+v", repo.entries[1])
	}

	actor := int64(7)
	if err := svc.ResolveError(ctx, repo.entries[0].ID, &actor); err != nil {
		t.Fatal(err)
	}

	// Same error after resolve creates a fresh open record.
	svc.RecordError(ctx, errors.New("database timeout"))
	if len(repo.entries) != 3 {
		t.Fatalf("expected new entry after resolve, got %d", len(repo.entries))
	}

	cleared, err := svc.ClearResolved(ctx)
	if err != nil || cleared != 1 {
		t.Fatalf("expected 1 cleared resolved entry, got %d (err=%v)", cleared, err)
	}
}

func TestTailDailyLogsReadsNewestFileAndLimitsLines(t *testing.T) {
	dir := t.TempDir()
	oldLog := filepath.Join(dir, "laravel-2026-12-07.log")
	newLog := filepath.Join(dir, "laravel-2026-12-08.log")

	if err := os.WriteFile(oldLog, []byte("old line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newLog, []byte("line 1\n\nline 2\nline 3\nline 4\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	svc := monitoring.NewService(&fakeErrorLogRepo{}, nil).WithLogDir(dir)
	name, lines, err := svc.TailDailyLogs(2)
	if err != nil {
		t.Fatalf("TailDailyLogs failed: %v", err)
	}
	if name != "laravel-2026-12-08.log" {
		t.Fatalf("expected newest log file, got %q", name)
	}
	if len(lines) != 2 || lines[0] != "line 3" || lines[1] != "line 4" {
		t.Fatalf("unexpected tailed lines: %v", lines)
	}
}
