package grok

import (
	"context"
	"testing"
	"time"

	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/webview"
)

func TestExtraGrokAccountsStayHiddenUntilTheCountIncludesThem(t *testing.T) {
	provider := New(nil, filepathMissing(t))
	provider.SetAccountWebAuth(model.ProviderGrok2, &WebAuth{post: func(context.Context, string, string, []byte) (webview.FetchResult, error) {
		return webview.FetchResult{Status: 200, Body: string(fixture(t, "grok-billing-week.bin"))}, nil
	}})
	if extra := provider.AdditionalProviders(); extra != nil {
		t.Fatalf("one account exposed %d extras", len(extra))
	}
	provider.SetAccountCount(2)
	extra := provider.AdditionalProviders()
	account := extra[model.ProviderGrok2]
	if account == nil || extra[model.ProviderGrok3] != nil {
		t.Fatalf("accounts = %v", extra)
	}
	account.(*authAccount).now = func() time.Time { return time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC) }
	snapshot, err := account.Refresh(context.Background())
	if err != nil || snapshot.Provider != model.ProviderGrok2 || len(snapshot.Limits) != 1 {
		t.Fatalf("snapshot = %+v, err = %v", snapshot, err)
	}
}
