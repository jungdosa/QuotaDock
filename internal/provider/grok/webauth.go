package grok

import (
	"context"
	"net/url"
	"os"
	"strings"

	"github.com/jungdosa/QuotaDock/internal/webview"
)

const (
	signInURL        = "https://grok.com/"
	webContentType   = "application/grpc-web+proto"
	webProfileFolder = "webview-grok"
)

// WebAuth reads the Grok billing call through the embedded browser sign-in.
// The session stays in the WebView2 profile. This code never reads the cookie
// store or copies a bearer token out of the page.
type WebAuth struct {
	userDataDir string
	post        func(context.Context, string, string, []byte) (webview.FetchResult, error)
}

func NewWebAuth(userDataDir string) *WebAuth {
	return &WebAuth{
		userDataDir: userDataDir,
		post: func(ctx context.Context, requestURL, contentType string, body []byte) (webview.FetchResult, error) {
			session := webview.NewSession(userDataDir)
			defer session.Close()
			return session.Post(ctx, requestURL, contentType, body)
		},
	}
}

// ProfileFolder is the directory name under the app data folder, separate
// from the Claude sign-in profile.
func ProfileFolder() string { return webProfileFolder }

// Available reports whether a sign-in profile already exists. It does not
// open a window.
func (w *WebAuth) Available() bool {
	if w == nil || w.userDataDir == "" || !webview.DetectRuntime().Present {
		return false
	}
	info, err := os.Stat(w.userDataDir)
	return err == nil && info.IsDir()
}

// SignIn opens the official Grok page. A chat URL ends the window; closing it
// after signing in is also enough, and the caller reads usage either way.
func (w *WebAuth) SignIn(ctx context.Context) error {
	if w == nil || w.userDataDir == "" {
		return webview.ErrSignInCancelled
	}
	session := webview.NewSession(w.userDataDir)
	defer session.Close()
	// The first page is the logged-out home, so that address alone must not
	// end the window. A later return to grok.com, after the user has been to
	// the X, Google, Apple, or GitHub login host, means the sign-in finished.
	leftHome := false
	return session.SignIn(ctx, signInURL, func(raw string) bool {
		if !grokHost(raw) && raw != "" {
			leftHome = true
		}
		if grokSignedIn(raw) {
			return true
		}
		return leftHome && grokHome(raw)
	})
}

// Fetch posts the same empty billing request the CLI uses, but with the
// browser session's cookies instead of a bearer token.
func (w *WebAuth) Fetch(ctx context.Context) (webview.FetchResult, error) {
	if w == nil || w.post == nil {
		return webview.FetchResult{}, webview.ErrSignInCancelled
	}
	return w.post(ctx, billingEndpoint, webContentType, emptyRequestFrame())
}

// grokSignedIn recognizes the chat application, not the login page and not
// the bare home page. The home page is also where a signed-out visit starts,
// so treating it as success would close the window before the login redirect.
func grokHost(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	return host == "grok.com" || host == "www.grok.com"
}

func grokHome(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || !grokHost(raw) {
		return false
	}
	path := strings.ToLower(strings.TrimSuffix(parsed.Path, "/"))
	if strings.Contains(path, "login") || strings.Contains(path, "sign-in") || strings.Contains(path, "signin") {
		return false
	}
	return path == ""
}

func grokSignedIn(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "grok.com" && host != "www.grok.com" {
		return false
	}
	path := strings.ToLower(strings.TrimSuffix(parsed.Path, "/"))
	if strings.Contains(path, "login") || strings.Contains(path, "sign-in") || strings.Contains(path, "signin") {
		return false
	}
	return path == "/chat" || strings.HasPrefix(path, "/chat/") || path == "/c" || strings.HasPrefix(path, "/c/")
}
