package security

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type BlockIPForm struct {
	IPAddress       string `json:"ip_address"`
	Reason          string `json:"reason"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (f *BlockIPForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IPAddress, rule.Required, rule.Max(64), rule.IP),
		rule.Field(&f.Reason, rule.Required, rule.Max(255)),
		rule.Field(&f.DurationMinutes, rule.Min(0), rule.Max(525600)),
	)
}
