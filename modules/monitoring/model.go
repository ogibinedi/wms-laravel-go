package monitoring

import "time"

const (
	PerPage = 20

	LevelError = "error"
	LevelPanic = "panic"

	SourceHTTP   = "http"
	SourceSystem = "system"
)

type UserRef struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (UserRef) TableName() string { return "users" }

type ErrorLog struct {
	ID          int64      `json:"id"`
	Fingerprint string     `json:"fingerprint"`
	Level       string     `json:"level" db:",default"`
	Source      string     `json:"source" db:",default"`
	ErrorType   string     `json:"error_type"`
	Message     string     `json:"message"`
	StackTrace  *string    `json:"stack_trace"`
	Method      *string    `json:"method"`
	Path        *string    `json:"path"`
	IPAddress   *string    `json:"ip_address"`
	RequestID   *string    `json:"request_id"`
	UserID      *int64     `json:"user_id"`
	Occurrences int        `json:"occurrences" db:",default"`
	LastSeenAt  time.Time  `json:"last_seen_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	ResolvedBy  *int64     `json:"resolved_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Actor    *UserRef `json:"actor,omitzero" model:"belongs_to,foreign_key=user_id"`
	Resolver *UserRef `json:"resolver,omitzero" model:"belongs_to,foreign_key=resolved_by"`
}

type Summary struct {
	OpenCount        int64 `json:"open_count"`
	TotalOccurrences int64 `json:"total_occurrences"`
	PanicCount       int64 `json:"panic_count"`
	RecentCount      int64 `json:"last_24h_count"`
}
