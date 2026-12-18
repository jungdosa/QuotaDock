// Package grok reads the official Grok CLI credential and queries the
// first-party Grok billing endpoint without rotating or exposing that token.
package grok

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/process"
	shared "github.com/jungdosa/QuotaDock/internal/provider"
	"github.com/jungdosa/QuotaDock/internal/security"
)

const (
	billingEndpoint  = "https://grok.com/grok_api_v2.GrokBuildBilling/GetGrokCreditsConfig"
	requestTimeout   = 10 * time.Second
	maxResponseBytes = 1 << 20
)

type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type Provider struct {
	client         HTTPClient
	credentialPath string
	endpoint       string
	allowURL       func(string) bool
	state          *model.StateMachine
	group          process.Group[model.UsageSnapshot]
	now            func() time.Time
	planMu         sync.Mutex
	plan           model.Plan
	planAt         time.Time
	sourceMu       sync.Mutex
	sourceMode     string
	web            *WebAuth
	accounts       map[model.ProviderID]*authAccount
	accountCount   int
}

func New(client HTTPClient, credentialPath string) *Provider {
	if client == nil {
		client = &http.Client{
			Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	if credentialPath == "" {
		credentialPath = DefaultCredentialPath()
	}
	return &Provider{
		client:         client,
		credentialPath: credentialPath,
		endpoint:       billingEndpoint,
		allowURL:       security.IsAllowedProviderRequestURL,
		state:          model.NewStateMachine(),
		now:            time.Now,
		plan:           model.PlanUnknown,
	}
}

// SetWebAuth attaches the embedded sign-in. Nil leaves Auth unable to connect.
func (p *Provider) SetWebAuth(web *WebAuth) {
	p.sourceMu.Lock()
	p.web = web
	p.sourceMu.Unlock()
}

// SetSourceMode selects CLI or Auth. Anything other than "auth" stays on the
// CLI credential, which is what every existing installation uses.
func (p *Provider) SetSourceMode(value string) {
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	if value == "auth" {
		p.sourceMode = "auth"
		return
	}
	p.sourceMode = "cli"
}

func (p *Provider) authSelected() bool {
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	return p.sourceMode == "auth"
}

func (p *Provider) webAuth() *WebAuth {
	p.sourceMu.Lock()
	defer p.sourceMu.Unlock()
	return p.web
}

func (p *Provider) Inspect(ctx context.Context) model.ConnectionState {
	if p.authSelected() {
		return p.inspectAuth()
	}
	_, err := LoadCredential(p.credentialPath)
	switch {
	case errors.Is(err, shared.ErrNotLoggedIn):
		return p.set(model.StatusLoggedOut, model.ErrNotLoggedIn, "error.not_logged_in")
	case errors.Is(err, errCredentialInvalid):
		return p.set(model.StatusError, model.ErrInvalidResponse, "error.invalid_response")
	case err != nil:
		return p.set(model.StatusError, model.ErrUnavailable, "error.unavailable")
	default:
		return p.set(model.StatusConnected, model.ErrNone, "")
	}
}

func (p *Provider) set(status model.ConnectionStatus, code model.ErrorCode, key string) model.ConnectionState {
	state := model.ConnectionState{
		Status:   status,
		Error:    code,
		ErrorKey: key,
		Source:   "Grok CLI",
	}
	p.state.Set(state)
	return state
}

func (p *Provider) inspectAuth() model.ConnectionState {
	web := p.webAuth()
	if web != nil && web.Available() {
		return p.setAuth(model.StatusConnected, model.ErrNone, "")
	}
	return p.setAuth(model.StatusLoggedOut, model.ErrNotLoggedIn, "error.not_logged_in")
}

func (p *Provider) setAuth(status model.ConnectionStatus, code model.ErrorCode, key string) model.ConnectionState {
	state := model.ConnectionState{
		Status:   status,
		Error:    code,
		ErrorKey: key,
		Source:   model.SourceWebSignIn,
	}
	p.state.Set(state)
	return state
}

func (p *Provider) Refresh(ctx context.Context) (model.UsageSnapshot, error) {
	return p.group.Do(ctx, func() (model.UsageSnapshot, error) {
		if p.authSelected() {
			return p.fetchAuth(ctx)
		}
		credential, err := LoadCredential(p.credentialPath)
		if err != nil {
			return model.UsageSnapshot{}, credentialSafeError(err)
		}
		return p.fetch(ctx, credential)
	})
}

func credentialSafeError(err error) error {
	switch {
	case errors.Is(err, shared.ErrNotLoggedIn):
		return model.SafeError{Code: model.ErrNotLoggedIn, Key: "error.not_logged_in"}
	case errors.Is(err, errCredentialInvalid):
		return model.SafeError{Code: model.ErrInvalidResponse, Key: "error.invalid_response"}
	default:
		return model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
}

func (p *Provider) fetch(ctx context.Context, credential Credential) (model.UsageSnapshot, error) {
	if !p.allowURL(p.endpoint) {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(emptyRequestFrame()))
	if err != nil {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	request.Header.Set("Authorization", "Bearer "+credential.Key)
	request.Header.Set("Accept", "*/*")
	request.Header.Set("Content-Type", "application/grpc-web+proto")
	request.Header.Set("x-grpc-web", "1")
	request.Header.Set("x-user-agent", "connect-es/2.1.1")
	request.Header.Set("Origin", "https://grok.com")
	request.Header.Set("Referer", "https://grok.com/?_s=usage")
	request.Header.Set("User-Agent", "QuotaDock")

	response, err := p.client.Do(request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return model.UsageSnapshot{}, model.SafeError{Code: model.ErrTimeout, Key: "error.timeout"}
		}
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	if response == nil || response.Body == nil {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrUnavailable, Key: "error.unavailable"}
	}
	if len(body) > maxResponseBytes {
		return model.UsageSnapshot{}, model.SafeError{Code: model.ErrInvalidResponse, Key: "error.invalid_response"}
	}
	snapshot, err := snapshotFromBillingBody(body, p.now())
	if err != nil {
		return model.UsageSnapshot{}, err
	}
	snapshot.Plan = p.planLabel(ctx, credential)
	return snapshot, nil
}

func (p *Provider) fetchAuth(ctx context.Context) (model.UsageSnapshot, error) {
	web := p.webAuth()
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
	snapshot, err := snapshotFromBillingBody([]byte(result.Body), p.now())
	if err != nil {
		return model.UsageSnapshot{}, err
	}
	if credential, credErr := LoadCredential(p.credentialPath); credErr == nil {
		snapshot.Plan = p.planLabel(ctx, credential)
	}
	return snapshot, nil
}

func (p *Provider) Reconnect(ctx context.Context) (model.UsageSnapshot, error) {
	return p.Refresh(ctx)
}

func (p *Provider) Close() error {
	p.state.Set(model.ConnectionState{Status: model.StatusClosed})
	return nil
}

var _ model.Provider = (*Provider)(nil)
