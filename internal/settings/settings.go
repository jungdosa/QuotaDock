// Package settings owns the versioned, non-secret QuotaDock configuration.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jungdosa/QuotaDock/internal/i18n"
	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/security"
)

const (
	CurrentSchemaVersion       = 8
	MaxFileSize          int64 = 256 << 10
)

// Language remains a distinct public string type so settings.json keeps its
// stable wire representation. Supported locale constants live in i18n.
type Language string

// LanguageSystem is a settings-only choice rather than a concrete locale.
const LanguageSystem Language = "system"

type DateTimeFormat string

const (
	Format12HourDate    DateTimeFormat = "12h-date"
	Format12HourDateDay DateTimeFormat = "12h-date-day"
	Format24HourDate    DateTimeFormat = "24h-date"
	Format24HourDateDay DateTimeFormat = "24h-date-day"
)

type Theme string

const (
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
	ThemeSystem Theme = "system"
)

type UsageMode string

const (
	UsageUsed      UsageMode = "used"
	UsageRemaining UsageMode = "remaining"
)

type DisplayMode string

const (
	ModeNormal  DisplayMode = "normal"
	ModeCompact DisplayMode = "compact"
	ModeNano    DisplayMode = "nano"
)

func NextDisplayMode(mode DisplayMode) DisplayMode {
	switch mode {
	case ModeNormal:
		return ModeCompact
	case ModeCompact:
		return ModeNano
	default:
		return ModeNormal
	}
}

type Config struct {
	SchemaVersion   int               `json:"schemaVersion"`
	Language        Language          `json:"language"`
	DateTimeFormat  DateTimeFormat    `json:"dateTimeFormat"`
	Theme           Theme             `json:"theme"`
	UsageMode       UsageMode         `json:"usageMode"`
	RefreshSeconds  int               `json:"refreshSeconds"`
	WarningsEnabled bool              `json:"warningsEnabled"`
	WarningPercent  float64           `json:"warningPercent"`
	DangerPercent   float64           `json:"dangerPercent"`
	WarningColor    string            `json:"warningColor"`
	DangerColor     string            `json:"dangerColor"`
	ProviderColors  map[string]string `json:"providerColors"`
	// AccountLabels are optional, user-authored display aliases. QuotaDock
	// never derives them from credentials, tokens, or account email addresses.
	AccountLabels map[string]string `json:"accountLabels,omitempty"`
	// LaneOrder is the user's own top-to-bottom provider order. It names whole
	// provider groups rather than individual usage rows, so one entry moves a
	// provider's entire block in every display mode at once. A partial list is
	// completed from the shipped order rather than rejected: a file written
	// before this key, or one naming a provider a later build dropped, has to
	// keep working.
	LaneOrder      []string `json:"laneOrder,omitempty"`
	ShowClaude     bool     `json:"showClaude"`
	ShowClaudeAuth bool     `json:"showClaudeAuth"`
	// ClaudeAccounts is how many Claude accounts are shown, one to five. A file
	// from before this key has zero here and is read from ShowClaudeAuth, and
	// ShowClaudeAuth is written back as "at least two" so a build that only
	// knows two accounts still sees the second one.
	ClaudeAccounts int `json:"claudeAccounts,omitempty"`
	CodexAccounts  int `json:"codexAccounts,omitempty"`
	// GrokAccounts is how many Grok accounts are shown, one to five. The first
	// can use the CLI or Auth. Each further account is its own Auth sign-in.
	GrokAccounts int  `json:"grokAccounts,omitempty"`
	ShowCodex    bool `json:"showCodex"`
	ShowAGGemini bool `json:"showAGGemini"`
	ShowAGClaude bool `json:"showAGClaude"`
	// ShowGrok defaults to off: the lane would only report "sign in" noise
	// for users without the Grok CLI, and existing screens stay unchanged.
	ShowGrok bool `json:"showGrok"`
	// Per-provider paid-credit visibility. Claude has no credit feed yet, but
	// the toggle is wired so the surface lights up the moment data exists.
	ShowClaudeCredits bool `json:"showClaudeCredits"`
	ShowCodexCredits  bool `json:"showCodexCredits"`
	// ConnectionMethods records which sign-in route the user picked per
	// provider, keyed by provider id. An absent entry means "the provider's
	// default", so configs written before this key keep behaving exactly as
	// they did. Validation drops unknown providers and unknown methods rather
	// than failing the load: a stale value must never lock someone out.
	ConnectionMethods map[string]string `json:"connectionMethods"`
	AutoStart         bool              `json:"autoStart"`
	// StartMinimized controls whether a launch at Windows startup goes straight
	// to the tray. It defaults to false: a widget the user asked to start with
	// Windows should be on screen, and the old always-hidden behaviour left
	// people wondering whether the app had started at all.
	StartMinimized bool `json:"startMinimized"`
	// NanoVertical turns the nano readout on its side: the provider cards stack
	// downwards and the title bar becomes a strip down the right edge, for
	// parking the widget against the side of a screen rather than along the top.
	// It is off by default, so nano looks exactly as it always has until asked.
	NanoVertical     bool        `json:"nanoVertical,omitempty"`
	AlwaysOnTop      bool        `json:"alwaysOnTop"`
	ShowInTaskbar    bool        `json:"showInTaskbar"`
	PromoteTrayIcon  bool        `json:"promoteTrayIcon"`
	DisplayMode      DisplayMode `json:"displayMode"`
	WindowX          int         `json:"windowX,omitempty"`
	WindowY          int         `json:"windowY,omitempty"`
	WindowPositioned bool        `json:"windowPositioned,omitempty"`
}

