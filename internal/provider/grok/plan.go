package grok

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/jungdosa/QuotaDock/internal/model"
)

const (
	settingsEndpoint = "https://cli-chat-proxy.grok.com/v1/settings"
	settingsTimeout  = 3 * time.Second
	settingsMaxBytes = 64 << 10
	planRefresh      = 6 * time.Hour
	planRetry        = 15 * time.Minute
)

// canonicalGrokPlan maps an official settings tier onto the chip label.
// Anything outside this list stays hidden, including raw enums and account text.
func canonicalGrokPlan(raw string) model.Plan {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 64 || strings.ContainsFunc(raw, unicode.IsControl) {
		return model.PlanUnknown
	}
	key := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '_', '-':
			return -1
		default:
			return r
		}
	}, strings.ToUpper(raw))
	switch key {
	case "SUPERGROKHEAVY", "SUPERHEAVY":
		return "SUPERGROK HEAVY"
	case "SUPERGROKPLUS":
		return "SUPERGROK PLUS"
	case "SUPERGROKLITE":
		return "SUPERGROK LITE"
	case "SUPERGROK":
		return "SUPERGROK"
	case "XPREMIUM+", "XPREMIUMPLUS", "PREMIUM+", "PREMIUMPLUS":
		return "X PREMIUM+"
	case "PLUS":
		return "PLUS"
	case "PREMIUM":
		return "PREMIUM"
	case "SUPER":
		return "SUPER"
	case "ULTRA":
		return "ULTRA"
	case "FREE":
		return "FREE"
	default:
		return model.PlanUnknown
	}
}

func (p *Provider) planLabel(ctx context.Context, credential Credential) model.Plan {
	p.planMu.Lock()
	cached, checked := p.plan, p.planAt
	p.planMu.Unlock()
	if !checked.IsZero() {
		ttl := planRetry
		if cached != model.PlanUnknown {
			ttl = planRefresh
		}
		if time.Since(checked) < ttl {
			return cached
		}
	}
	fetched := p.fetchPlan(ctx, credential)
	p.planMu.Lock()
	defer p.planMu.Unlock()
	p.planAt = time.Now()
	if fetched != model.PlanUnknown {
		p.plan = fetched
	}
	return p.plan
}

func (p *Provider) fetchPlan(ctx context.Context, credential Credential) model.Plan {
	if p.allowURL == nil || !p.allowURL(settingsEndpoint) {
		return model.PlanUnknown
	}
	ctx, cancel := context.WithTimeout(ctx, settingsTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, settingsEndpoint, nil)
	if err != nil {
		return model.PlanUnknown
	}
	request.Header.Set("Authorization", "Bearer "+credential.Key)
	request.Header.Set("Accept", "application/json")
	response, err := p.client.Do(request)
	if err != nil || response == nil || response.Body == nil {
		return model.PlanUnknown
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return model.PlanUnknown
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, settingsMaxBytes+1))
	if err != nil || len(body) == 0 || len(body) > settingsMaxBytes {
		return model.PlanUnknown
	}
	var payload struct {
		Display string `json:"subscription_tier_display"`
		Tier    string `json:"subscription_tier"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return model.PlanUnknown
	}
	if plan := canonicalGrokPlan(payload.Display); plan != model.PlanUnknown {
		return plan
	}
	return canonicalGrokPlan(payload.Tier)
}
