package ui

import (
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/jungdosa/QuotaDock/internal/model"
)

func TestCompactAccountAliasesRenderAndRefreshAcrossFamilies(t *testing.T) {
	for _, ids := range [][]model.ProviderID{
		model.ClaudeAccountIDs(), model.CodexAccountIDs(), model.GrokAccountIDs(),
	} {
		t.Run(string(ids[0]), func(t *testing.T) {
			v, w := newTestView(t)
			defer w.Close()
			cfg := v.config
			cfg.ShowClaude, cfg.ShowCodex, cfg.ShowGrok = false, false, false
			cfg.ShowAGGemini, cfg.ShowAGClaude = false, false
			switch ids[0] {
			case model.ProviderClaude:
				cfg.ShowClaude, cfg.ShowClaudeAuth, cfg.ClaudeAccounts = true, true, 2
			case model.ProviderCodex:
				cfg.ShowCodex, cfg.CodexAccounts = true, 2
			case model.ProviderGrok:
				cfg.ShowGrok, cfg.GrokAccounts = true, 2
			}
			cfg.AccountLabels = map[string]string{string(ids[0]): "업무", string(ids[1]): "개인"}
			v.SetConfig(cfg)
			v.SetState(ViewState{Lanes: []LaneState{
				{Provider: ids[0], Status: model.StatusConnected, Rows: []UsageRowState{{Label: "Weekly", Percent: 25}}},
				{Provider: ids[1], Status: model.StatusConnected, Rows: []UsageRowState{{Label: "Weekly", Percent: 50}}},
			}})
			v.Show(CompactScreen)
			w.Resize(v.MinimumSize(CompactScreen))
			if len(v.compactCache.accountHeaders) != 2 {
				t.Fatal("expected both account headers")
			}
			for i, want := range []string{"업무", "개인"} {
				header := v.compactCache.accountHeaders[i]
				if header.accountID == nil || header.accountID.Text != want || header.label.Text != v.visibleLanes()[i].Name {
					t.Fatalf("header %d lost its account name or alias: %+v", i, header)
				}
				if ink, found := phase3WHeaderInk(w.Canvas().Capture(), v.Compact, header.accountID, v.colors.Background); !found || ink == 0 {
					t.Fatalf("alias %d was clipped or not rasterized", i)
				}
			}
			if path := os.Getenv("QUOTADOCK_COMPACT_LABEL_CAPTURE"); path != "" && ids[0] == model.ProviderGrok {
				file, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, w.Canvas().Capture())
				closeErr := file.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
			before := v.compactCache
			cfg = v.config
			cfg.AccountLabels = map[string]string{string(ids[0]): "업무", string(ids[1]): "보조"}
			v.SetConfig(cfg)
			if v.compactCache == before || v.compactCache.accountHeaders[1].accountID.Text != "보조" {
				t.Fatal("renamed alias was not refreshed in compact mode")
			}
			cfg = v.config
			cfg.AccountLabels = nil
			v.SetConfig(cfg)
			if v.compactCache.accountHeaders[1].accountID != nil {
				t.Fatal("cleared alias remained visible")
			}
			cfg = v.config
			cfg.ClaudeAccounts, cfg.CodexAccounts, cfg.GrokAccounts = 1, 1, 1
			cfg.ShowClaudeAuth = false
			cfg.AccountLabels = map[string]string{string(ids[0]): "숨김"}
			v.SetConfig(cfg)
			if len(v.compactCache.accountHeaders) != 0 {
				t.Fatal("single account unexpectedly displayed a group header")
			}
		})
	}
}

func TestCompactLongAccountAliasFitsFixedWidth(t *testing.T) {
	v, w := newTestView(t)
	defer w.Close()
	header := v.makeCompactAccountHeader("Claude Auth", strings.Repeat("가", 100))
	if header.row.MinSize().Width > CompactWidth-CompactPaddingLeft-CompactPaddingRight {
		t.Fatalf("long alias widened compact content: %v", header.row.MinSize())
	}
	if header.accountID == nil || !strings.HasSuffix(header.accountID.Text, "…") {
		t.Fatal("long alias was not shortened with an ellipsis")
	}
}