// Default provider hues follow the official brand-logo icons so the icon and
// its resting meter read as one colour: Claude orange, Codex gray, AG Gemini
// violet, AG Claude slate. A second Claude account also defaults to slate:
// it shares the Claude mark, and the first pick on a real second account was
// the muted tone that keeps it from competing with the primary lane's orange.
// (An earlier draft banned warm provider hues; that reservation was withdrawn
// when defaults were matched to the logos.)
func Default() Config {
	return Config{SchemaVersion: CurrentSchemaVersion, Language: LanguageSystem, DateTimeFormat: Format12HourDate, Theme: ThemeLight, UsageMode: UsageUsed, RefreshSeconds: 300, WarningsEnabled: true, WarningPercent: 80, DangerPercent: 90, WarningColor: "amber", DangerColor: "red", ProviderColors: map[string]string{"claude": "orange", "claude-auth": "slate", "claude-3": "teal", "claude-4": "indigo", "claude-5": "purple", "codex": "gray", "codex-2": "teal", "codex-3": "indigo", "codex-4": "purple", "codex-5": "sky", "antigravity": "slate", "antigravity-gemini": "violet", "grok": "sky", "grok-2": "teal", "grok-3": "indigo", "grok-4": "purple", "grok-5": "slate"}, LaneOrder: DefaultLaneOrder(), ShowClaude: true, ShowClaudeAuth: false, ClaudeAccounts: 1, CodexAccounts: 1, ShowCodex: true, ShowAGGemini: true, ShowAGClaude: true, ShowGrok: false, GrokAccounts: 1, ShowClaudeCredits: true, ShowCodexCredits: true, ShowInTaskbar: true, PromoteTrayIcon: true, DisplayMode: ModeCompact}
}

const MaxAccountLabelRunes = 20

var accountLabelProviderIDs = map[string]struct{}{
	"claude": {}, "claude-auth": {}, "claude-3": {}, "claude-4": {}, "claude-5": {}, "codex": {}, "codex-2": {}, "codex-3": {}, "codex-4": {}, "codex-5": {}, "grok": {}, "grok-2": {}, "grok-3": {}, "grok-4": {}, "grok-5": {},
}

// NormalizeAccountLabel keeps user aliases short and single-line. It never
// reads or invents identity data; an empty result means the UI uses its stable
// Claude/Claude CLI/Claude Auth fallback labels.
func NormalizeAccountLabel(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var output strings.Builder
	output.Grow(min(len(value), MaxAccountLabelRunes*utf8.UTFMax))
	count := 0
	spacePending := false
	for _, valueRune := range value {
		if unicode.IsControl(valueRune) {
			continue
		}
		if unicode.IsSpace(valueRune) {
			spacePending = output.Len() > 0
			continue
		}
		if count >= MaxAccountLabelRunes {
			break
		}
		if spacePending {
			output.WriteByte(' ')
			count++
			spacePending = false
			if count >= MaxAccountLabelRunes {
				break
			}
		}
		output.WriteRune(valueRune)
		count++
	}
	return strings.TrimSpace(output.String())
}

// Connection method identifiers as persisted in ConnectionMethods. The UI owns
// which of these each provider actually offers; this package only keeps the
// stored value structurally sane.
const (
	ConnectionMethodCLI   = "cli"
	ConnectionMethodAuth  = "auth"
	ConnectionMethodIDE   = "ide"
	ConnectionMethodOther = "other"
)

var connectionMethodIDs = map[string]struct{}{
	ConnectionMethodCLI:   {},
	ConnectionMethodAuth:  {},
	ConnectionMethodIDE:   {},
	ConnectionMethodOther: {},
}

