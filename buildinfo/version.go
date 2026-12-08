package buildinfo

// Overridden at link time via -ldflags "-X app/buildinfo.Version=...".
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)
