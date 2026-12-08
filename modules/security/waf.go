package security

import (
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/web"
)

type WAFMatch struct {
	EventType string
	Detail    string
}

var (
	probePathPatterns = []string{
		"/.env",
		"/.git",
		"/.svn",
		"/.htaccess",
		"/wp-admin",
		"/wp-login",
		"/wp-content",
		"/phpmyadmin",
		"/pma",
		"/xmlrpc.php",
		"/etc/passwd",
		"/proc/self",
		"/cgi-bin/",
		"/boaform",
	}

	traversalPatterns = []string{
		"../",
		"..\\",
		"%2e%2e/",
		"%2e%2e\\",
		"..%2f",
		"..%5c",
		"%00",
	}

	sqliRegex = regexp.MustCompile(`(?i)(\bunion\s+(all\s+)?select\b|\bselect\b.{0,40}\bfrom\b|\b(or|and)\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+|'\s*(or|and)\s+'[^']*'\s*=\s*'|;\s*(drop|delete|truncate|alter)\s+(table|database)\b|\b(sleep|benchmark)\s*\(|\bwaitfor\s+delay\b|\binformation_schema\b|\bload_file\s*\(|\binto\s+(outfile|dumpfile)\b|\bextractvalue\s*\()`)

	xssRegex = regexp.MustCompile(`(?i)(<\s*script\b|</\s*script\s*>|\bjavascript\s*:|\bvbscript\s*:|\bon(error|load|mouseover|focus|click|submit|toggle)\s*=|\bdocument\.(cookie|domain|write)\b|<\s*iframe\b|<\s*object\b|<\s*embed\b|<\s*svg\b[^>]*\bon\w+\s*=)`)
)

// InspectRequest evaluates the URL path, raw query, and query parameter values
// against high-confidence attack signatures without flagging normal WMS strings.
func InspectRequest(r *web.Request) *WAFMatch {
	rawURI := strings.ToLower(r.URL.RequestURI())
	pathLower := strings.ToLower(r.URL.Path)

	if strings.ContainsRune(pathLower, '\x00') || strings.ContainsRune(rawURI, '\x00') {
		return &WAFMatch{EventType: EventWAFTraversal, Detail: "Null byte in URL"}
	}

	for _, p := range traversalPatterns {
		if strings.Contains(rawURI, p) {
			return &WAFMatch{EventType: EventWAFTraversal, Detail: "Path traversal sequence: " + p}
		}
	}

	for _, p := range probePathPatterns {
		if strings.HasPrefix(pathLower, p) || strings.Contains(pathLower, p) {
			return &WAFMatch{EventType: EventWAFProbe, Detail: "Sensitive path probe: " + p}
		}
	}

	candidates := collectInspectCandidates(r.URL.Path, r.URL.RawQuery, r.URL.Query())
	for _, sample := range candidates {
		if sqliRegex.MatchString(sample) {
			return &WAFMatch{EventType: EventWAFSQLi, Detail: "SQL injection pattern detected"}
		}
		if xssRegex.MatchString(sample) {
			return &WAFMatch{EventType: EventWAFXSS, Detail: "XSS payload pattern detected"}
		}
	}

	return nil
}

func collectInspectCandidates(path, rawQuery string, values url.Values) []string {
	out := make([]string, 0, len(values)+2)
	if decodedPath, err := url.PathUnescape(path); err == nil {
		out = append(out, decodedPath)
	} else {
		out = append(out, path)
	}
	if rawQuery != "" {
		out = append(out, rawQuery)
		if decoded, err := url.QueryUnescape(rawQuery); err == nil {
			out = append(out, decoded)
		}
	}
	for k, vals := range values {
		out = append(out, k)
		out = append(out, vals...)
	}
	return out
}
