package security

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

const PerPage = 20

var (
	ErrNotFound  = errors.New("security record not found")
	ErrInvalidIP = errors.New("invalid IP address")
)

type BlockIPInput struct {
	IPAddress       string
	Reason          string
	Source          string
	DurationMinutes int
	BlockedBy       *int64
}

type Service struct {
	blocks BlockedIPRepository
	events EventRepository
}

func NewService(blocks BlockedIPRepository, events EventRepository) *Service {
	return &Service{
		blocks: blocks,
		events: events,
	}
}

func (s *Service) ListBlockedIPs(ctx context.Context) ([]BlockedIP, error) {
	return s.blocks.List(ctx)
}

func (s *Service) ListEvents(ctx context.Context, eventType, ip string, page pagination.Page) (*pagination.Paginator[SecurityEvent], error) {
	return s.events.List(ctx, eventType, ip, page)
}

func (s *Service) IsBlocked(ctx context.Context, rawIP string) (bool, BlockedIP, error) {
	ip := normalizeIP(rawIP)
	if ip == "" {
		return false, BlockedIP{}, nil
	}
	b, err := s.blocks.FindActiveByIP(ctx, ip, time.Now().UTC())
	if err != nil {
		if db.IsNotFound(err) || errors.Is(err, ErrNotFound) {
			return false, BlockedIP{}, nil
		}
		return false, BlockedIP{}, err
	}
	return true, b, nil
}

func (s *Service) RecordBlockedHit(ctx context.Context, id int64) {
	_ = s.blocks.IncrementHit(ctx, id)
}

func (s *Service) BlockIP(ctx context.Context, in BlockIPInput) (BlockedIP, error) {
	ip := normalizeIP(in.IPAddress)
	if ip == "" {
		return BlockedIP{}, ErrInvalidIP
	}

	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "Aktivitas mencurigakan"
	}
	source := strings.TrimSpace(in.Source)
	if source == "" {
		source = SourceManual
	}

	var expiresAt *time.Time
	if in.DurationMinutes > 0 {
		t := time.Now().UTC().Add(time.Duration(in.DurationMinutes) * time.Minute)
		expiresAt = &t
	}

	b, err := s.blocks.UpsertBlock(ctx, ip, reason, source, expiresAt, in.BlockedBy)
	if err != nil {
		return BlockedIP{}, err
	}

	evType := EventIPBlocked
	if source == SourceAuto {
		evType = EventAutoBan
	}
	s.RecordEvent(ctx, SecurityEvent{
		EventType: evType,
		IPAddress: ip,
		Method:    "SYSTEM",
		Path:      "/security/block-ip",
		UserID:    in.BlockedBy,
		Detail:    truncatePtr(reason, 255),
	})

	return b, nil
}

func (s *Service) UnblockIP(ctx context.Context, id int64) error {
	return s.blocks.DeleteByID(ctx, id)
}

func (s *Service) RecordEvent(ctx context.Context, ev SecurityEvent) {
	if ev.IPAddress == "" {
		ev.IPAddress = "unknown"
	}
	if ev.Path == "" {
		ev.Path = "/"
	}
	if len(ev.Path) > 255 {
		ev.Path = ev.Path[:255]
	}
	if len(ev.Method) > 12 {
		ev.Method = ev.Method[:12]
	}

	slog.WarnContext(ctx, "security event",
		"event_type", ev.EventType,
		"ip", ev.IPAddress,
		"method", ev.Method,
		"path", ev.Path,
	)
	_ = s.events.Create(ctx, &ev)
}

func (s *Service) RecordStrikeAndMaybeBan(
	ctx context.Context,
	rawIP, eventType, method, path, ua, detail string,
	userID *int64,
	threshold int,
	banDuration time.Duration,
	countedEvents ...string,
) bool {
	ip := normalizeIP(rawIP)
	if ip == "" {
		ip = strings.TrimSpace(rawIP)
	}

	s.RecordEvent(ctx, SecurityEvent{
		EventType: eventType,
		IPAddress: ip,
		Method:    method,
		Path:      path,
		UserID:    userID,
		UserAgent: truncatePtr(ua, 255),
		Detail:    truncatePtr(detail, 255),
	})

	if threshold <= 0 || ip == "" || net.ParseIP(ip) == nil {
		return false
	}

	types := countedEvents
	if len(types) == 0 {
		types = []string{eventType}
	}
	since := time.Now().UTC().Add(-10 * time.Minute)
	count, err := s.events.CountRecentByIP(ctx, ip, since, types...)
	if err != nil || count < threshold {
		return false
	}

	_, err = s.BlockIP(ctx, BlockIPInput{
		IPAddress:       ip,
		Reason:          fmt.Sprintf("Auto-ban (%d pelanggaran %s dalam 10 menit)", count, eventType),
		Source:          SourceAuto,
		DurationMinutes: max(1, int(banDuration.Minutes())),
	})
	return err == nil
}

func normalizeIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	parsed := net.ParseIP(raw)
	if parsed == nil {
		return ""
	}
	return parsed.String()
}

func truncatePtr(s string, maxLen int) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	return &s
}
