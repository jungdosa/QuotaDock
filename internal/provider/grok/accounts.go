package grok

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/process"
)

// authAccount is one Grok sign-in beyond the first. It reads usage through its
// own browser profile and never touches the CLI credential.
type authAccount struct {
	id    model.ProviderID
	web   *WebAuth
	state *model.StateMachine
	group process.Group[model.UsageSnapshot]
	now   func() time.Time
	mu    sync.Mutex
}

func (p *Provider) ensureAccounts() {
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	if p.accounts != nil {
		return
	}
	p.accounts = make(map[model.ProviderID]*authAccount, len(model.GrokAccountIDs())-1)
	for _, id := range model.GrokAccountIDs() {
		if id == model.ProviderGrok {
			continue
		}
		p.accounts[id] = &authAccount{id: id, state: model.NewStateMachine(), now: time.Now}
	}
}

// SetAccountWebAuth attaches the browser profile for an account past the first.
func (p *Provider) SetAccountWebAuth(id model.ProviderID, web *WebAuth) {
	if model.GrokAccountIndex(id) < 2 {
		return
	}
	p.ensureAccounts()
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	if account := p.accounts[id]; account != nil {
		account.mu.Lock()
		account.web = web
		account.mu.Unlock()
	}
}

// SetAccountCount chooses how many Grok accounts refresh. One keeps the
// original lane. Further accounts appear only while the count includes them.
func (p *Provider) SetAccountCount(count int) {
	if count < 1 {
		count = 1
	}
	if count > len(model.GrokAccountIDs()) {
		count = len(model.GrokAccountIDs())
	}
	p.sourceMu.Lock()
	p.accountCount = count
	p.sourceMu.Unlock()
}

func (p *Provider) accountLimit() int {
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	if p.accountCount < 1 {
		return 1
	}
	return p.accountCount
}

// WebAuthFor returns the sign-in profile for a Grok account. The first account
// uses the profile attached with SetWebAuth.
func (p *Provider) WebAuthFor(id model.ProviderID) *WebAuth {
	if id == model.ProviderGrok || id == "" {
		return p.webAuth()
	}
	p.ensureAccounts()
	p.sourceMu.Lock()
	account := p.accounts[id]
	p.sourceMu.Unlock()
	if account == nil {
		return nil
	}
	account.mu.Lock()
	defer account.mu.Unlock()
	return account.web
}

// AdditionalProviders exposes Grok accounts past the first while the count
// includes them. Each one is an Auth session in its own browser profile.
func (p *Provider) AdditionalProviders() map[model.ProviderID]model.Provider {
	p.ensureAccounts()
	limit := p.accountLimit()
	if limit < 2 {
		return nil
	}
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	additional := make(map[model.ProviderID]model.Provider)
	for id, account := range p.accounts {
		if model.GrokAccountIndex(id) >= 2 && model.GrokAccountIndex(id) <= limit {
			additional[id] = account
		}
	}
	return additional
}

func (a *authAccount) Inspect(context.Context) model.ConnectionState {
	a.mu.Lock()
	web := a.web
	a.mu.Unlock()
	if web != nil && web.Available() {
		return a.set(model.StatusConnected, model.ErrNone, "")
	}
	return a.set(model.StatusLoggedOut, model.ErrNotLoggedIn, "error.not_logged_in")
}

func (a *authAccount) set(status model.ConnectionStatus, code model.ErrorCode, key string) model.ConnectionState {
	state := model.ConnectionState{Status: status, Error: code, ErrorKey: key, Source: model.SourceWebSignIn}
	a.state.Set(state)
	return state
}

func (a *authAccount) Refresh(ctx context.Context) (model.UsageSnapshot, error) {
	return a.group.Do(ctx, func() (model.UsageSnapshot, error) {
		a.mu.Lock()
		web := a.web
		now := a.now
		a.mu.Unlock()
		if now == nil {
			now = time.Now
		}
		if web == nil {
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrNotLoggedIn, Key: "error.not_logged_in"}
		}
		result, err := web.Fetch(ctx)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return model.UsageSnapshot{}, model.SafeError{Code: model.ErrTimeout, Key: "error.timeout"}
			}
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
		}
		if result.Status == http.StatusUnauthorized || result.Status == http.StatusForbidden {
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrNotLoggedIn, Key: "error.not_logged_in"}
		}
		if result.Status != 0 && (result.Status < http.StatusOK || result.Status >= http.StatusMultipleChoices) {
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
		}
		snapshot, err := snapshotFromBillingBody([]byte(result.Body), now())
		if err != nil {
			return model.UsageSnapshot{}, err
		}
		snapshot.Provider = a.id
		return snapshot, nil
	})
}

func (a *authAccount) Reconnect(ctx context.Context) (model.UsageSnapshot, error) {
	return a.Refresh(ctx)
}

func (a *authAccount) Close() error {
	a.state.Set(model.ConnectionState{Status: model.StatusClosed})
	return nil
}

func snapshotFromBillingBody(body []byte, now time.Time) (model.UsageSnapshot, error) {
	frames, err := decodeGRPCWebFrames(body)
	if errors.Is(err, errGRPCWebEmptyBody) {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrNotLoggedIn, Key: "error.not_logged_in"}
	}
	if err != nil {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrInvalidResponse, Key: "error.invalid_response"}
	}
	dataFrames := 0
	for _, frame := range frames {
		if !frame.Trailer {
			dataFrames++
		}
	}
	for _, frame := range frames {
		if frame.Trailer {
			continue
		}
		snapshot, normalizeErr := normalizeBilling(frame.Payload, now, dataFrames)
		if normalizeErr != nil {
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrInvalidResponse, Key: "error.invalid_response"}
		}
		return snapshot, nil
	}
	return model.UsageSnapshot{}, model.SafeError{Code: model.ErrInvalidResponse, Key: "error.invalid_response"}
}
