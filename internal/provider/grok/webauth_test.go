package grok

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/webview"
)

func TestLiveGrokAuthFetch(t *testing.T) {
	if os.Getenv("QUOTADOCK_LIVE_GROK_AUTH") != "1" {
		t.Skip("set QUOTADOCK_LIVE_GROK_AUTH=1 to read usage from the Auth session")
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "QuotaDock", ProfileFolder())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	result, err := NewWebAuth(dir).Fetch(ctx)
	if err != nil {
		t.Fatalf("auth fetch: %v", err)
	}
	snapshot, parseErr := snapshotFromBillingBody([]byte(result.Body), time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC))
	t.Logf("status=%d bytes=%d plan=%q limits=%d parse=%v", result.Status, len(result.Body), snapshot.Plan, len(snapshot.Limits), parseErr)
	if parseErr != nil || len(snapshot.Limits) == 0 {
		t.Fatal("auth session did not return a usage window")
	}
}

func TestLiveGrokSignInWindow(t *testing.T) {
	if os.Getenv("QUOTADOCK_LIVE_GROK_SIGNIN") != "1" {
		t.Skip("set QUOTADOCK_LIVE_GROK_SIGNIN=1 to open the Grok sign-in window")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "QuotaDock", ProfileFolder())
	if os.Getenv("LOCALAPPDATA") == "" {
		dir = filepath.Join(home, "AppData", "Local", "QuotaDock", ProfileFolder())
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	err = NewWebAuth(dir).SignIn(ctx)
	t.Logf("signin err=%v", err)
}

func TestGrokSignedInRecognizesChatAndNotLogin(t *testing.T) {
	for _, raw := range []string{"https://grok.com/chat", "https://grok.com/chat/abc", "https://www.grok.com/c/123"} {
		if !grokSignedIn(raw) {
			t.Fatalf("not signed in: %s", raw)
		}
	}
	for _, raw := range []string{"https://grok.com/", "https://grok.com/sign-in", "https://accounts.x.ai/sign-in", "https://grok.com/login"} {
		if grokSignedIn(raw) {
			t.Fatalf("wrongly signed in: %s", raw)
		}
	}
}

func TestAuthModeReadsBillingWithoutTheCLICredential(t *testing.T) {
	body := fixture(t, "grok-billing-week.bin")
	provider := New(httpClientFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("Auth mode called the CLI billing client")
		return nil, nil
	}), filepathMissing(t))
	provider.now = func() time.Time { return time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC) }
	provider.SetSourceMode("auth")
	provider.SetWebAuth(&WebAuth{post: func(context.Context, string, string, []byte) (webview.FetchResult, error) {
		return webview.FetchResult{Status: 200, Body: string(body)}, nil
	}})
	if state := provider.Inspect(context.Background()); state.Status != model.StatusLoggedOut || state.Source != model.SourceWebSignIn {
		t.Fatalf("inspect before a profile = %+v", state)
	}
	snapshot, err := provider.Refresh(context.Background())
	if err != nil || snapshot.Plan != model.PlanUnknown || len(snapshot.Limits) != 1 || snapshot.Limits[0].UsedPercent != 0 {
		t.Fatalf("snapshot = %+v, err = %v", snapshot, err)
	}
}

func TestAuthModeReportsUnauthorizedAsLoggedOut(t *testing.T) {
	provider := New(nil, filepathMissing(t))
	provider.SetSourceMode("auth")
	provider.SetWebAuth(&WebAuth{post: func(context.Context, string, string, []byte) (webview.FetchResult, error) {
		return webview.FetchResult{Status: 401, Body: "no"}, nil
	}})
	_, err := provider.Refresh(context.Background())
	var safe model.SafeError
	if !errors.As(err, &safe) || safe.Code != model.ErrNotLoggedIn {
		t.Fatalf("error = %v", err)
	}
}

func filepathMissing(t *testing.T) string {
	t.Helper()
	return t.TempDir() + "/missing-auth.json"
}
