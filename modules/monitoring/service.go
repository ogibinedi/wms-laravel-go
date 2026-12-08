package monitoring

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"context"

	"go.laravel.com/date"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
	"app/modules/shared"
)

const (
	defaultLogDir = "storage/logs"
	maxStackBytes = 16384
	maxTailBytes  = 64 * 1024
)

var ErrNotFound = errors.New("error log not found")

type Service struct {
	repo   ErrorLogRepository
	cache  shared.Cache
	logDir string
}

func NewService(repo ErrorLogRepository, c shared.Cache) *Service {
	if c == nil {
		c = shared.NoopCache{}
	}
	return &Service{
		repo:   repo,
		cache:  c,
		logDir: defaultLogDir,
	}
}

func (s *Service) WithLogDir(dir string) *Service {
	if strings.TrimSpace(dir) != "" {
		s.logDir = dir
	}
	return s
}

func (s *Service) RecordError(ctx context.Context, err error) {
	if err == nil {
		return
	}

	level := LevelError
	var stackPtr *string
	var pe *web.PanicError
	if errors.As(err, &pe) {
		level = LevelPanic
		if len(pe.Stack) > 0 {
			stack := string(pe.Stack)
			if len(stack) > maxStackBytes {
				stack = stack[:maxStackBytes]
			}
			stackPtr = &stack
		}
	}

	errorType := truncateString(fmt.Sprintf("%T", err), 120)
	message := strings.TrimSpace(err.Error())
	if message == "" {
		message = errorType
	}

	source := SourceSystem
	var methodPtr, pathPtr, ipPtr, reqIDPtr *string
	var userID *int64

	if r, ok := ctx.(*web.Request); ok && r != nil {
		source = SourceHTTP
		method := truncateString(r.Method, 12)
		path := truncateString(r.URL.Path, 255)
		ip := truncateString(r.IP(), 64)
		reqID := truncateString(r.ID(), 64)
		if method != "" {
			methodPtr = &method
		}
		if path != "" {
			pathPtr = &path
		}
		if ip != "" {
			ipPtr = &ip
		}
		if reqID != "" {
			reqIDPtr = &reqID
		}
		userID = models.ActorID(r)
	}

	pathKey := ""
	if pathPtr != nil {
		pathKey = *pathPtr
	}

	now := safeNow(ctx)
	entry := ErrorLog{
		Fingerprint: computeFingerprint(level, source, errorType, pathKey, message),
		Level:       level,
		Source:      source,
		ErrorType:   errorType,
		Message:     message,
		StackTrace:  stackPtr,
		Method:      methodPtr,
		Path:        pathPtr,
		IPAddress:   ipPtr,
		RequestID:   reqIDPtr,
		UserID:      userID,
		Occurrences: 1,
		LastSeenAt:  now,
	}

	_ = s.repo.RecordOrIncrement(ctx, &entry)
}

func (s *Service) ListErrors(ctx context.Context, status, level, search string, page pagination.Page) (*pagination.Paginator[ErrorLog], error) {
	return s.repo.List(ctx, status, level, search, page)
}

func (s *Service) Summary(ctx context.Context) (Summary, error) {
	return s.repo.Summary(ctx)
}

func (s *Service) ResolveError(ctx context.Context, id int64, actorID *int64) error {
	return s.repo.Resolve(ctx, id, actorID, safeNow(ctx))
}

func (s *Service) ClearResolved(ctx context.Context) (int64, error) {
	return s.repo.ClearResolved(ctx)
}

func (s *Service) FlushCache(ctx context.Context) error {
	return s.cache.Flush(ctx)
}

func (s *Service) TailDailyLogs(limit int) (string, []string, error) {
	if limit <= 0 {
		limit = 80
	}

	entries, err := os.ReadDir(s.logDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil, nil
		}
		return "", nil, err
	}

	var logFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "laravel-") && strings.HasSuffix(name, ".log") {
			logFiles = append(logFiles, name)
		}
	}
	if len(logFiles) == 0 {
		return "", nil, nil
	}

	sort.Sort(sort.Reverse(sort.StringSlice(logFiles)))
	newest := logFiles[0]
	fullPath := filepath.Join(s.logDir, newest)

	f, err := os.Open(fullPath)
	if err != nil {
		return newest, nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return newest, nil, err
	}

	var offset int64
	if info.Size() > maxTailBytes {
		offset = info.Size() - maxTailBytes
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return newest, nil, err
		}
	}

	raw, err := io.ReadAll(f)
	if err != nil {
		return newest, nil, err
	}

	text := string(raw)
	if offset > 0 {
		if idx := strings.IndexByte(text, '\n'); idx >= 0 {
			text = text[idx+1:]
		}
	}

	rawLines := strings.Split(text, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, line)
	}

	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}

	return newest, lines, nil
}

func computeFingerprint(level, source, errorType, path, message string) string {
	firstLine, _, _ := strings.Cut(message, "\n")
	firstLine = strings.TrimSpace(firstLine)
	if len(firstLine) > 200 {
		firstLine = firstLine[:200]
	}

	payload := strings.Join([]string{level, source, errorType, path, firstLine}, "|")
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

func truncateString(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}

func safeNow(ctx context.Context) (now time.Time) {
	defer func() {
		if recover() != nil || now.IsZero() {
			now = time.Now().UTC()
		}
	}()
	return date.Now(ctx)
}