var connectionProviderIDs = map[string]struct{}{
	"claude": {}, "claude-auth": {}, "claude-3": {}, "claude-4": {}, "claude-5": {}, "codex": {}, "codex-2": {}, "codex-3": {}, "codex-4": {}, "codex-5": {}, "antigravity": {}, "grok": {}, "grok-2": {}, "grok-3": {}, "grok-4": {}, "grok-5": {},
}

// IsConnectionMethodID reports whether a stored method identifier is one this
// build understands.
func IsConnectionMethodID(value string) bool {
	_, ok := connectionMethodIDs[value]
	return ok
}

// MaxClaudeAccounts is the most Claude accounts one window shows. The count
// is the only thing that changes between three and five; every account past
// the second is another entry in the same lists.
const MaxClaudeAccounts = 5

// ClaudeAccountIDs lists the provider ids of the Claude accounts in order.
// The first two keep the names they always had, because every file written
// so far keys the second account's label, colour and sign-in route on them.
func ClaudeAccountIDs() []string {
	ids := model.ClaudeAccountIDs()
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}

// DefaultLaneOrder is the order QuotaDock has always drawn its providers in,
// and the fallback that completes any partial list. Antigravity appears once:
// its Gemini and Claude readings are one provider group that moves together,
// even though the nano screen draws them as two cells.
func DefaultLaneOrder() []string {
	return []string{"claude", "claude-auth", "claude-3", "claude-4", "claude-5", "codex", "codex-2", "codex-3", "codex-4", "codex-5", "antigravity", "grok", "grok-2", "grok-3", "grok-4", "grok-5"}
}

var laneOrderIDs = func() map[string]struct{} {
	ids := make(map[string]struct{}, 5)
	for _, id := range DefaultLaneOrder() {
		ids[id] = struct{}{}
	}
	return ids
}()

