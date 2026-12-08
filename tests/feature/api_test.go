package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/buildinfo"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{
		"app":      buildinfo.Version,
		"commit":   buildinfo.Commit,
		"built_at": buildinfo.BuildTime,
		"laravel":  laravel.Version,
	})
}
