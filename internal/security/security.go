// Package security contains validation and redaction shared by core packages.
package security

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"regexp"
	"strings"
)

const DefaultMaxJSONSize int64 = 1 << 20

var (
	emailPattern = regexp.MustCompile(`(?i)\b[a-z0-9.!#$%&'*+/=?^_{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+\b`)
	authPattern  = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*)(?:bearer\s+)?[^\s,;"'}]+`)
	jsonSecret   = regexp.MustCompile(`(?i)("(?:access[_-]?token|refresh[_-]?token|csrf(?:[_-]?token)?|cookie|password|api[_-]?key)"\s*:\s*")[^"]*(")`)
	pairSecret   = regexp.MustCompile(`(?i)\b(access[_-]?token|refresh[_-]?token|csrf(?:[_-]?token)?|cookie|password|api[_-]?key|token)\s*=\s*[^\s,;&]+`)
	bearer       = regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]+`)
	// Go module paths carry an "@version" suffix that the email pattern happily
	// swallows: "fyne.io/fyne/v2@v2.8.0" reads as a local part, an @, and a domain.
	// Stack traces are full of those, and redacting them leaves a crash log unreadable.
	moduleVersion = regexp.MustCompile(`^v[0-9]+([.][0-9]+)*(-[0-9A-Za-z.-]+)?([+][0-9A-Za-z.-]+)?$`)
)

func MaskSecrets(value string) string {
	value = jsonSecret.ReplaceAllString(value, `${1}[REDACTED]${2}`)
	value = authPattern.ReplaceAllString(value, `${1}[REDACTED]`)
	value = pairSecret.ReplaceAllStringFunc(value, func(match string) string {
		if index := strings.Index(match, "="); index >= 0 {
			return match[:index+1] + "[REDACTED]"
		}
		return "[REDACTED]"
	})
	value = bearer.ReplaceAllString(value, "Bearer [REDACTED]")
	return emailPattern.ReplaceAllStringFunc(value, func(match string) string {
		if isModulePath(match) {
			return match
		}
		return "[REDACTED_EMAIL]"
	})
}

// isModulePath reports whether an email-shaped match is really a Go module path
// with a version suffix. Requiring both a slash before the @ and a semver-looking
// version after it keeps real addresses redacted: no reachable domain is "v2.8.0".
func isModulePath(match string) bool {
	at := strings.LastIndex(match, "@")
	if at < 0 {
		return false
	}
	return strings.Contains(match[:at], "/") && moduleVersion.MatchString(match[at+1:])
}

// External URL matching is boundary-aware suffix matching, so allowing
// github.com also allows its *.github.com subdomains.
var officialDomains = []string{"anthropic.com", "claude.ai", "claude.com", "openai.com", "chatgpt.com", "google.com", "github.com", "x.ai"}
var providerRequestHosts = map[string]struct{}{
	"api.anthropic.com":       {},
	"grok.com":                {},
	"cli-chat-proxy.grok.com": {},
	"platform.claude.com":     {},
}

// Exact-host matching, unlike officialDomains. github.com is required because a
// release asset's browser_download_url is served from github.com itself; the
// githubusercontent hosts are the CDN targets it redirects to.
var updateRequestHosts = map[string]struct{}{
	"api.github.com":                       {},
	"github.com":                           {},
	"objects.githubusercontent.com":        {},
	"release-assets.githubusercontent.com": {},
}

// authWebNavigationDomains are the domains an embedded auth WebView may
// navigate to while the user signs in. Suffix matching admits the login and
// Cloudflare-challenge subdomains claude.ai bounces through; it never widens
// to where credentials are sent, which stays the exact-host fetch allowlist.
var authWebNavigationDomains = []string{"claude.ai", "anthropic.com", "grok.com", "x.ai", "x.com", "twitter.com", "google.com", "apple.com", "github.com"}

// authWebFetchHosts are the exact hosts the hidden auth fetch may call. This
// is the credentialed surface, so it is a closed set, not suffix-matched.
var authWebFetchHosts = map[string]struct{}{
	"claude.ai": {},
	"grok.com":  {},
}

// IsAllowedAuthWebNavigationURL gates where the visible sign-in WebView may
// navigate. It is deliberately separate from IsAllowedProviderRequestURL
// (credential fetches) and IsAllowedUpdateURL (updates), both of which stay
// unchanged: a login flow visits more hosts than it ever sends secrets to.
func IsAllowedAuthWebNavigationURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	if port := parsed.Port(); port != "" && port != "443" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || net.ParseIP(host) != nil {
		return false
	}
	for _, domain := range authWebNavigationDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// IsAllowedAuthWebFetchURL gates the hidden, in-session fetch that reads usage
// from the account API. Exact-host only: this is the credentialed request.
func IsAllowedAuthWebFetchURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	if port := parsed.Port(); port != "" && port != "443" {
		return false
	}
	_, allowed := authWebFetchHosts[strings.ToLower(parsed.Hostname())]
	return allowed
}

func IsAllowedExternalURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || net.ParseIP(host) != nil {
		return false
	}
	if port := parsed.Port(); port != "" && port != "443" {
		return false
	}
	for _, domain := range officialDomains {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

// IsAllowedProviderRequestURL is intentionally narrower than the browser URL
// allowlist. Provider credentials may only be sent to exact audited hosts.
func IsAllowedProviderRequestURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	if parsed.Port() != "" && parsed.Port() != "443" {
		return false
	}
	_, allowed := providerRequestHosts[strings.ToLower(parsed.Hostname())]
	return allowed
}

// IsAllowedUpdateURL is only for update checks and downloads that carry no
// credentials. Never use it for requests that send credentials.
func IsAllowedUpdateURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	if parsed.Port() != "" && parsed.Port() != "443" {
		return false
	}
	_, allowed := updateRequestHosts[strings.ToLower(parsed.Hostname())]
	return allowed
}

var palette = map[string]struct{}{"white": {}, "slate": {}, "gray": {}, "red": {}, "orange": {}, "amber": {}, "yellow": {}, "lime": {}, "green": {}, "emerald": {}, "teal": {}, "cyan": {}, "sky": {}, "blue": {}, "indigo": {}, "violet": {}, "purple": {}}

func IsPaletteID(id string) bool { _, ok := palette[id]; return ok }
func PaletteIDs() []string {
	return []string{"white", "slate", "gray", "red", "orange", "amber", "yellow", "lime", "green", "emerald", "teal", "cyan", "sky", "blue", "indigo", "violet", "purple"}
}

func DecodeJSONLimited(reader io.Reader, maxBytes int64, destination any) error {
	if maxBytes <= 0 {
		return errors.New("maximum JSON size must be positive")
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	decoder := json.NewDecoder(limited)
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode JSON: %w", err)
	}
	if limited.N <= 0 {
		return fmt.Errorf("JSON exceeds %d bytes", maxBytes)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values are not allowed")
		}
		return fmt.Errorf("decode trailing JSON: %w", err)
	}
	return nil
}

func ClampInt(value, minimum, maximum int) int {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
func ClampFloat(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