// NormalizeLaneOrder always answers with the complete provider set. Unknown
// and repeated names are dropped, and anything the list left out is appended
// in the shipped order, so callers can walk the result without first checking
// that the user's file mentioned every provider.
func NormalizeLaneOrder(order []string) []string {
	seen := make(map[string]struct{}, len(laneOrderIDs))
	out := make([]string, 0, len(laneOrderIDs))
	for _, id := range order {
		if _, known := laneOrderIDs[id]; !known {
			continue
		}
		if _, repeated := seen[id]; repeated {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, id := range DefaultLaneOrder() {
		if _, placed := seen[id]; placed {
			continue
		}
		// A Claude account the file does not name yet goes in beside the
		// Claude accounts it does name, not at the end of the list. A user who
		// arranged two accounts and then added a third would otherwise find it
		// below Grok, away from the group it belongs to.
		if family := model.AccountFamily(model.ProviderID(id)); family != "" {
			if at := lastFamilyAccount(out, family); at >= 0 {
				out = append(out[:at+1], append([]string{id}, out[at+1:]...)...)
				continue
			}
		}
		out = append(out, id)
	}
	return out
}

func isClaudeAccountID(id string) bool {
	for _, account := range ClaudeAccountIDs() {
		if id == account {
			return true
		}
	}
	return false
}

// lastClaudeAccount is the index of the last Claude account in order, or -1.
func lastClaudeAccount(order []string) int {
	at := -1
	for index, id := range order {
		if isClaudeAccountID(id) {
			at = index
		}
	}
	return at
}

func (c Config) Validated() Config {
	defaults := Default()
	c.SchemaVersion = CurrentSchemaVersion
	if c.Language != LanguageSystem && !i18n.IsSupported(i18n.Language(c.Language)) {
		c.Language = defaults.Language
	}
	switch c.DateTimeFormat {
	case Format12HourDate, Format12HourDateDay, Format24HourDate, Format24HourDateDay:
	default:
		c.DateTimeFormat = defaults.DateTimeFormat
	}
	switch c.Theme {
	case ThemeLight, ThemeDark, ThemeSystem:
	default:
		c.Theme = defaults.Theme
	}
	switch c.UsageMode {
	case UsageUsed, UsageRemaining:
	default:
		c.UsageMode = defaults.UsageMode
	}
	switch c.DisplayMode {
	case ModeNormal, ModeCompact, ModeNano:
	default:
		c.DisplayMode = defaults.DisplayMode
	}
	c.RefreshSeconds = security.ClampInt(c.RefreshSeconds, 15, 86400)
	c.WarningPercent = security.ClampFloat(c.WarningPercent, 1, 99)
	c.DangerPercent = security.ClampFloat(c.DangerPercent, 1, 99)
	if c.DangerPercent <= c.WarningPercent {
		if c.WarningPercent >= 99 {
			c.WarningPercent = 98
			c.DangerPercent = 99
		} else {
			c.DangerPercent = c.WarningPercent + 1
		}
	}
	if !security.IsPaletteID(c.WarningColor) {
		c.WarningColor = defaults.WarningColor
	}
	if !security.IsPaletteID(c.DangerColor) {
		c.DangerColor = defaults.DangerColor
	}
	output := make(map[string]string, len(defaults.ProviderColors))
	for provider, fallback := range defaults.ProviderColors {
		value := c.ProviderColors[provider]
		if !security.IsPaletteID(value) {
			value = fallback
		}
		output[provider] = value
	}
	c.ProviderColors = output
	if len(c.AccountLabels) > 0 {
		labels := make(map[string]string, len(c.AccountLabels))
		for provider, value := range c.AccountLabels {
			if _, known := accountLabelProviderIDs[provider]; !known {
				continue
			}
			if label := NormalizeAccountLabel(value); label != "" {
				labels[provider] = label
			}
		}
		if len(labels) == 0 {
			labels = nil
		}
		c.AccountLabels = labels
	} else {
		c.AccountLabels = nil
	}
	// The count says how many Claude accounts show. The older two-account flag
	// can only raise it to two, which is how a file from before the count is
	// read; every control that lowers the count sets the count itself. That reads a file from
	// before the count correctly, and it keeps the one path that still sets the
	// flag on its own — the button that adds a second account — from being
	// undone by validation. The flag is then rewritten from the count so a
	// build that only knows two accounts still sees the second one.
	if c.ClaudeAccounts < 1 {
		c.ClaudeAccounts = 1
	}
	if c.ShowClaudeAuth && c.ClaudeAccounts < 2 {
		c.ClaudeAccounts = 2
	}
	c.ClaudeAccounts = min(MaxClaudeAccounts, c.ClaudeAccounts)
	c.ShowClaudeAuth = c.ClaudeAccounts >= 2
	c.CodexAccounts = max(1, min(MaxCodexAccounts, c.CodexAccounts))
	c.GrokAccounts = max(1, min(MaxGrokAccounts, c.GrokAccounts))
	c.LaneOrder = NormalizeLaneOrder(c.LaneOrder)
	// Drop entries this build cannot honor instead of rejecting the file: a
	// method removed in a later version, or a provider that no longer exists,
	// must degrade to the provider default rather than block startup.
	if len(c.ConnectionMethods) > 0 {
		methods := make(map[string]string, len(c.ConnectionMethods))
		for provider, method := range c.ConnectionMethods {
			if _, known := connectionProviderIDs[provider]; !known {
				continue
			}
			if !IsConnectionMethodID(method) {
				continue
			}
			methods[provider] = method
		}
		if len(methods) == 0 {
			methods = nil
		}
		c.ConnectionMethods = methods
	} else {
		c.ConnectionMethods = nil
	}
	return c
}

func Decode(reader io.Reader) (Config, error) {
	var data json.RawMessage
	if err := security.DecodeJSONLimited(reader, MaxFileSize, &data); err != nil {
		return Default(), err
	}
	config := Default()
	if err := json.Unmarshal(data, &config); err != nil {
		return Default(), err
	}
	var taskbar struct {
		HideTaskbar   *bool        `json:"hideTaskbar"`
		ShowInTaskbar *bool        `json:"showInTaskbar"`
		DisplayMode   *DisplayMode `json:"displayMode"`
		Compact       *bool        `json:"compact"`
	}
	if err := json.Unmarshal(data, &taskbar); err != nil {
		return Default(), err
	}
	switch {
	case taskbar.ShowInTaskbar != nil:
		config.ShowInTaskbar = *taskbar.ShowInTaskbar
	case taskbar.HideTaskbar != nil:
		config.ShowInTaskbar = !*taskbar.HideTaskbar
	default:
		config.ShowInTaskbar = Default().ShowInTaskbar
	}
	switch {
	case taskbar.DisplayMode != nil:
		config.DisplayMode = *taskbar.DisplayMode
	case taskbar.Compact != nil && *taskbar.Compact:
		config.DisplayMode = ModeCompact
	default:
		config.DisplayMode = ModeNormal
	}
	return config.Validated(), nil
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), fmt.Errorf("open settings: %w", err)
	}
	defer file.Close()
	return Decode(file)
}

func Save(path string, config Config) error {
	data, err := json.MarshalIndent(config.Validated(), "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	if int64(len(data)) > MaxFileSize {
		return errors.New("encoded settings exceed size limit")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".quotadock-settings-*")
	if err != nil {
		return fmt.Errorf("create temporary settings: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return fmt.Errorf("protect temporary settings: %w", err)
	}
	if _, err := io.Copy(temp, bytes.NewReader(data)); err != nil {
		temp.Close()
		return fmt.Errorf("write temporary settings: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("sync temporary settings: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary settings: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}
