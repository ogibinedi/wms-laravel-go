package security

import "time"

const (
	SourceManual = "manual"
	SourceAuto   = "auto"

	EventLoginFailed    = "LOGIN_FAILED"
	EventLoginThrottled = "LOGIN_THROTTLED"
	EventIPBlocked      = "IP_BLOCKED"
	EventAutoBan        = "AUTO_BAN"
	EventWAFSQLi        = "WAF_SQLI"
	EventWAFXSS         = "WAF_XSS"
	EventWAFTraversal   = "WAF_TRAVERSAL"
	EventWAFProbe       = "WAF_PROBE"
	EventRBACDenied     = "RBAC_DENIED"
	EventBodyTooLarge   = "BODY_TOO_LARGE"
)

var AllEventTypes = []string{
	EventWAFSQLi,
	EventWAFXSS,
	EventWAFTraversal,
	EventWAFProbe,
	EventAutoBan,
	EventIPBlocked,
	EventLoginFailed,
	EventLoginThrottled,
	EventRBACDenied,
	EventBodyTooLarge,
}

type UserRef struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (UserRef) TableName() string { return "users" }

type BlockedIP struct {
	ID        int64      `json:"id"`
	IPAddress string     `json:"ip_address"`
	Reason    string     `json:"reason"`
	Source    string     `json:"source" db:",default"`
	HitCount  int64      `json:"hit_count" db:",default"`
	ExpiresAt *time.Time `json:"expires_at"`
	BlockedBy *int64     `json:"blocked_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Blocker *UserRef `json:"blocker,omitzero" model:"belongs_to,foreign_key=blocked_by"`
}

func (b BlockedIP) IsActive(now time.Time) bool {
	return b.ExpiresAt == nil || b.ExpiresAt.After(now)
}

type SecurityEvent struct {
	ID        int64     `json:"id"`
	EventType string    `json:"event_type"`
	IPAddress string    `json:"ip_address"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	UserID    *int64    `json:"user_id"`
	UserAgent *string   `json:"user_agent"`
	Detail    *string   `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Actor *UserRef `json:"actor,omitzero" model:"belongs_to,foreign_key=user_id"`
}
