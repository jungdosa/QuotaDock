package ui

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/jungdosa/QuotaDock/internal/i18n"
	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/settings"
)

type normalBodyView struct {
	signature    string
	columnHeader *fyne.Container
	usageHeader  *canvas.Text
	resetHeader  *canvas.Text
	headers      []normalHeaderView
	statuses     []*canvas.Text
	rows         []normalUsageView
	dividers     []*canvas.Rectangle
	groups       []laneGroupSpan
}

type normalHeaderView struct {
	icon      *canvas.Image
	name      *canvas.Text
	plan      *canvas.Text
	credits   *canvas.Text
	accountID *canvas.Text
}

type normalUsageView struct {
	row           *fyne.Container
	meterStack    *fyne.Container
	label         *canvas.Text
	meter         *SegmentedMeter
	resetBar      *SlimProgressBar
	percent       *canvas.Text
	percentSymbol *canvas.Text
	until         *canvas.Text
	resetAt       []*canvas.Text
}

type compactBodyView struct {
	signature      string
	labelWidth     float32
	columnHeader   *fyne.Container
	usageHeader    *canvas.Text
	resetHeader    *canvas.Text
	accountHeaders []compactAccountHeaderView
	statuses       []*canvas.Text
	rows           []compactUsageView
	dividers       []*canvas.Rectangle
	groups         []laneGroupSpan
}

type compactAccountHeaderView struct {
	row       *fyne.Container
	label     *canvas.Text
	accountID *canvas.Text
}

type compactUsageView struct {
	row         *fyne.Container
	background  *canvas.Rectangle
	icon        *canvas.Image
	label       *canvas.Text
	meter       *SegmentedMeter
	reset       *SlimProgressBar
	percent     *fyne.Container
	number      *canvas.Text
	symbol      *canvas.Text
	resetUntil  *canvas.Text
	resetRegion *TooltipRegion
}

type nanoBodyView struct {
	signature string
	cells     []nanoCellView
}

type nanoCellView struct {
	background *canvas.Rectangle
	icon       *canvas.Image
	rows       []nanoUsageView
}

type nanoUsageView struct {
	label  *canvas.Text
	bar    *SlimProgressBar
	reset  *SlimProgressBar
	region *TooltipRegion
}

type nanoCellState struct {
	key       string
	name      string
	kind      ProviderIconKind
	connected bool
	rows      []nanoUsageState
}

type nanoUsageState struct {
	label     string
	row       UsageRowState
	available bool
}

type connectionView struct {
	id     model.ProviderID
	name   *canvas.Text
	status *canvas.Text
	dot    *canvas.Circle
	detail *canvas.Text
	// detailMore is the second detail line, shown only when the facts do
	// not fit one; detailWidth is the room the lines were given.
	detailMore   *canvas.Text
	detailWidth  float32
	methods      []connectionMethodView
	methodRow    *fyne.Container
	panel        *fyne.Container
	panelView    connectionPanelView
	panelOpen    bool
	testButton   *SmallButton
	reconnect    *SmallButton
	helpButton   *SmallButton
	addButton    *SmallButton
	removeButton *SmallButton
	labelText    *canvas.Text
	labelEntry   *widget.Entry
	labelRow     *fyne.Container
	actionRow    *fyne.Container
}

type connectionMethod string

const (
	connectionMethodCLI   connectionMethod = "cli"
	connectionMethodAuth  connectionMethod = "auth"
	connectionMethodIDE   connectionMethod = "ide"
	connectionMethodOther connectionMethod = "other"
)

type connectionMethodView struct {
	method connectionMethod
	button *ConnectionMethodButton
}

type connectionPanelSelection struct {
	provider model.ProviderID
	method   connectionMethod
}

type connectionPanelView struct {
	object       fyne.CanvasObject
	rescanButton *SmallButton
	docsButton   *SmallButton
	closeButton  *SmallButton
	copyButtons  []*SmallButton
	authButton   *SmallButton
}

const (
	claudeInstallURL     = "https://code.claude.com/docs/en/quickstart"
	codexInstallURL      = "https://developers.openai.com/codex/cli/"
	claudeOAuthTokenEnv  = "CLAUDE_CODE_OAUTH_TOKEN"
	claudeInstallCommand = "npm install -g @anthropic-ai/claude-code"
	codexInstallCommand  = "npm install -g @openai/codex"
	claudeSearchPaths    = `PATH · %USERPROFILE%\.local\bin · %LOCALAPPDATA%\Programs\Claude`
	codexSearchPaths     = `PATH · %LOCALAPPDATA%\Programs\OpenAI\Codex\bin`
	grokInstallURL       = "https://docs.x.ai/docs/grok-build"
	grokInstallCommand   = "winget install xAI.GrokBuild"
	// Grok is read from the CLI credential file rather than a located
	// executable, so the search hint names the file the app actually reads.
	grokSearchPaths        = `%USERPROFILE%\.grok\auth.json`
	connectionMethodDotGap = float32(10)
)

func (v *View) renderCurrentScreen() {
	switch v.screen {
	case CompactScreen:
		v.renderCompactBody()
	case NanoScreen:
		v.renderNanoBody()
	case SettingsScreen:
		v.renderConnectionSettings()
	default:
		v.renderNormalBody()
	}
}

func (v *View) syncNormalBody() {
	if v.normalBody == nil {
		return
	}
	lanes := v.visibleLanes()
	now := time.Now()
	// The columns are settled before the signature is taken: the signature
	// counts how many lines a reset time wraps to, which depends on the width of
	// the column it wraps into. Sizing the columns during the rebuild instead
	// left the next signature disagreeing with the one that produced the rows,
	// and every state update threw the widget cache away.
	normalRowColumns = normalRowColumnsWith(v.normalLabelWidth(lanes), v.normalResetWidth())
	signature := v.normalBodySignature(lanes, now)
	if v.normalCache == nil || v.normalCache.signature != signature {
		v.rebuildNormalBody(lanes, now, signature)
		return
	}
	v.updateUsageColumnHeaders()

	headerIndex, statusIndex, rowIndex := 0, 0, 0
	for _, lane := range lanes {
		v.updateNormalHeader(v.normalCache.headers[headerIndex], lane)
		headerIndex++
		if len(lane.Rows) == 0 {
			setCanvasText(v.normalCache.statuses[statusIndex], v.laneStatusText(lane), v.colors.Secondary)
			statusIndex++
			continue
		}
		for _, row := range lane.Rows {
			v.updateNormalUsage(v.normalCache.rows[rowIndex], lane, row, now)
			rowIndex++
		}
	}
}

func (v *View) rebuildNormalBody(lanes []LaneState, now time.Time, signature string) {
	cache := &normalBodyView{signature: signature}
	columnHeader, usageHeader, resetHeader := v.makeNormalColumnHeader()
	cache.columnHeader = columnHeader
	cache.usageHeader = usageHeader
	cache.resetHeader = resetHeader
	if v.normalHeaderWrap != nil {
		v.normalHeaderWrap.Objects = []fyne.CanvasObject{columnHeader}
		v.normalHeaderWrap.Refresh()
	}
	objects := make([]fyne.CanvasObject, 0, len(lanes)*2)
	for laneIndex, lane := range lanes {
		// Separate provider groups with the same thin line compact mode uses,
		// so the lane boundaries read the same way in every display mode. The
		// window body alone gives the line extra room beneath it; compact keeps
		// its rows tight.
		if laneIndex > 0 {
			divider, line := v.makeProviderGroupDivider()
			cache.dividers = append(cache.dividers, line)
			objects = append(objects, container.New(layout.NewCustomPaddedLayout(0, NormalDividerGapBelow, 0, 0), divider))
		}
		// The span starts at the header, not the divider: the divider belongs
		// between two groups, and counting it into the one below would make the
		// gap above a group answer as that group during a drag.
		first := len(objects)
		header, handles := v.makeLaneHeader(lane)
		cache.headers = append(cache.headers, handles)
		objects = append(objects, header)
		if len(lane.Rows) == 0 {
			status, text := v.makeNormalStatusRow(lane)
			cache.statuses = append(cache.statuses, text)
			objects = append(objects, status)
			cache.groups = append(cache.groups, laneGroupSpan{id: string(lane.Provider), first: first, last: len(objects) - 1})
			continue
		}
		for _, row := range lane.Rows {
			object, handles := v.makeNormalUsageRow(lane, row, now)
			cache.rows = append(cache.rows, handles)
			objects = append(objects, object)
		}
		cache.groups = append(cache.groups, laneGroupSpan{id: string(lane.Provider), first: first, last: len(objects) - 1})
	}
	v.normalBody.Objects = objects
	v.normalCache = cache
	v.normalBody.Refresh()
}

func (v *View) makeNormalColumnHeader() (*fyne.Container, *canvas.Text, *canvas.Text) {
	// Centre each caption inside its own column so "Remaining" sits over the
	// meters and "Reset" over the reset times.
	usage := textLabel(v.usageColumnHeaderText(), UsageHeaderTextSize, v.colors.Secondary, false, false)
	usage.Alignment = fyne.TextAlignCenter
	reset := textLabel(v.text(i18n.KeyResetsAt), UsageHeaderTextSize, v.colors.Secondary, false, false)
	reset.Alignment = fyne.TextAlignCenter
	columns := container.New(
		NewColumnLayout(normalRowColumns, NormalRowGap, UsageHeaderRowHeight),
		layout.NewSpacer(),
		usage,
		reset,
	)
	return v.headerStrip(columns, 12, 12), usage, reset
}

// headerStrip paints a caption row on the titlebar tone across the full window
// width, merging the captions into the header block instead of leaving a band
// of body background between the titlebar and the tinted rows.
func (v *View) headerStrip(columns fyne.CanvasObject, padLeft, padRight float32) *fyne.Container {
	background := canvas.NewRectangle(v.colors.TitleBottom)
	return container.NewStack(background, container.New(layout.NewCustomPaddedLayout(0, 0, padLeft, padRight), columns))
}

func (v *View) normalBodySignature(lanes []LaneState, now time.Time) string {
	var signature strings.Builder
	for _, lane := range lanes {
		hasPlan := lane.Plan != model.PlanUnknown && lane.Plan != ""
		fmt.Fprintf(&signature, "lane:%q:plan=%t:credits=%t:id=%q:rows=%d|", lane.Provider, hasPlan, v.laneCreditsVisible(lane), accountLabel(v.config, lane.Provider), len(lane.Rows))
		if len(lane.Rows) == 0 {
			fmt.Fprintf(&signature, "connected=%t|", lane.Status == model.StatusConnected)
		}
		for _, row := range lane.Rows {
			_, resetAt := resetStrings(row, now, v.config, v.SystemLanguage)
			resetLines := wrapMonospace(resetAt, normalRowColumns[2], NormalMetaTextSize)
			fmt.Fprintf(&signature, "row:%q:%q:%d:reset-lines=%d|", row.Label, row.DisplayLabel, row.WindowMinutes, len(resetLines))
		}
	}
	return signature.String()
}

func (v *View) makeLaneHeader(lane LaneState) (fyne.CanvasObject, normalHeaderView) {
	// The provider name is the strongest label in the row group: slightly larger
	// and in the full text colour, while row labels stay a shade lighter. The
	// brand mark leads it, the same mark compact puts in front of that group's
	// rows, so a provider is introduced the same way in both modes.
	icon := NewProviderIcon(laneIconKind(lane), v.config.Theme)
	name := textLabel(lane.Name, LaneHeaderTextSize, v.colors.Text, true, false)
	handles := normalHeaderView{icon: icon, name: name}
	objects := []fyne.CanvasObject{
		container.NewCenter(icon),
		container.New(layout.NewCustomPaddedLayout(0, 0, LaneHeaderIconGap, 0), name),
	}
	if typedID := accountLabel(v.config, lane.Provider); typedID != "" {
		handles.accountID = textLabel(typedID, PlanChipTextSize, v.colors.Text, true, false)
		box := canvas.NewRectangle(v.colors.CardBorder)
		box.CornerRadius = 7
		chip := container.NewStack(box, container.New(layout.NewCustomPaddedLayout(PlanChipPaddingY, PlanChipPaddingY, PlanChipPaddingX, PlanChipPaddingX), container.NewCenter(handles.accountID)))
		objects = append(objects, container.New(layout.NewCustomPaddedLayout(0, 0, LaneHeaderChipGap, 0), chip))
	}
	if lane.Plan != model.PlanUnknown && lane.Plan != "" {
		handles.plan = textLabel(string(lane.Plan), PlanChipTextSize, v.colors.PlanChipText, true, false)
		chipBackground := canvas.NewRectangle(v.colors.PlanChip)
		chipBackground.CornerRadius = 7
		chip := container.NewStack(chipBackground, container.New(layout.NewCustomPaddedLayout(PlanChipPaddingY, PlanChipPaddingY, PlanChipPaddingX, PlanChipPaddingX), container.NewCenter(handles.plan)))
		// Hold a 6px gap between the provider name and its plan chip by padding
		// the chip, so the header keeps its expected two-object structure.
		objects = append(objects, container.New(layout.NewCustomPaddedLayout(0, 0, LaneHeaderChipGap, 0), chip))
	}
	if v.laneCreditsVisible(lane) {
		// The paid extra-usage balance sits as quiet meta text after the plan
		// chip; providers without credit reporting render nothing here.
		handles.credits = textLabel(v.creditsText(lane.Credits), CreditsTextSize, v.colors.Secondary, false, false)
		objects = append(objects, container.New(layout.NewCustomPaddedLayout(0, 0, LaneHeaderChipGap, 0), handles.credits))
	}
	return container.NewHBox(objects...), handles
}

// creditsDisplayEnabled gates the whole paid-credit surface: the lane-header
// meta text, the CONNECTIONS detail entry, and the Settings toggles. The
// existing Claude OAuth usage response and Codex pipeline both report credits,
// so the shared surface can launch without new authentication or requests.
const creditsDisplayEnabled = true

// laneCreditsVisible combines "the provider reported credits" with the
// per-provider visibility toggle from Settings.
func (v *View) laneCreditsVisible(lane LaneState) bool {
	if !creditsDisplayEnabled || !creditsWorthShowing(lane.Credits) {
		return false
	}
	switch lane.Provider {
	case model.ProviderClaude, model.ProviderClaudeAuth, model.ProviderClaude3, model.ProviderClaude4, model.ProviderClaude5:
		return v.config.ShowClaudeCredits
	case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
		return v.config.ShowCodexCredits
	}
	return true
}

// creditsWorthShowing keeps the surface quiet for accounts that never bought
// credits: they report a zero balance with the feature off, and "Credits 0"
// is noise, not data. A server-side HasCredits flag still shows a spent-down
// zero balance, and a positive balance shows even on older CLI responses that
// omit the flag entirely.
func creditsWorthShowing(credits *model.Credits) bool {
	if credits == nil {
		return false
	}
	return credits.Unlimited || credits.Spend != nil || credits.HasCredits ||
		credits.Balance > 0 || credits.ResetCredits > 0
}

func (v *View) creditsText(credits *model.Credits) string {
	if credits == nil {
		return ""
	}
	var text string
	if credits.Unlimited {
		text = v.text(i18n.KeyCreditsUnlimited)
	} else if credits.Spend != nil {
		used := v.creditAmountText(credits.Spend.Used, credits.Spend.Currency)
		limit := v.creditAmountText(credits.Spend.Limit, credits.Spend.Currency)
		text = fmt.Sprintf(v.text(i18n.KeyCreditsSpend), used, limit)
	} else {
		text = fmt.Sprintf(v.text(i18n.KeyCredits), i18n.FormatDecimal(v.resolvedLanguage(), credits.Balance))
	}
	if credits.ResetCredits > 0 {
		text += " · " + fmt.Sprintf(v.text(i18n.KeyResetCredits), credits.ResetCredits)
	}
	return text
}

func (v *View) creditAmountText(amount float64, currency string) string {
	formatted := i18n.FormatDecimal(v.resolvedLanguage(), amount)
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "USD" {
		return "$" + formatted
	}
	if currency == "" {
		return formatted
	}
	return formatted + " " + currency
}

func (v *View) updateNormalHeader(handles normalHeaderView, lane LaneState) {
	setCanvasText(handles.name, lane.Name, v.colors.Text)
	if handles.plan != nil {
		setCanvasText(handles.plan, string(lane.Plan), v.colors.PlanChipText)
	}
	if handles.credits != nil && lane.Credits != nil {
		setCanvasText(handles.credits, v.creditsText(lane.Credits), v.colors.Secondary)
	}
	if handles.accountID != nil {
		setCanvasText(handles.accountID, accountLabel(v.config, lane.Provider), v.colors.Text)
	}
}

func (v *View) makeNormalStatusRow(lane LaneState) (fyne.CanvasObject, *canvas.Text) {
	status := textLabel(v.laneStatusText(lane), NormalLabelTextSize, v.colors.Secondary, false, false)
	var guide fyne.CanvasObject = layout.NewSpacer()
	if lane.Status != model.StatusConnected {
		button := NewOutlinedSmallButton(v.text(i18n.KeyConnectionGuideShortcut), v.text(i18n.KeyConnectionGuideShortcut), func() { v.openConnectionGuide(lane.Provider) }, v.colors)
		guide = container.NewHBox(connectionButton(button, 112), layout.NewSpacer())
	}
	return container.New(
		NewColumnLayout(normalRowColumns, NormalRowGap, NormalRowHeight),
		status,
		guide,
		layout.NewSpacer(),
	), status
}

func (v *View) openConnectionGuide(id model.ProviderID) {
	v.Show(SettingsScreen)
	v.openConnectionPanel = connectionPanelSelection{provider: id, method: v.selectedConnectionMethod(id)}
	v.syncConnectionPanels()
	v.resizeCurrentWidget()
}

func (v *View) syncFirstRunCard() {
	if v.normalIntro == nil {
		return
	}
	if !v.firstRunEligible || v.firstRunDismissed || v.state.LastRefresh.IsZero() {
		v.normalIntro.Objects = nil
		v.normalIntro.Refresh()
		return
	}
	lanes := v.visibleLanes()
	content := []fyne.CanvasObject{textLabel(v.text(i18n.KeyFirstRunTitle), SettingsTextSize, v.colors.Text, true, false)}
	allConnected := true
	for _, lane := range lanes {
		if lane.Status != model.StatusConnected {
			allConnected = false
			break
		}
	}
	if allConnected {
		content = append(content, textLabel(v.text(i18n.KeyFirstRunAllConnected), 9.5, v.colors.Secondary, false, false))
	} else {
		for _, lane := range lanes {
			icon := container.NewGridWrap(fyne.NewSize(18, 18), NewProviderIcon(laneIconKind(lane), v.config.Theme))
			row := []fyne.CanvasObject{icon, textLabel(lane.Name, 9.5, v.colors.Text, true, false), textLabel(v.firstRunStatusText(lane), 9.5, v.colors.Secondary, false, false)}
			if lane.Status != model.StatusConnected {
				id := lane.Provider
				button := NewOutlinedSmallButton(v.text(i18n.KeyFirstRunGuide), v.text(i18n.KeyFirstRunGuide), func() { v.openConnectionGuide(id) }, v.colors)
				row = append(row, connectionButton(button, 46))
			}
			content = append(content, container.NewHBox(row...))
		}
	}
	closeButton := NewOutlinedSmallButton(v.text(i18n.KeyConnectionPanelClose), v.text(i18n.KeyConnectionPanelClose), func() {
		v.firstRunDismissed = true
		v.normalIntro.Objects = nil
		v.normalIntro.Refresh()
		v.resizeCurrentWidget()
	}, v.colors)
	card := v.connectionPanelCard(content, []fyne.CanvasObject{connectionButton(closeButton, 54)})
	v.normalIntro.Objects = []fyne.CanvasObject{container.New(layout.NewCustomPaddedLayout(4, 4, 12, 12), card)}
	v.normalIntro.Refresh()
}

func (v *View) firstRunStatusText(lane LaneState) string {
	switch {
	case lane.Status == model.StatusConnected:
		return v.text(i18n.KeyConnected)
	case lane.Error == model.ErrCLINotInstalled:
		return v.text(i18n.KeyFirstRunInstallNeeded)
	case lane.Error == model.ErrNotLoggedIn || lane.Status == model.StatusLoggedOut:
		return v.text(i18n.KeyFirstRunSignInNeeded)
	case lane.Error == model.ErrCLIOutdated || lane.Status == model.StatusOutdated:
		return v.text(i18n.KeyFirstRunUpdateNeeded)
	default:
		return v.text(i18n.KeyFirstRunCannotCheck)
	}
}

// rowVisual carries every mode-independent visual decision for a usage row:
// colours, severity, percent, reset progress, and formatted strings. The mode
// renderers consume these tokens instead of re-deriving them, so cross-mode
// rules (achromatic reset bars, danger-bold numbers, meter direction, row
// tinting) live in exactly one place and cannot drift apart again.
// Mode-specific differences are limited to layout tokens: sizes, and which of
// these tokens a mode chooses to show.
type rowVisual struct {
	label   string
	percent float64
	// usageUnknown blanks the usage surfaces (meter empty, number "–"):
	// the provider reports the window but cannot report consumption yet.
	usageUnknown  bool
	resetPercent  float64
	danger        bool
	meterColor    color.Color
	percentColor  color.Color
	resetBarColor color.Color
	background    color.Color
	until         string
	resetAt       string
	iconKind      ProviderIconKind
	colorKey      string
}

func (v *View) rowVisual(lane LaneState, row UsageRowState, now time.Time) rowVisual {
	level, severityColor := v.severity(row.Percent)
	providerColor := v.colors.PaletteColor(providerColorID(lane.Provider, row, v.config))
	// The meter and number carry the state: they switch to the severity colour
	// while the icon and row tint keep the provider colour.
	meterColor := providerColor
	var percentColor color.Color = v.colors.PercentNormal
	if level != model.AlertNormal {
		meterColor = severityColor
		percentColor = severityColor
	}
	percent := v.displayPercent(row)
	if row.UsageUnknown {
		// No consumption data: keep the meter empty and quiet instead of
		// letting the remaining-mode flip claim a full 100%.
		percent = 0
		meterColor = providerColor
		percentColor = v.colors.Secondary
	}
	until, resetAt := resetStrings(row, now, v.config, v.SystemLanguage)
	return rowVisual{
		label:         v.usageRowLabel(lane, row),
		percent:       percent,
		usageUnknown:  row.UsageUnknown,
		resetPercent:  v.resetRemainingPercent(row, now),
		danger:        level == model.AlertDanger,
		meterColor:    meterColor,
		percentColor:  percentColor,
		resetBarColor: v.resetBarColor(),
		background:    compactRowBackground(v.colors.Background, providerColor),
		until:         until,
		resetAt:       resetAt,
		iconKind:      providerIconKind(lane, row),
		colorKey:      providerColorKey(lane.Provider, row),
	}
}

// usagePercentTexts renders the usage number, or an en dash with no unit when
// the provider cannot report consumption — "–" reads as "no data" where "0%"
// would read as an empty quota.
func usagePercentTexts(visual rowVisual) (number, symbol string) {
	if visual.usageUnknown {
		return "–", ""
	}
	return formatUsagePercent(visual.percent), "%"
}

func (v *View) makeNormalUsageRow(lane LaneState, row UsageRowState, now time.Time) (fyne.CanvasObject, normalUsageView) {
	visual := v.rowVisual(lane, row, now)
	label := textLabel(visual.label, NormalLabelTextSize, v.colors.Label, true, false)
	meter := NewSegmentedMeter(20, visual.percent, visual.meterColor, v.colors.Track)
	meter.Height = NormalMeterHeight
	meter.OnTapped = func() { v.showProviderPalette(meter, visual.colorKey) }
	percentNumber, percentUnit := usagePercentTexts(visual)
	percentText := textLabel(percentNumber, NormalPercentTextSize, visual.percentColor, visual.danger, false)
	percentText.Alignment = fyne.TextAlignTrailing
	percentSymbol := textLabel(percentUnit, NormalPercentTextSize-1, visual.percentColor, visual.danger, false)
	percentBox := container.New(
		&CompactPercentLayout{RightInset: NormalPercentInset},
		percentText,
		percentSymbol,
	)
	// The reset-time bar is the continuous line under the segmented quota
	// meter: same span, achromatic, and always showing the remaining time so
	// it reads the same way in every mode and display method.
	resetBar := NewSlimProgressBar(visual.resetPercent, visual.resetBarColor, v.colors.Track)
	resetBar.Height = NormalResetBarHeight
	untilText := textLabel(visual.until, NormalMetaTextSize, v.colors.Text, true, true)
	resetLines := []fyne.CanvasObject{untilText}
	handles := normalUsageView{
		label:         label,
		meter:         meter,
		resetBar:      resetBar,
		percent:       percentText,
		percentSymbol: percentSymbol,
		until:         untilText,
	}
	for _, line := range wrapMonospace(visual.resetAt, normalRowColumns[2], NormalMetaTextSize) {
		text := textLabel(line, NormalMetaTextSize, v.colors.Secondary, false, true)
		handles.resetAt = append(handles.resetAt, text)
		resetLines = append(resetLines, text)
	}
	// Pull the reset date a touch closer to the countdown above it.
	reset := container.New(&CompactRowsLayout{Gap: NormalResetLineGap}, resetLines...)
	// Sit the percentage just above the right end of the meter, as in the design:
	// the number keeps its size while the % sign is a shade smaller.
	meterWithPercent := container.New(
		&NormalMeterStackLayout{PercentHeight: NormalPercentBandHeight, MeterHeight: NormalMeterHeight, BarHeight: NormalResetBarHeight, Gap: NormalResetBarGap},
		percentBox,
		meter,
		resetBar,
	)
	object := container.New(
		NewColumnLayout(normalRowColumns, NormalRowGap, NormalRowHeight),
		label,
		meterWithPercent,
		// Left-align the reset block (vertically centred) so every row's
		// countdown starts at the same distance from the meter. Centring it
		// horizontally shifted shorter times right and made the gap uneven;
		// the column is already sized to the widest reset text.
		container.New(layout.NewCustomPaddedLayout(0, 0, NormalResetLeadingInset, 0),
			container.NewVBox(layout.NewSpacer(), reset, layout.NewSpacer())),
	)
	handles.row = object
	handles.meterStack = meterWithPercent
	return object, handles
}

func (v *View) updateNormalUsage(handles normalUsageView, lane LaneState, row UsageRowState, now time.Time) {
	visual := v.rowVisual(lane, row, now)
	setCanvasText(handles.label, visual.label, v.colors.Label)
	handles.meter.SetValue(visual.percent, visual.meterColor)
	handles.resetBar.SetValue(visual.resetPercent, visual.resetBarColor, v.colors.Track)
	setPercentWeight(handles.percent, handles.percentSymbol, visual.danger)
	number, unit := usagePercentTexts(visual)
	setCanvasText(handles.percent, number, visual.percentColor)
	setCanvasText(handles.percentSymbol, unit, visual.percentColor)
	setCanvasText(handles.until, visual.until, v.colors.Text)
	for index, line := range wrapMonospace(visual.resetAt, normalRowColumns[2], NormalMetaTextSize) {
		setCanvasText(handles.resetAt[index], line, v.colors.Secondary)
	}
}

// setPercentWeight applies the danger-only bold cue in place.
func setPercentWeight(number, symbol *canvas.Text, bold bool) {
	if number.TextStyle.Bold == bold && symbol.TextStyle.Bold == bold {
		return
	}
	number.TextStyle.Bold = bold
	symbol.TextStyle.Bold = bold
	number.Refresh()
	symbol.Refresh()
}

func (v *View) syncCompactBody() {
	if v.compactBody == nil {
		return
	}
	lanes := v.visibleLanes()
	signature := v.compactBodySignature(lanes)
	if v.compactCache == nil || v.compactCache.signature != signature {
		v.rebuildCompactBody(lanes, signature)
		return
	}
	v.updateUsageColumnHeaders()

	now := time.Now()
	statusIndex, rowIndex := 0, 0
	for _, lane := range lanes {
		if len(lane.Rows) == 0 {
			setCanvasText(v.compactCache.statuses[statusIndex], v.laneStatusText(lane), v.colors.Secondary)
			statusIndex++
			continue
		}
		for _, row := range lane.Rows {
			v.updateCompactUsage(v.compactCache.rows[rowIndex], lane, row, now)
			rowIndex++
		}
	}
}

func (v *View) rebuildCompactBody(lanes []LaneState, signature string) {
	labelWidth := v.compactLabelWidth(lanes)
	cache := &compactBodyView{signature: signature, labelWidth: labelWidth}
	objects := make([]fyne.CanvasObject, 0)
	columnHeader, usageHeader, resetHeader := v.makeCompactColumnHeader(labelWidth)
	cache.columnHeader = columnHeader
	cache.usageHeader = usageHeader
	cache.resetHeader = resetHeader
	if v.compactHeaderWrap != nil {
		v.compactHeaderWrap.Objects = []fyne.CanvasObject{columnHeader}
		v.compactHeaderWrap.Refresh()
	}
	now := time.Now()
	for laneIndex, lane := range lanes {
		if laneIndex > 0 {
			divider, line := v.makeProviderGroupDivider()
			cache.dividers = append(cache.dividers, line)
			objects = append(objects, divider)
		}
		first := len(objects)
		if compactAccountHeader(lanes, lane.Provider) {
			header := v.makeCompactAccountHeader(lane.Name, accountLabel(v.config, lane.Provider))
			cache.accountHeaders = append(cache.accountHeaders, header)
			objects = append(objects, header.row)
		}
		for _, row := range lane.Rows {
			object, handles := v.makeCompactUsageRow(lane, row, true, labelWidth, now)
			cache.rows = append(cache.rows, handles)
			objects = append(objects, object)
		}
		if len(lane.Rows) == 0 {
			status, text := v.makeCompactStatusRow(lane)
			cache.statuses = append(cache.statuses, text)
			objects = append(objects, status)
		}
		cache.groups = append(cache.groups, laneGroupSpan{id: string(lane.Provider), first: first, last: len(objects) - 1})
	}
	v.compactBody.Objects = objects
	v.compactCache = cache
	v.compactBody.Refresh()
}

func compactShowsClaudeAccountHeaders(lanes []LaneState) bool {
	accounts := 0
	for _, lane := range lanes {
		if isClaudeAccountProvider(lane.Provider) {
			accounts++
		}
	}
	return accounts >= 2
}

func isClaudeAccountProvider(id model.ProviderID) bool {
	return model.IsClaudeAccount(id)
}

func (v *View) makeCompactAccountHeader(name, alias string) compactAccountHeaderView {
	label := textLabel(name, CompactAccountNameTextSize, v.colors.Secondary, false, false)
	header := compactAccountHeaderView{label: label}
	content := fyne.CanvasObject(label)
	if alias != "" {
		// Keep the fixed compact window width even for a full-length CJK alias.
		available := CompactWidth - CompactPaddingLeft - CompactPaddingRight - CompactIconWidth - CompactColumnGap - label.MinSize().Width - LaneHeaderChipGap
		if fyne.MeasureText(alias, CompactAccountNameTextSize, fyne.TextStyle{}).Width > available {
			runes := []rune(alias)
			for len(runes) > 0 && fyne.MeasureText(string(runes)+"…", CompactAccountNameTextSize, fyne.TextStyle{}).Width > available {
				runes = runes[:len(runes)-1]
			}
			alias = string(runes) + "…"
		}
		header.accountID = textLabel(alias, CompactAccountNameTextSize, v.colors.Text, false, false)
		content = container.New(NewColumnLayout([]float32{label.MinSize().Width, 0}, LaneHeaderChipGap, 0), label, header.accountID)
	}
	row := container.New(
		layout.NewCustomPaddedLayout(2, 1, CompactIconWidth+CompactColumnGap, 0),
		content,
	)
	header.row = row
	return header
}

func (v *View) makeCompactColumnHeader(labelWidth float32) (*fyne.Container, *canvas.Text, *canvas.Text) {
	// Centre the usage caption over the meter column and right-align the reset
	// caption over the reset times; the whole strip sits on the titlebar tone so
	// it reads as part of the header block.
	usage := textLabel(v.usageColumnHeaderText(), UsageHeaderTextSize, v.colors.Secondary, false, false)
	usage.Alignment = fyne.TextAlignCenter
	reset := textLabel(v.text(i18n.KeyResetsAt), UsageHeaderTextSize, v.colors.Secondary, false, false)
	reset.Alignment = fyne.TextAlignTrailing
	columns := container.New(
		NewColumnLayout(compactRowColumns(labelWidth), CompactColumnGap, UsageHeaderRowHeight),
		layout.NewSpacer(),
		layout.NewSpacer(),
		usage,
		layout.NewSpacer(),
		reset,
	)
	return v.headerStrip(columns, CompactPaddingLeft, CompactPaddingRight), usage, reset
}

func (v *View) usageColumnHeaderText() string {
	if v.config.UsageMode == settings.UsageRemaining {
		return v.text(i18n.KeyUsageRemaining)
	}
	return v.text(i18n.KeyUsageUsed)
}

func (v *View) updateUsageColumnHeaders() {
	usage := v.usageColumnHeaderText()
	if v.normalCache != nil {
		setCanvasText(v.normalCache.usageHeader, usage, v.colors.Secondary)
		setCanvasText(v.normalCache.resetHeader, v.text(i18n.KeyResetsAt), v.colors.Secondary)
	}
	if v.compactCache != nil {
		setCanvasText(v.compactCache.usageHeader, usage, v.colors.Secondary)
		setCanvasText(v.compactCache.resetHeader, v.text(i18n.KeyResetsAt), v.colors.Secondary)
	}
}

// makeProviderGroupDivider draws the thin translucent rule between provider
// groups; normal and compact mode share it so the separation reads identically.
func (v *View) makeProviderGroupDivider() (fyne.CanvasObject, *canvas.Rectangle) {
	foreground := color.NRGBAModel.Convert(v.colors.Text).(color.NRGBA)
	line := canvas.NewRectangle(color.NRGBA{
		R: foreground.R,
		G: foreground.G,
		B: foreground.B,
		A: CompactDividerAlpha,
	})
	line.SetMinSize(fyne.NewSize(1, 1))
	return container.New(
		layout.NewCustomPaddedLayout(
			CompactDividerPaddingY,
			CompactDividerPaddingY,
			CompactDividerInset,
			CompactDividerInset,
		),
		line,
	), line
}

func (v *View) compactBodySignature(lanes []LaneState) string {
	var signature strings.Builder
	showClaudeAccountHeaders := compactShowsClaudeAccountHeaders(lanes)
	fmt.Fprintf(&signature, "claude-account-headers=%t|", showClaudeAccountHeaders)
	for _, lane := range lanes {
		fmt.Fprintf(&signature, "lane:%q:rows=%d|", lane.Provider, len(lane.Rows))
		if compactAccountHeader(lanes, lane.Provider) {
			// Aliases are separate from model names and must invalidate cached
			// headers when edited or cleared in Settings.
			fmt.Fprintf(&signature, "account:%q:name=%q:alias=%q|", lane.Provider, lane.Name, accountLabel(v.config, lane.Provider))
		}
		for _, row := range lane.Rows {
			fmt.Fprintf(&signature, "row:%q:%q:%d:icon=%q", row.Label, row.DisplayLabel, row.WindowMinutes, providerIconKind(lane, row))
			signature.WriteByte('|')
		}
	}
	return signature.String()
}

func (v *View) makeCompactStatusRow(lane LaneState) (fyne.CanvasObject, *canvas.Text) {
	status := textLabel(v.laneStatusText(lane), CompactLabelTextSize, v.colors.Secondary, false, false)
	return container.New(layout.NewCustomPaddedLayout(5, 0, 5, 0), status), status
}

func (v *View) makeCompactUsageRow(lane LaneState, row UsageRowState, showIcon bool, labelWidth float32, now time.Time) (fyne.CanvasObject, compactUsageView) {
	visual := v.rowVisual(lane, row, now)
	var icon fyne.CanvasObject = layout.NewSpacer()
	var iconImage *canvas.Image
	if showIcon {
		// The icon holds the provider identity: it wears the official
		// brand-logo colour, fixed even while the meter switches to warning or
		// danger. The default palette hues mirror these logo colours, so the
		// icon and its resting meter still read as one colour.
		iconImage = NewProviderIcon(visual.iconKind, v.config.Theme)
		icon = iconImage
	}
	label := textLabel(visual.label, CompactLabelTextSize, v.colors.Text, true, false)
	meter := NewSegmentedMeter(1, visual.percent, visual.meterColor, v.colors.Track)
	meter.Height = CompactMeterHeight
	meter.Gap = CompactMeterGap
	meter.SetSquareSegments(32)
	meter.OnTapped = func() { v.showProviderPalette(meter, visual.colorKey) }
	reset := NewSlimProgressBar(visual.resetPercent, visual.resetBarColor, v.colors.Track)
	reset.Height = 2
	meterStack := container.New(
		&CompactMeterLayout{MeterHeight: CompactMeterHeight, BarHeight: 2, Gap: 1},
		meter,
		reset,
	)
	numberText := textLabel("", CompactPercentTextSize, visual.percentColor, visual.danger, false)
	symbolText := textLabel("%", CompactSymbolTextSize, visual.percentColor, visual.danger, false)
	numberText.Alignment = fyne.TextAlignLeading
	symbolText.Alignment = fyne.TextAlignLeading
	percentColumn := container.New(
		&CompactPercentLayout{OffsetY: CompactPercentOffset, RightInset: CompactPercentMargin},
		numberText,
		symbolText,
	)
	setCompactPercent(percentColumn, numberText, symbolText, visual)
	// The reset column shows the countdown; hovering it reveals the full reset
	// moment, already rendered through the shared date/time format.
	untilText := textLabel(visual.until, CompactResetTextSize, v.colors.Text, false, true)
	untilText.Alignment = fyne.TextAlignTrailing
	resetRegion := NewTooltipRegion(v, visual.resetAt)
	resetColumn := container.NewStack(untilText, resetRegion)
	content := container.New(
		NewColumnLayout(compactRowColumns(labelWidth), CompactColumnGap, CompactRowHeight),
		icon,
		label,
		meterStack,
		percentColumn,
		resetColumn,
	)
	background := canvas.NewRectangle(visual.background)
	background.CornerRadius = 4
	object := container.NewStack(background, content)
	return object, compactUsageView{
		row:         object,
		background:  background,
		icon:        iconImage,
		label:       label,
		meter:       meter,
		reset:       reset,
		percent:     percentColumn,
		number:      numberText,
		symbol:      symbolText,
		resetUntil:  untilText,
		resetRegion: resetRegion,
	}
}

func (v *View) syncNanoBody() {
	if v.nanoBody == nil {
		return
	}
	cells := v.nanoCellStates()
	signature := nanoBodySignature(cells)
	now := time.Now()
	if v.nanoCache == nil || v.nanoCache.signature != signature {
		v.rebuildNanoBody(cells, signature, now)
		return
	}
	for index, cell := range cells {
		v.updateNanoCell(v.nanoCache.cells[index], cell, now)
	}
}

func (v *View) rebuildNanoBody(cells []nanoCellState, signature string, now time.Time) {
	cache := &nanoBodyView{signature: signature}
	objects := make([]fyne.CanvasObject, 0, len(cells))
	for _, cell := range cells {
		object, handles := v.makeNanoCell(cell, now)
		objects = append(objects, object)
		cache.cells = append(cache.cells, handles)
	}
	// Upright, the cards stack at the size they already have; flat, they share
	// the width between them. A grid either way would have divided the upright
	// window's height among the cards and grown every meter with it.
	if v.config.NanoVertical {
		v.nanoBody.Layout = &NanoStackLayout{Gap: NanoCardGap}
	} else {
		v.nanoBody.Layout = layout.NewGridLayoutWithColumns(max(1, len(objects)))
	}
	v.nanoBody.Objects = objects
	v.nanoCache = cache
	v.nanoBody.Refresh()
}

func nanoBodySignature(cells []nanoCellState) string {
	var signature strings.Builder
	for _, cell := range cells {
		fmt.Fprintf(&signature, "cell:%s:rows=%d|", cell.key, len(cell.rows))
		for _, row := range cell.rows {
			fmt.Fprintf(&signature, "row:%s|", row.label)
		}
	}
	return signature.String()
}

func (v *View) makeNanoCell(cell nanoCellState, now time.Time) (fyne.CanvasObject, nanoCellView) {
	providerColor := v.colors.PaletteColor(v.config.ProviderColors[cell.key])
	background := canvas.NewRectangle(compactRowBackground(v.colors.Background, providerColor))
	background.CornerRadius = 4
	// The icon holds the provider identity: it wears the official brand
	// colour, fixed even while the usage bar switches to warning or danger.
	icon := NewProviderIcon(cell.kind, v.config.Theme)
	if !cell.connected {
		icon.Translucency = 0.55
	}
	handles := nanoCellView{background: background, icon: icon}
	lines := make([]fyne.CanvasObject, 0, len(cell.rows))
	for _, state := range cell.rows {
		value, active := v.nanoUsageValue(state, providerColor)
		label := textLabel(state.label, NanoLabelTextSize, v.colors.Label, true, false)
		bar := NewSlimProgressBar(value, active, v.colors.Track)
		bar.Height = NanoUsageBarHeight
		reset := NewSlimProgressBar(v.nanoResetPercent(state, now), v.resetBarColor(), v.colors.Track)
		reset.Height = NanoResetBarHeight
		line := container.New(
			&NanoUsageLayout{LabelWidth: 14, Gap: 2, BarHeight: NanoUsageBarHeight, ResetHeight: NanoResetBarHeight, ResetGap: NanoResetGap},
			label,
			bar,
			reset,
		)
		// The whole row is the hover target: the bars alone are a few
		// pixels tall, far too small to hit reliably.
		region := NewTooltipRegion(v, v.nanoRowTooltip(cell, state, now))
		lines = append(lines, container.NewStack(line, region))
		handles.rows = append(handles.rows, nanoUsageView{label: label, bar: bar, reset: reset, region: region})
	}
	stack := container.New(&NanoLinesLayout{Gap: NanoLineGap}, lines...)
	content := container.New(&NanoCellLayout{IconSize: providerIconSize, Gap: 3}, icon, stack)
	return container.NewStack(background, container.New(layout.NewCustomPaddedLayout(3, 3, 3, 3), content)), handles
}

// nanoRowTooltip is the three-line nano hover text: the provider and
// window ("Claude 5h") on top, then the remaining time, then the reset moment
// through the shared date/time format.
func (v *View) nanoRowTooltip(cell nanoCellState, state nanoUsageState, now time.Time) string {
	if !state.available {
		return ""
	}
	until, resetAt := resetStrings(state.row, now, v.config, v.SystemLanguage)
	return cell.name + " " + state.label + "\n" + until + "\n" + resetAt
}

func (v *View) updateNanoCell(handles nanoCellView, cell nanoCellState, now time.Time) {
	providerColor := v.colors.PaletteColor(v.config.ProviderColors[cell.key])
	setRectangleFill(handles.background, compactRowBackground(v.colors.Background, providerColor))
	translucency := float64(0)
	if !cell.connected {
		translucency = 0.55
	}
	if handles.icon.Translucency != translucency {
		handles.icon.Translucency = translucency
		handles.icon.Refresh()
	}
	for index, state := range cell.rows {
		value, active := v.nanoUsageValue(state, providerColor)
		setCanvasText(handles.rows[index].label, state.label, v.colors.Label)
		handles.rows[index].bar.SetValue(value, active, v.colors.Track)
		handles.rows[index].reset.SetValue(v.nanoResetPercent(state, now), v.resetBarColor(), v.colors.Track)
		handles.rows[index].region.SetValue(v.nanoRowTooltip(cell, state, now))
	}
}

func (v *View) nanoResetPercent(state nanoUsageState, now time.Time) float64 {
	if !state.available {
		return 0
	}
	return v.resetRemainingPercent(state.row, now)
}

func (v *View) nanoUsageValue(state nanoUsageState, providerColor color.Color) (float64, color.Color) {
	if !state.available || state.row.UsageUnknown {
		return 0, providerColor
	}
	active := providerColor
	if level, severityColor := v.severity(state.row.Percent); level != model.AlertNormal {
		active = severityColor
	}
	return v.displayPercent(state.row), active
}

func (v *View) nanoCellStates() []nanoCellState {
	lanes := make(map[model.ProviderID]LaneState, len(v.state.Lanes))
	for _, lane := range v.state.Lanes {
		lanes[lane.Provider] = lane
	}
	cells := make([]nanoCellState, 0, 6)
	// Nano is the one screen that splits Antigravity into two cells. They stay
	// side by side wherever the user dragged the provider, because the order
	// names provider groups, not the readings inside one.
	shown, several := v.claudeAccountsShown(lanes)
	for _, entry := range v.laneOrder() {
		id := model.ProviderID(entry)
		if model.IsClaudeAccount(id) {
			if !shown[id] {
				continue
			}
			lane := lanes[id]
			cells = append(cells, nanoCellState{key: string(id), name: claudeAccountDisplayName(v.config, id, several), kind: ProviderIconClaude, connected: lane.Status == model.StatusConnected, rows: selectNanoRows(lane.Rows, false)})
			continue
		}
		switch id {
		case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
			if !v.config.ShowCodex || model.CodexAccountIndex(id) > accountCount(v.config, id) {
				continue
			}
			lane := lanes[id]
			cells = append(cells, nanoCellState{key: string(id), name: accountDisplayName(v.config, id), kind: ProviderIconCodex, connected: lane.Status == model.StatusConnected, rows: selectNanoRows(lane.Rows, true)})
		case model.ProviderAntigravity:
			lane := lanes[model.ProviderAntigravity]
			if v.config.ShowAGGemini {
				cells = append(cells, nanoCellState{key: "antigravity-gemini", name: "AG Gemini", kind: ProviderIconGemini, connected: lane.Status == model.StatusConnected, rows: selectNanoRows(filterNanoRows(lane.Rows, true), false)})
			}
			if v.config.ShowAGClaude {
				cells = append(cells, nanoCellState{key: "antigravity", name: "AG Claude", kind: ProviderIconAGClaude, connected: lane.Status == model.StatusConnected, rows: selectNanoRows(filterNanoRows(lane.Rows, false), false)})
			}
		default:
			if !model.IsGrokAccount(id) || !v.config.ShowGrok || model.GrokAccountIndex(id) > accountCount(v.config, id) {
				continue
			}
			lane := lanes[id]
			cells = append(cells, nanoCellState{key: string(id), name: accountDisplayName(v.config, id), kind: ProviderIconGrok, connected: lane.Status == model.StatusConnected, rows: selectNanoRows(lane.Rows, true)})
		}
	}
	return cells
}

func filterNanoRows(rows []UsageRowState, gemini bool) []UsageRowState {
	filtered := make([]UsageRowState, 0, len(rows))
	for _, row := range rows {
		if antigravityRowIsGemini(row) == gemini {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

// Nano shows a single unit, and at 9-10px a lone "d" is easy to mistake for
// "h", so the day unit is the one that gets uppercased here: "7D" against "5h"
// and "45m". Normal and compact show two units side by side ("4d 2h"), where
// the order already disambiguates them, so those stay lowercase throughout
// (see resetStrings). Minutes stay lowercase everywhere, since "M" reads as
// months.
func selectNanoRows(rows []UsageRowState, weeklyOnly bool) []nanoUsageState {
	var session, weekly *UsageRowState
	for index := range rows {
		row := &rows[index]
		if strings.Contains(strings.ToLower(row.Label), "fable") {
			continue
		}
		switch {
		case row.WindowMinutes >= 6*24*60:
			if weekly == nil || row.WindowMinutes > weekly.WindowMinutes {
				weekly = row
			}
		case row.WindowMinutes > 0:
			if session == nil || row.WindowMinutes < session.WindowMinutes {
				session = row
			}
		}
	}
	if weeklyOnly {
		state := nanoUsageState{label: "7D"}
		if weekly != nil {
			state.row, state.available = *weekly, true
		}
		return []nanoUsageState{state}
	}
	states := []nanoUsageState{{label: "5h"}, {label: "7D"}}
	if session != nil {
		states[0].row, states[0].available = *session, true
	}
	if weekly != nil {
		states[1].row, states[1].available = *weekly, true
	}
	return states
}

func (v *View) updateCompactUsage(handles compactUsageView, lane LaneState, row UsageRowState, now time.Time) {
	visual := v.rowVisual(lane, row, now)
	setRectangleFill(handles.background, visual.background)
	setCanvasText(handles.label, visual.label, v.colors.Text)
	handles.meter.SetValue(visual.percent, visual.meterColor)
	handles.reset.SetValue(visual.resetPercent, visual.resetBarColor, v.colors.Track)
	setPercentWeight(handles.number, handles.symbol, visual.danger)
	setCompactPercent(handles.percent, handles.number, handles.symbol, visual)
	setCanvasText(handles.resetUntil, visual.until, v.colors.Text)
	handles.resetRegion.SetValue(visual.resetAt)
}

func setCompactPercent(column *fyne.Container, number, symbol *canvas.Text, visual rowVisual) {
	numberValue, symbolValue := usagePercentTexts(visual)
	numberSize := CompactPercentTextSize
	if numberValue == "100" {
		numberSize = CompactHundredTextSize
	}
	number.TextSize = numberSize
	setCanvasText(number, numberValue, visual.percentColor)
	symbol.TextSize = CompactSymbolTextSize
	setCanvasText(symbol, symbolValue, visual.percentColor)
	column.Refresh()
}

func compactRowBackground(background, tint color.Color) color.Color {
	base := color.NRGBAModel.Convert(background).(color.NRGBA)
	accent := color.NRGBAModel.Convert(tint).(color.NRGBA)
	const tintRatio = 0.09
	mix := func(left, right uint8) uint8 {
		return uint8(float64(left)*(1-tintRatio) + float64(right)*tintRatio)
	}
	return color.NRGBA{R: mix(base.R, accent.R), G: mix(base.G, accent.G), B: mix(base.B, accent.B), A: 0xFF}
}

func (v *View) syncConnections() {
	if v.connectionsBody == nil {
		return
	}
	if len(v.connectionCache) == 0 {
		v.buildConnectionRows()
		return
	}
	for _, handles := range v.connectionCache {
		busy := v.signingIn[handles.id]
		handles.testButton.SetDisabled(busy)
		handles.reconnect.SetDisabled(busy)
		if handles.removeButton != nil {
			handles.removeButton.SetDisabled(busy)
		}
		lane := v.connectionLane(handles.id)
		if handles.name != nil {
			setCanvasText(handles.name, v.connectionAccountName(handles.id), v.colors.Label)
		}
		statusColor := v.colors.Secondary
		dotColor := v.colors.Disconnected
		if lane.Status == model.StatusConnected {
			statusColor = v.colors.Connected
			dotColor = v.colors.Connected
		}
		setCanvasText(handles.status, v.connectionStatusText(lane), statusColor)
		setCircleFill(handles.dot, dotColor)
		v.setConnectionDetail(handles, lane)
		for _, method := range handles.methods {
			state := v.connectionMethodState(lane, method.method)
			method.button.SetPresentation(state, v.connectionMethodTooltip(method.button.Label, state))
		}
	}
	v.syncConnectionPanels()
}

func (v *View) buildConnectionRows() {
	// Connections lists every provider, shown or not, so a hidden one can still
	// be signed in — but it follows the same order the screens do, so a card
	// here sits where its lane sits. The second Claude account is the one
	// exception: it has no card until the user adds it.
	order := v.laneOrder()
	descriptors := make([]model.ProviderID, 0, len(order))
	for _, entry := range order {
		id := model.ProviderID(entry)
		// Claude accounts past the configured count have no card yet; the
		// index is zero for every other provider, so they are never skipped.
		if model.AccountIndex(id) > accountCount(v.config, id) {
			continue
		}
		descriptors = append(descriptors, id)
	}
	objects := make([]fyne.CanvasObject, 0, len(descriptors))
	v.connectionCache = make([]*connectionView, 0, len(descriptors))
	for _, id := range descriptors {
		lane := v.connectionLane(id)
		helpButton := NewOutlinedSmallIconButton(theme.HelpIcon(), v.text(i18n.KeyHelp), func() { v.showConnectionHelp(id) }, v.colors)
		testButton := NewOutlinedSmallButton(v.text(i18n.KeyTestConnection), v.text(i18n.KeyTestConnection), func() {
			if model.ClaudeAccountIndex(id) >= 2 && v.Actions.Refresh != nil {
				v.Actions.Refresh()
				return
			}
			if v.Actions.Inspect != nil {
				v.Actions.Inspect(id)
			}
		}, v.colors)
		reconnect := NewOutlinedSmallButton(v.text(i18n.KeyReconnect), v.text(i18n.KeyReconnect), func() {
			if model.ClaudeAccountIndex(id) >= 2 && v.Actions.Refresh != nil {
				v.Actions.Refresh()
				return
			}
			if v.Actions.Reconnect != nil {
				v.Actions.Reconnect(id)
			}
		}, v.colors)

		var addButton, removeButton *SmallButton
		testButton.SetDisabled(v.signingIn[id])
		reconnect.SetDisabled(v.signingIn[id])
		actionWidths := []float32{tightButtonWidth(testButton), tightButtonWidth(reconnect)}
		actions := []fyne.CanvasObject{tightConnectionButton(testButton), tightConnectionButton(reconnect)}
		// The last Claude card carries the account controls: add another while
		// there is room, and take the last one away again while there is more
		// than one. Both change the count; validation keeps the older flag in
		// step so a build that only knows two accounts still agrees. Once the
		// card has a second row for the display name they sit at its end, clear
		// of the connection actions; a single-account card has no such row and
		// keeps them in the header.
		var accountActions []fyne.CanvasObject
		accountControlsBelow := accountLabelsVisible(v.config, id)
		placeAccountControl := func(button *SmallButton) {
			if accountControlsBelow {
				accountActions = append(accountActions, connectionButton(button, 24))
				return
			}
			actionWidths = append(actionWidths, 24)
			actions = append(actions, connectionButton(button, 24))
		}
		if model.AccountFamily(id) != "" && model.AccountIndex(id) == accountCount(v.config, id) {
			if accountCount(v.config, id) < maxAccountCount(id) {
				addButton = v.bindTitleButton(NewOutlinedSmallButton("+", v.text(i18n.KeyConnectionAddAccount), func() {
					cfg := v.config
					adjustAccountCount(&cfg, id, 1)
					v.SetConfig(cfg)
				}, v.colors))
				placeAccountControl(addButton)
			}
			if accountCount(v.config, id) >= 2 {
				removeButton = v.bindTitleButton(NewOutlinedSmallButton("−", v.text(i18n.KeyConnectionRemoveAccount), func() {
					cfg := v.config
					adjustAccountCount(&cfg, id, -1)
					v.SetConfig(cfg)
				}, v.colors))
				placeAccountControl(removeButton)
			}
		}
		if removeButton != nil {
			removeButton.SetDisabled(v.signingIn[id])
		}
		actionWidths = append(actionWidths, 24)
		actions = append(actions, connectionButton(helpButton, 24))
		gaps := make([]float32, max(0, len(actions)-1))
		for index := range gaps {
			gaps[index] = 6
		}
		actionRow := container.New(NewGapColumnLayout(actionWidths, gaps, SmallButtonHeight), actions...)

		statusColor := v.colors.Secondary
		dotColor := v.colors.Disconnected
		if lane.Status == model.StatusConnected {
			statusColor = v.colors.Connected
			dotColor = v.colors.Connected
		}
		status := textLabel(v.connectionStatusText(lane), SettingsTextSize, statusColor, false, false)
		dot := canvas.NewCircle(dotColor)
		dot.Resize(fyne.NewSize(7, 7))
		name := textLabel(v.connectionAccountName(id), SettingsTextSize, v.colors.Label, true, false)
		identity := container.NewHBox(
			name,
			container.NewCenter(container.NewGridWrap(fyne.NewSize(7, 7), dot)),
			status,
		)
		methodDescriptors := connectionMethodsFor(id)
		methodViews := make([]connectionMethodView, 0, len(methodDescriptors))
		methodObjects := make([]fyne.CanvasObject, 0, len(methodDescriptors))
		methodWidths := make([]float32, 0, len(methodDescriptors))
		methodGaps := make([]float32, max(0, len(methodDescriptors)-1))
		for index := range methodGaps {
			methodGaps[index] = 4
		}
		for _, descriptorMethod := range methodDescriptors {
			method := descriptorMethod
			label := v.text(connectionMethodLabelKey(method))
			methodState := v.connectionMethodState(lane, method)
			button := v.bindConnectionMethodButton(NewConnectionMethodButton(label, v.connectionMethodTooltip(label, methodState), methodState, func() {
				v.toggleConnectionPanel(id, method)
			}, v.colors))
			width := connectionMethodButtonWidth(label)
			methodViews = append(methodViews, connectionMethodView{method: method, button: button})
			methodObjects = append(methodObjects, container.NewGridWrap(fyne.NewSize(width, SmallButtonHeight), button))
			methodWidths = append(methodWidths, width)
		}
		methodRow := container.New(NewGapColumnLayout(methodWidths, methodGaps, SmallButtonHeight), methodObjects...)
		header := container.New(&ConnectionHeaderLayout{Width: connectionCardInnerWidth, Gap: theme.Padding()}, identity, methodRow, actionRow)
		// A Claude card has one short fact, so the display-name entry shares
		// its line. A Codex card lists the CLI path, version and credits, so
		// there the facts keep the whole width and the entry goes below.
		detailWidth := connectionCardInnerWidth
		detailAboveLabel := model.IsCodexAccount(id)
		firstDetail, secondDetail := v.connectionDetailLines(lane, detailWidth)
		detail := textLabel(firstDetail, 9.5, v.colors.Secondary, false, false)
		detailMore := textLabel(secondDetail, 9.5, v.colors.Secondary, false, false)
		if secondDetail == "" {
			detailMore.Hide()
		}
		// Hidden while empty: an empty row would still cost the card a gap.
		panel := container.NewStack()
		panel.Hide()

		accent := canvas.NewRectangle(v.colors.PaletteColor(v.config.ProviderColors[connectionColorKey(id)]))
		accent.CornerRadius = 2
		accent.SetMinSize(fyne.NewSize(3, 1))
		background := canvas.NewRectangle(v.colors.SettingsBackground)
		background.CornerRadius = 6
		background.StrokeColor = v.colors.CardBorder
		background.StrokeWidth = 1
		contentObjects := []fyne.CanvasObject{header}
		detailLines := container.NewVBox(detail, detailMore)
		var detailObject fyne.CanvasObject = detailLines
		var labelText *canvas.Text
		var labelEntry *widget.Entry
		var labelRow *fyne.Container
		if accountLabelsVisible(v.config, id) {
			labelText = textLabel(v.text(i18n.KeyConnectionAccountLabel), SettingsTextSize, v.colors.Label, false, false)
			labelEntry = widget.NewEntry()
			labelEntry.SetPlaceHolder(v.text(i18n.KeyConnectionAccountLabelHint))
			labelEntry.SetText(v.config.AccountLabels[string(id)])
			labelEntry.OnChanged = func(value string) { v.setAccountLabel(id, value) }
			labelRow = container.NewBorder(
				nil,
				nil,
				container.New(layout.NewCustomPaddedLayout(0, 0, 10, 8), labelText),
				nil,
				labelEntry,
			)
			detailObject = container.NewBorder(nil, nil, detailLines, nil, labelRow)
			if detailAboveLabel {
				detailObject = container.NewVBox(detailLines, labelRow)
			}
		}
		if len(accountActions) > 0 {
			accountWidths := make([]float32, len(accountActions))
			accountGaps := make([]float32, len(accountActions)-1)
			for index := range accountWidths {
				accountWidths[index] = 24
			}
			for index := range accountGaps {
				accountGaps[index] = 6
			}
			accountRow := container.New(layout.NewCustomPaddedLayout(0, 0, 6, 0), container.New(NewGapColumnLayout(accountWidths, accountGaps, SmallButtonHeight), accountActions...))
			detailObject = container.NewBorder(nil, nil, detailLines, accountRow, labelRow)
			if detailAboveLabel {
				detailObject = container.NewVBox(detailLines, container.NewBorder(nil, nil, nil, accountRow, labelRow))
			}
		}
		contentObjects = append(contentObjects, detailObject, panel)
		content := container.New(layout.NewCustomPaddedVBoxLayout(settingsRowGap), contentObjects...)
		card := container.NewStack(background, container.NewBorder(nil, nil, accent, nil, container.New(layout.NewCustomPaddedLayout(4, 4, 7, 7), content)))
		objects = append(objects, card)
		v.connectionCache = append(v.connectionCache, &connectionView{id: id, name: name, status: status, dot: dot, detail: detail, detailMore: detailMore, detailWidth: detailWidth, methods: methodViews, methodRow: methodRow, panel: panel, testButton: testButton, reconnect: reconnect, helpButton: helpButton, addButton: addButton, removeButton: removeButton, labelText: labelText, labelEntry: labelEntry, labelRow: labelRow, actionRow: actionRow})
	}
	v.connectionsBody.Objects = objects
	v.connectionsBody.Refresh()
	v.syncConnectionPanels()
}

func connectionMethodsFor(id model.ProviderID) []connectionMethod {
	switch model.AccountFamily(id) {
	case model.ProviderClaude:
		return []connectionMethod{connectionMethodCLI, connectionMethodAuth, connectionMethodOther}
	case model.ProviderCodex:
		return []connectionMethod{connectionMethodCLI, connectionMethodAuth}
	}
	switch id {
	case model.ProviderAntigravity:
		// Both routes are listed so the card can show which one is serving
		// the lane. The provider picks between them itself; see
		// antigravityMethodState.
		return []connectionMethod{connectionMethodCLI, connectionMethodIDE}
	default:
		if model.IsGrokAccount(id) {
			if model.GrokAccountIndex(id) >= 2 {
				return []connectionMethod{connectionMethodAuth}
			}
			return []connectionMethod{connectionMethodCLI, connectionMethodAuth}
		}
		return nil
	}
}

// defaultConnectionMethod is what a provider uses when the user has not chosen
// anything. Configs written before the selector shipped land here unchanged.
func defaultConnectionMethod(id model.ProviderID) connectionMethod {
	if model.AccountFamily(id) != "" && model.AccountIndex(id) >= 2 {
		return connectionMethodAuth
	}
	// Antigravity stored "ide" before its card listed both routes.
	if id == model.ProviderAntigravity {
		return connectionMethodIDE
	}
	methods := connectionMethodsFor(id)
	if len(methods) == 0 {
		return connectionMethodCLI
	}
	return methods[0]
}

// selectedConnectionMethod resolves the stored choice against what the
// provider actually offers. A stored method the provider no longer supports
// falls back to the default rather than leaving the row with nothing active.
func selectedConnectionMethod(config settings.Config, id model.ProviderID) connectionMethod {
	stored, ok := config.ConnectionMethods[string(id)]
	if !ok {
		return defaultConnectionMethod(id)
	}
	candidate := connectionMethod(stored)
	for _, method := range connectionMethodsFor(id) {
		if method == candidate {
			return candidate
		}
	}
	return defaultConnectionMethod(id)
}

func (v *View) selectedConnectionMethod(id model.ProviderID) connectionMethod {
	return selectedConnectionMethod(v.config, id)
}

// setConnectionMethod records the user's choice. Selecting a method the
// provider does not offer is ignored so a stray call cannot corrupt settings.
func (v *View) setConnectionMethod(id model.ProviderID, method connectionMethod) {
	// Antigravity routes itself; its chips have nothing to store.
	if id == model.ProviderAntigravity {
		return
	}
	if v.accountMethodOccupiedByOther(id, method) {
		return
	}
	available := false
	for _, candidate := range connectionMethodsFor(id) {
		if candidate == method {
			available = true
			break
		}
	}
	if !available {
		return
	}
	config := v.config
	methods := make(map[string]string, len(config.ConnectionMethods)+1)
	for provider, value := range config.ConnectionMethods {
		methods[provider] = value
	}
	methods[string(id)] = string(method)
	config.ConnectionMethods = methods
	v.SetConfig(config)
	if model.AccountIndex(id) >= 2 && v.Actions.Refresh != nil {
		v.Actions.Refresh()
	}
}

func (v *View) setAccountLabel(id model.ProviderID, value string) {
	config := v.config
	labels := make(map[string]string, len(config.AccountLabels)+1)
	for provider, label := range config.AccountLabels {
		labels[provider] = label
	}
	if label := settings.NormalizeAccountLabel(value); label != "" {
		labels[string(id)] = label
	} else {
		delete(labels, string(id))
	}
	config.AccountLabels = labels
	v.SetConfig(config)
}

func (v *View) connectionAccountName(id model.ProviderID) string {
	if model.IsCodexAccount(id) {
		return accountDisplayName(v.config, id)
	}
	if model.IsClaudeAccount(id) {
		return claudeAccountDisplayName(v.config, id, v.config.ShowClaude && claudeAccountCount(v.config) >= 2)
	}
	if model.IsGrokAccount(id) {
		return accountDisplayName(v.config, id)
	}
	switch id {
	case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
		return "Codex"
	case model.ProviderAntigravity:
		return "Antigravity"
	case model.ProviderGrok:
		return "Grok"
	default:
		return string(id)
	}
}

// accountMethodOccupiedByOther reports whether another shown account in the
// same family already holds the exclusive CLI route.
func (v *View) accountMethodOccupiedByOther(id model.ProviderID, method connectionMethod) bool {
	// Only the CLI is exclusive: it keeps one sign-in. The browser sign-in
	// has a profile per account, and the token variable may serve any number
	// of accounts the user cares to point at it.
	if method != connectionMethodCLI {
		return false
	}
	family := model.AccountFamily(id)
	if family == "" {
		return false
	}
	var ids []model.ProviderID
	switch family {
	case model.ProviderClaude:
		ids = model.ClaudeAccountIDs()
	case model.ProviderCodex:
		ids = model.CodexAccountIDs()
	}
	for _, other := range ids {
		if other == id || model.AccountIndex(other) > accountCount(v.config, other) {
			continue
		}
		if selectedConnectionMethod(v.config, other) == method {
			return true
		}
	}
	return false
}

// Keep the old test helper while Claude and Codex use the same rule.
func (v *View) claudeMethodOccupiedByOther(id model.ProviderID, method connectionMethod) bool {
	return v.accountMethodOccupiedByOther(id, method)
}

func connectionMethodLabelKey(method connectionMethod) string {
	switch method {
	case connectionMethodAuth:
		return i18n.KeyConnectionMethodAuth
	case connectionMethodIDE:
		return i18n.KeyConnectionMethodIDE
	case connectionMethodOther:
		return i18n.KeyConnectionMethodOther
	default:
		return i18n.KeyConnectionMethodCLI
	}
}

func connectionMethodStateKey(state connectionMethodState) string {
	switch state {
	case connectionMethodActive:
		return i18n.KeyConnectionStateActive
	case connectionMethodAvailable:
		return i18n.KeyConnectionStateAvailable
	case connectionMethodPlanned:
		return i18n.KeyConnectionStatePlanned
	case connectionMethodOccupied:
		return i18n.KeyConnectionCLIInUse
	default:
		return i18n.KeyConnectionStateMissing
	}
}

func (v *View) connectionMethodTooltip(label string, state connectionMethodState) string {
	return label + " · " + v.text(connectionMethodStateKey(state))
}

// antigravitySourceCLI is the source the Antigravity provider reports while
// the agy CLI is serving the lane; anything else is the IDE's local server.
const antigravitySourceCLI = "CLI"

// antigravityMethodState marks the route that is actually serving the lane.
// Antigravity chooses between the CLI and the IDE on its own, CLI first, so
// the chips report rather than select: only the route in use reads as active.
func antigravityMethodState(lane LaneState, method connectionMethod) connectionMethodState {
	if lane.Status != model.StatusConnected {
		return connectionMethodMissing
	}
	servedByCLI := lane.Source == antigravitySourceCLI
	if (method == connectionMethodCLI) == servedByCLI {
		return connectionMethodActive
	}
	return connectionMethodMissing
}

func (v *View) connectionMethodState(lane LaneState, method connectionMethod) connectionMethodState {
	if lane.Provider == model.ProviderAntigravity {
		return antigravityMethodState(lane, method)
	}
	if model.IsGrokAccount(lane.Provider) {
		return v.grokMethodState(lane, method)
	}
	if v.accountMethodOccupiedByOther(lane.Provider, method) {
		return connectionMethodOccupied
	}
	switch model.AccountFamily(lane.Provider) {
	case model.ProviderCodex:
		selected := v.selectedConnectionMethod(lane.Provider)
		if selected == method && lane.Status == model.StatusConnected {
			return connectionMethodActive
		}
		if selected == method && method == connectionMethodCLI {
			return connectionMethodMissing
		}
		return connectionMethodAvailable
	case model.ProviderClaude:
		selected := v.selectedConnectionMethod(lane.Provider)
		switch method {
		case connectionMethodAuth:
			if !v.Actions.WebAuthAvailable {
				return connectionMethodPlanned
			}
			if selected == method && lane.Status == model.StatusConnected && lane.Source == model.SourceWebSignIn {
				return connectionMethodActive
			}
			return connectionMethodAvailable
		case connectionMethodOther:
			_, configured := os.LookupEnv(claudeOAuthTokenEnv)
			if !configured {
				return connectionMethodMissing
			}
			if selected == method && lane.Status == model.StatusConnected {
				return connectionMethodActive
			}
			return connectionMethodAvailable
		case connectionMethodCLI:
			if selected == method && lane.Status == model.StatusConnected {
				return connectionMethodActive
			}
			if selected == method {
				return connectionMethodMissing
			}
			return connectionMethodAvailable
		}
	}
	_, envConfigured := os.LookupEnv(claudeOAuthTokenEnv)
	return connectionMethodStateSelected(lane, method, envConfigured, v.selectedConnectionMethod(lane.Provider))
}

// claudeAuthState reflects the embedded sign-in: active while it is the source
// actually serving the lane, available once the runtime can run it, and
// planned only where the browser cannot run at all.
func (v *View) grokMethodState(lane LaneState, method connectionMethod) connectionMethodState {
	selected := v.selectedConnectionMethod(lane.Provider)
	switch method {
	case connectionMethodAuth:
		state := v.claudeAuthState(lane)
		if state == connectionMethodActive && selected != method {
			return connectionMethodAvailable
		}
		return state
	default:
		if selected == method && lane.Status == model.StatusConnected && lane.Source != model.SourceWebSignIn {
			return connectionMethodActive
		}
		if selected == method {
			return connectionMethodMissing
		}
		return connectionMethodAvailable
	}
}

func (v *View) claudeAuthState(lane LaneState) connectionMethodState {
	if lane.Source == model.SourceWebSignIn && lane.Status == model.StatusConnected {
		return connectionMethodActive
	}
	if v.Actions.WebAuthAvailable {
		return connectionMethodAvailable
	}
	return connectionMethodPlanned
}

func connectionMethodStateFor(lane LaneState, method connectionMethod, envConfigured bool) connectionMethodState {
	return connectionMethodStateSelected(lane, method, envConfigured, defaultConnectionMethod(lane.Provider))
}

// connectionMethodStateSelected reports how one method button should read.
// A working method that the user did not pick shows as available rather than
// active, so the row makes clear which route is actually in use.
func connectionMethodStateSelected(lane LaneState, method connectionMethod, envConfigured bool, selected connectionMethod) connectionMethodState {
	state := connectionMethodBaseState(lane, method, envConfigured)
	if state == connectionMethodActive && method != selected {
		return connectionMethodAvailable
	}
	return state
}

func connectionMethodBaseState(lane LaneState, method connectionMethod, envConfigured bool) connectionMethodState {
	if lane.Provider == model.ProviderClaude && method == connectionMethodAuth {
		return connectionMethodPlanned
	}
	if lane.Provider == model.ProviderClaude && method == connectionMethodOther {
		if envConfigured {
			return connectionMethodAvailable
		}
		return connectionMethodMissing
	}
	if (method == connectionMethodCLI || method == connectionMethodIDE) && lane.Status == model.StatusConnected {
		return connectionMethodActive
	}
	return connectionMethodMissing
}

// ConnectionMethodTextSize is the method chips' label size: a step below the
// card's own text so three chips and the actions share one line.
const ConnectionMethodTextSize float32 = 9.5

func connectionMethodButtonWidth(label string) float32 {
	measured := fyne.MeasureText(label, ConnectionMethodTextSize, fyne.TextStyle{Bold: true}).Width
	return max(34, measured+connectionMethodDotGap+12)
}

func (v *View) toggleConnectionPanel(id model.ProviderID, method connectionMethod) {
	v.noteActivity()
	// Tapping a method that is ready to use also picks it. A method that is
	// missing or still planned only opens its panel, so the tap that asks
	// "how do I install this?" never silently switches the active route.
	switch v.connectionMethodState(v.connectionLane(id), method) {
	case connectionMethodActive, connectionMethodAvailable:
		v.setConnectionMethod(id, method)
	}
	next := connectionPanelSelection{provider: id, method: method}
	if v.openConnectionPanel == next {
		v.openConnectionPanel = connectionPanelSelection{}
	} else {
		v.openConnectionPanel = next
	}
	v.syncConnectionPanels()
	v.resizeCurrentWidget()
}

func (v *View) closeConnectionPanel() {
	if v.openConnectionPanel == (connectionPanelSelection{}) {
		return
	}
	v.openConnectionPanel = connectionPanelSelection{}
	v.syncConnectionPanels()
	v.resizeCurrentWidget()
}

func (v *View) syncConnectionPanels() {
	for _, handles := range v.connectionCache {
		selected := handles.id == v.openConnectionPanel.provider && v.openConnectionPanel.method != ""
		if !selected {
			handles.panelOpen = false
			handles.panelView = connectionPanelView{}
			handles.panel.Objects = nil
			handles.panel.Hide()
			continue
		}
		handles.panelOpen = true
		handles.panelView = v.connectionPanel(v.connectionLane(handles.id), v.openConnectionPanel.method)
		handles.panel.Objects = []fyne.CanvasObject{handles.panelView.object}
		handles.panel.Show()
		handles.panel.Refresh()
	}
	if v.connectionsBody != nil {
		v.connectionsBody.Refresh()
	}
}

// connectionButton sizes a button to its own label so translations never get
// clipped. The caller's width acts as a minimum, not a fixed size.
func connectionButton(button *SmallButton, width float32) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(buttonWidthFor(button, width), SmallButtonHeight), button)
}

// tightButtonPadding is the side padding of the card's two text actions. They
// sit on the busiest line of the card, so they hug their labels.
const tightButtonPadding float32 = 5

func tightButtonWidth(button *SmallButton) float32 {
	return buttonWidthFor(button, 0) - 2*ButtonLabelPadding + 2*tightButtonPadding
}

func tightConnectionButton(button *SmallButton) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(tightButtonWidth(button), SmallButtonHeight), button)
}

// flowRows puts objects on one line and starts another whenever the next one
// would pass width, so a row of buttons wraps instead of widening its card.
func flowRows(objects []fyne.CanvasObject, width float32) fyne.CanvasObject {
	rows := container.NewVBox()
	current := container.NewHBox()
	used := float32(0)
	for _, object := range objects {
		needed := object.MinSize().Width
		if len(current.Objects) > 0 {
			if used+theme.Padding()+needed > width {
				rows.Add(current)
				current = container.NewHBox()
				used = 0
			} else {
				used += theme.Padding()
			}
		}
		used += needed
		current.Add(object)
	}
	if len(rows.Objects) == 0 {
		return current
	}
	rows.Add(current)
	return rows
}

// buttonWidthFor measures a button's label at its own font size and adds
// symmetric padding, clamped to at least the requested minimum.
func buttonWidthFor(button *SmallButton, minimum float32) float32 {
	if button == nil || button.Label == "" {
		return minimum
	}
	size := float32(13)
	if button.Outlined {
		size = SettingsTextSize
	}
	measured := fyne.MeasureText(button.Label, size, fyne.TextStyle{Bold: true}).Width
	return max(minimum, measured+2*ButtonLabelPadding)
}

func (v *View) connectionLane(id model.ProviderID) LaneState {
	for _, lane := range v.state.Lanes {
		if lane.Provider == id {
			return lane
		}
	}
	return LaneState{Provider: id, Status: model.StatusUnavailable}
}

func (v *View) connectionStatusText(lane LaneState) string {
	if lane.Status != model.StatusConnected && lane.ErrorKey != "" {
		return v.text(lane.ErrorKey)
	}
	switch lane.Status {
	case model.StatusConnected:
		// A lane riding out a failed refresh is still connected and still
		// shows its rows, but the card says the numbers are the last good
		// ones rather than claiming a fresh read that did not happen.
		if lane.StaleFor > 0 {
			return v.text(i18n.KeyConnectionStale)
		}
		return v.text(i18n.KeyConnected)
	case model.StatusLoggedOut:
		return v.text(i18n.KeyErrorNotLoggedIn)
	case model.StatusOutdated:
		return v.text(i18n.KeyErrorCLIOutdated)
	default:
		return v.text(i18n.KeyDisconnected)
	}
}

func (v *View) connectionDetailParts(lane LaneState) []string {
	lastRefresh := v.formatTimestamp(v.state.LastRefresh)
	details := make([]string, 0, 3)
	if model.IsCodexAccount(lane.Provider) {
		if lane.CLIPath != "" {
			details = append(details, fmt.Sprintf(v.text(i18n.KeyCLIPath), compactConnectionPath(lane.CLIPath)))
		}
		if lane.CLIVersion != "" {
			details = append(details, fmt.Sprintf(v.text(i18n.KeyCLIVersion), lane.CLIVersion))
		}
		if v.laneCreditsVisible(lane) {
			details = append(details, v.creditsText(lane.Credits))
		}
	}
	if lane.Provider == model.ProviderAntigravity {
		if !lane.FetchedAt.IsZero() {
			lastRefresh = v.formatTimestamp(lane.FetchedAt)
		}
		source := lane.Source
		if source == "" || source == "Local LSP" {
			source = v.text(i18n.KeyLocalLSP)
		}
		details = append(details, fmt.Sprintf(v.text(i18n.KeySource), source))
	}
	details = append(details, fmt.Sprintf(v.text(i18n.KeyLastRefresh), lastRefresh))
	return details
}

const connectionDetailSeparator = "  ·  "

func (v *View) connectionDetailText(lane LaneState) string {
	return strings.Join(v.connectionDetailParts(lane), connectionDetailSeparator)
}

// connectionDetailLines splits the detail facts over two lines when one
// would run past width. A fact is never cut in the middle.
func (v *View) connectionDetailLines(lane LaneState, width float32) (first, second string) {
	parts := v.connectionDetailParts(lane)
	fits := func(text string) bool {
		return fyne.MeasureText(text, 9.5, fyne.TextStyle{}).Width <= width
	}
	split := len(parts)
	for split > 1 && !fits(strings.Join(parts[:split], connectionDetailSeparator)) {
		split--
	}
	return strings.Join(parts[:split], connectionDetailSeparator), strings.Join(parts[split:], connectionDetailSeparator)
}

// connectionDetailLabels is the same facts as a panel's body.
func (v *View) connectionDetailLabels(lane LaneState) []fyne.CanvasObject {
	first, second := v.connectionDetailLines(lane, connectionPanelInnerWidth)
	labels := []fyne.CanvasObject{textLabel(first, 9.5, v.colors.Secondary, false, false)}
	if second != "" {
		labels = append(labels, textLabel(second, 9.5, v.colors.Secondary, false, false))
	}
	return labels
}

// setConnectionDetail fills the two detail lines, hiding the second while it
// has nothing to say.
func (v *View) setConnectionDetail(handles *connectionView, lane LaneState) {
	first, second := v.connectionDetailLines(lane, handles.detailWidth)
	setCanvasText(handles.detail, first, v.colors.Secondary)
	setCanvasText(handles.detailMore, second, v.colors.Secondary)
	if (second == "") == handles.detailMore.Visible() {
		if second == "" {
			handles.detailMore.Hide()
		} else {
			handles.detailMore.Show()
		}
		if v.connectionsBody != nil {
			v.connectionsBody.Refresh()
		}
	}
}

func compactConnectionPath(path string) string {
	const maximum = 50
	if len([]rune(path)) <= maximum {
		return path
	}
	runes := []rune(path)
	return string(runes[:18]) + "…" + string(runes[len(runes)-(maximum-19):])
}

type connectionGuideState uint8

const (
	connectionGuideUnknown connectionGuideState = iota
	connectionGuideInstall
	connectionGuideSignIn
	connectionGuideUpdate
)

func connectionGuideFor(lane LaneState) connectionGuideState {
	switch {
	case lane.Error == model.ErrCLINotInstalled || lane.Status == model.StatusUnavailable && lane.Error == "":
		return connectionGuideInstall
	case lane.Error == model.ErrNotLoggedIn || lane.Status == model.StatusLoggedOut:
		return connectionGuideSignIn
	case lane.Error == model.ErrCLIOutdated || lane.Status == model.StatusOutdated:
		return connectionGuideUpdate
	default:
		return connectionGuideUnknown
	}
}

func (v *View) connectionPanel(lane LaneState, method connectionMethod) connectionPanelView {
	closeButton := NewOutlinedSmallButton(v.text(i18n.KeyConnectionPanelClose), v.text(i18n.KeyConnectionPanelClose), v.closeConnectionPanel, v.colors)
	result := connectionPanelView{closeButton: closeButton}
	var content []fyne.CanvasObject
	var actions []fyne.CanvasObject

	switch {
	case model.AccountFamily(lane.Provider) == model.ProviderCodex && method == connectionMethodAuth:
		content = []fyne.CanvasObject{helpParagraphs(v.text(i18n.KeyConnectionCodexAuthHint), theme.ColorNameDisabled, false, connectionPanelTextWidth)}
		signInLabel := v.text(i18n.KeyConnectionSignIn)
		if v.authSignedIn(lane) {
			content = append([]fyne.CanvasObject{v.authSignedInNotice()}, content...)
			signInLabel = v.text(i18n.KeyConnectionSignInAgain)
		}
		signIn := NewOutlinedSmallButton(signInLabel, signInLabel, func() {
			if v.Actions.SignIn != nil {
				v.Actions.SignIn(lane.Provider)
			}
		}, v.colors)
		signIn.SetDisabled(v.Actions.DemoMode || v.Actions.SignIn == nil)
		for _, busy := range v.signingIn {
			if busy {
				signIn.SetDisabled(true)
			}
		}
		actions = append(actions, connectionButton(signIn, 80))
		if v.signingIn[lane.Provider] {
			cancel := NewOutlinedSmallButton(v.text(i18n.KeyConnectionCancelSignIn), v.text(i18n.KeyConnectionCancelSignIn), func() {
				if v.Actions.CancelSignIn != nil {
					v.Actions.CancelSignIn(lane.Provider)
				}
			}, v.colors)
			actions = append(actions, connectionButton(cancel, 80))
		}
	case model.IsGrokAccount(lane.Provider) && method == connectionMethodAuth:
		if !v.Actions.WebAuthAvailable {
			content = []fyne.CanvasObject{textLabel(v.text(i18n.KeyConnectionAuthPlanned), 9.5, v.colors.Secondary, false, false)}
			break
		}
		content = []fyne.CanvasObject{helpParagraphs(v.text(i18n.KeyConnectionGrokAuthWebHint), theme.ColorNameDisabled, false, connectionPanelTextWidth)}
		signInLabel := v.text(i18n.KeyConnectionSignIn)
		if v.authSignedIn(lane) {
			content = append([]fyne.CanvasObject{v.authSignedInNotice()}, content...)
			signInLabel = v.text(i18n.KeyConnectionSignInAgain)
		}
		signIn := NewOutlinedSmallButton(signInLabel, signInLabel, func() {
			if v.Actions.SignIn != nil {
				v.Actions.SignIn(lane.Provider)
			}
		}, v.colors)
		actions = append(actions, connectionButton(signIn, 80))
	case model.AccountFamily(lane.Provider) == model.ProviderClaude && method == connectionMethodAuth:
		if !v.Actions.WebAuthAvailable {
			content = []fyne.CanvasObject{textLabel(v.text(i18n.KeyConnectionAuthPlanned), 9.5, v.colors.Secondary, false, false)}
			break
		}
		content = []fyne.CanvasObject{helpParagraphs(v.text(i18n.KeyConnectionAuthWebHint), theme.ColorNameDisabled, false, connectionPanelTextWidth)}
		signInLabel := v.text(i18n.KeyConnectionSignIn)
		if v.authSignedIn(lane) {
			content = append([]fyne.CanvasObject{v.authSignedInNotice()}, content...)
			signInLabel = v.text(i18n.KeyConnectionSignInAgain)
		}
		// The panel stays open through the sign-in so the result shows here.
		signIn := NewOutlinedSmallButton(signInLabel, signInLabel, func() {
			if v.Actions.SignIn != nil {
				// The account that asked signs in to its own profile.
				v.Actions.SignIn(lane.Provider)
			}
		}, v.colors)
		actions = append(actions, connectionButton(signIn, 80))
	case model.AccountFamily(lane.Provider) == model.ProviderClaude && method == connectionMethodOther:
		_, configured := os.LookupEnv(claudeOAuthTokenEnv)
		message := v.text(i18n.KeyConnectionEnvConfigured)
		if !configured {
			message = fmt.Sprintf(v.text(i18n.KeyConnectionEnvHint), claudeOAuthTokenEnv)
		}
		content = []fyne.CanvasObject{helpParagraphs(message, theme.ColorNameDisabled, false, connectionPanelTextWidth)}
	case lane.Provider == model.ProviderAntigravity && lane.Status != model.StatusConnected:
		// One guide covers both routes: either a signed-in agy CLI or a
		// running IDE connects the lane.
		content = []fyne.CanvasObject{
			helpParagraphs(v.text(i18n.KeyConnectionIDEGuide), theme.ColorNameDisabled, false, connectionPanelTextWidth),
		}
		rescanButton := v.connectionRescanButton(lane.Provider)
		actions = append(actions, connectionButton(rescanButton, 74))
		result.rescanButton = rescanButton
	case method == connectionMethodCLI && lane.Status != model.StatusConnected:
		switch connectionGuideFor(lane) {
		case connectionGuideInstall:
			return v.connectionInstallPanel(lane.Provider, closeButton)
		case connectionGuideSignIn:
			return v.connectionSignInPanel(lane.Provider, closeButton)
		case connectionGuideUpdate:
			return v.connectionUpdatePanel(lane, closeButton)
		}
		content = v.connectionDetailLabels(lane)
		actions = append(actions, connectionButton(v.connectionRescanButton(lane.Provider), 74))
	case method == connectionMethodIDE && lane.Status != model.StatusConnected:
		content = []fyne.CanvasObject{
			helpParagraphs(v.text(i18n.KeyConnectionIDEGuide), theme.ColorNameDisabled, false, connectionPanelTextWidth),
		}
		rescanButton := v.connectionRescanButton(lane.Provider)
		actions = append(actions, connectionButton(rescanButton, 74))
		result.rescanButton = rescanButton
	default:
		content = v.connectionDetailLabels(lane)
	}
	actions = append(actions, connectionButton(closeButton, 54))
	result.object = v.connectionPanelCard(content, actions)
	return result
}

func (v *View) connectionInstallPanel(id model.ProviderID, closeButton *SmallButton) connectionPanelView {
	name, installCommand, signIn, verify, searchPaths := connectionInstallDetails(id)
	title := textLabel(fmt.Sprintf(v.text(i18n.KeyConnectionPanelInstallTitle), name), SettingsTextSize, v.colors.Text, true, false)
	installStep, installCopy := v.connectionCommandRow("1. "+fmt.Sprintf(v.text(i18n.KeyConnectionInstallStep1), installCommand), installCommand, id)
	signInStep, signInCopy := v.connectionCommandRow("2. "+fmt.Sprintf(v.text(i18n.KeyConnectionInstallStep2), signIn), connectionSignInCommand(id), id)
	verifyStep, verifyCopy := v.connectionCommandRow("3. "+fmt.Sprintf(v.text(i18n.KeyConnectionInstallStep3), verify), verify, id)
	steps := []fyne.CanvasObject{
		installStep, signInStep, verifyStep,
		helpParagraphs(fmt.Sprintf(v.text(i18n.KeyConnectionSearchPaths), searchPaths)+" — "+v.text(i18n.KeyConnectionAutoDetect), theme.ColorNameDisabled, false, connectionPanelTextWidth),
	}
	hint, authButton := v.accountAuthAlternative(id, false)
	if hint != nil {
		steps = append(steps, hint)
	}
	rescanButton := v.connectionRescanButton(id)
	docsButton := v.connectionDocsButton(id)
	actions := []fyne.CanvasObject{
		connectionButton(rescanButton, 74),
		connectionButton(docsButton, 104),
		connectionButton(closeButton, 54),
	}
	if authButton != nil {
		actions = append(actions, connectionButton(authButton, 100))
	}
	return connectionPanelView{
		object:       v.connectionPanelCard(append([]fyne.CanvasObject{title}, steps...), actions),
		rescanButton: rescanButton,
		docsButton:   docsButton,
		closeButton:  closeButton,
		copyButtons:  []*SmallButton{installCopy, signInCopy, verifyCopy},
		authButton:   authButton,
	}
}

// rescanFeedback is how long a rescan button stays marked as working. A rescan
// that finds nothing new changes nothing else on the card, so without the mark
// the button looks dead.
const rescanFeedback = 1500 * time.Millisecond

// settleRescan clears the mark once it has run its course. Tests replace it so
// no timer outlives the view it would redraw.
var settleRescan = func(redraw func()) {
	time.AfterFunc(rescanFeedback, func() { fyne.Do(redraw) })
}

// authSignedIn reports whether the account is being read through its Auth
// sign-in right now, which is when the Auth panel says so and offers to sign
// in again instead of for the first time.
func (v *View) authSignedIn(lane LaneState) bool {
	return lane.Status == model.StatusConnected && v.selectedConnectionMethod(lane.Provider) == connectionMethodAuth
}

func (v *View) authSignedInNotice() fyne.CanvasObject {
	return textLabel("✓ "+v.text(i18n.KeyConnectionAuthSignedIn), SettingsTextSize, v.colors.Connected, true, false)
}

func (v *View) connectionRescanButton(id model.ProviderID) *SmallButton {
	label := v.text(i18n.KeyRescan)
	busy := time.Since(v.rescanStarted[id]) < rescanFeedback
	if busy {
		label += " …"
	}
	button := NewOutlinedSmallButton(label, v.text(i18n.KeyRescan), func() {
		if v.rescanStarted == nil {
			v.rescanStarted = make(map[model.ProviderID]time.Time)
		}
		v.rescanStarted[id] = time.Now()
		v.syncConnectionPanels()
		settleRescan(v.syncConnectionPanels)
		if v.Actions.Inspect != nil {
			v.Actions.Inspect(id)
		}
	}, v.colors)
	button.SetDisabled(busy)
	return button
}

func (v *View) connectionDocsButton(id model.ProviderID) *SmallButton {
	return NewOutlinedSmallButton(v.text(i18n.KeyOpenInstallDocs), v.text(i18n.KeyOpenInstallDocs), func() {
		if v.Actions.OpenURL != nil {
			_ = v.Actions.OpenURL(connectionInstallURL(id))
		}
	}, v.colors)
}

func (v *View) connectionSignInPanel(id model.ProviderID, closeButton *SmallButton) connectionPanelView {
	name, _, _, _, _ := connectionInstallDetails(id)
	command, copyButton := v.connectionCommandRow("1. "+fmt.Sprintf(v.text(i18n.KeyConnectionSignInStep1), connectionSignInCommand(id)), connectionSignInCommand(id), id)
	content := []fyne.CanvasObject{
		textLabel(fmt.Sprintf(v.text(i18n.KeyConnectionPanelSignInTitle), name), SettingsTextSize, v.colors.Text, true, false),
		command,
		textLabel("2. "+v.text(i18n.KeyConnectionSignInStep2), 9.5, v.colors.Secondary, false, false),
	}
	panel := v.connectionGuidePanel(id, content, closeButton, true)
	panel.copyButtons = []*SmallButton{copyButton}
	return panel
}

func (v *View) accountAuthAlternative(id model.ProviderID, cliInstalled bool) (fyne.CanvasObject, *SmallButton) {
	switch model.AccountFamily(id) {
	case model.ProviderClaude:
		if !v.Actions.WebAuthAvailable {
			return nil, nil
		}
	case model.ProviderCodex:
		if !cliInstalled {
			return nil, nil
		}
	default:
		if !model.IsGrokAccount(id) || !v.Actions.WebAuthAvailable {
			return nil, nil
		}
	}
	hintKey := i18n.KeyConnectionAuthAlternative
	if model.AccountFamily(id) == model.ProviderCodex {
		hintKey = i18n.KeyConnectionCodexAuthAlternative
	}
	hint := textLabel(v.text(hintKey), 9.5, v.colors.Secondary, false, false)
	button := NewOutlinedSmallButton(v.text(i18n.KeyConnectionSignInWithAuth), v.text(i18n.KeyConnectionSignInWithAuth), func() {
		v.setConnectionMethod(id, connectionMethodAuth)
		if v.Actions.SignIn != nil {
			v.Actions.SignIn(id)
		}
	}, v.colors)
	button.SetDisabled(v.Actions.DemoMode || v.Actions.SignIn == nil)
	return hint, button
}

func (v *View) connectionUpdatePanel(lane LaneState, closeButton *SmallButton) connectionPanelView {
	name, installCommand, _, _, _ := connectionInstallDetails(lane.Provider)
	content := []fyne.CanvasObject{textLabel(fmt.Sprintf(v.text(i18n.KeyConnectionPanelUpdateTitle), name), SettingsTextSize, v.colors.Text, true, false)}
	if lane.CLIVersion != "" {
		content = append(content, textLabel(fmt.Sprintf(v.text(i18n.KeyCLIVersion), lane.CLIVersion), 9.5, v.colors.Secondary, false, false))
	}
	command, copyButton := v.connectionCommandRow(fmt.Sprintf(v.text(i18n.KeyConnectionUpdateCommand), installCommand), installCommand, lane.Provider)
	content = append(content, command)
	panel := v.connectionGuidePanel(lane.Provider, content, closeButton, false)
	panel.copyButtons = []*SmallButton{copyButton}
	return panel
}

// connectionSignInCommand is the official CLI's own sign-in command. The bare
// program name would start an interactive session instead, which tells the
// user nothing about signing in.
func connectionSignInCommand(id model.ProviderID) string {
	if model.IsClaudeAccount(id) {
		return "claude auth login"
	}
	if model.IsGrokAccount(id) {
		return "grok login"
	}
	return "codex login"
}

func copyConnectionCommand(command string) {
	if app := fyne.CurrentApp(); app != nil {
		app.Clipboard().SetContent(command)
	}
}

func (v *View) connectionCommandRow(label, command string, id model.ProviderID) (fyne.CanvasObject, *SmallButton) {
	var copyButton *SmallButton
	copyButton = NewOutlinedSmallButton(v.text(i18n.KeyConnectionCopy), v.text(i18n.KeyConnectionCopy), func() {
		copyConnectionCommand(command)
		copyButton.Label = v.text(i18n.KeyConnectionCopied)
		copyButton.Refresh()
		time.AfterFunc(1500*time.Millisecond, func() {
			fyne.Do(func() {
				for _, row := range v.connectionCache {
					if row.id != id || !row.panelOpen {
						continue
					}
					for _, current := range row.panelView.copyButtons {
						if current == copyButton {
							copyButton.Label = v.text(i18n.KeyConnectionCopy)
							copyButton.Refresh()
							return
						}
					}
				}
			})
		})
	}, v.colors)
	return flowRows([]fyne.CanvasObject{textLabel(label, 9.5, v.colors.Secondary, false, false), connectionButton(copyButton, 46)}, connectionPanelInnerWidth), copyButton
}

func (v *View) connectionGuidePanel(id model.ProviderID, content []fyne.CanvasObject, closeButton *SmallButton, showAuth bool) connectionPanelView {
	rescanButton := v.connectionRescanButton(id)
	docsButton := v.connectionDocsButton(id)
	actions := []fyne.CanvasObject{connectionButton(rescanButton, 74), connectionButton(docsButton, 104), connectionButton(closeButton, 54)}
	var authButton *SmallButton
	if showAuth {
		if hint, button := v.accountAuthAlternative(id, true); hint != nil {
			authButton = button
			content = append(content, hint)
			actions = append(actions, connectionButton(authButton, 100))
		}
	}
	return connectionPanelView{object: v.connectionPanelCard(content, actions), rescanButton: rescanButton, docsButton: docsButton, closeButton: closeButton, authButton: authButton}
}

func (v *View) connectionPanelCard(content, actions []fyne.CanvasObject) fyne.CanvasObject {
	background := canvas.NewRectangle(buttonAlpha(v.colors.TitleTop, 0x8A))
	background.CornerRadius = 5
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1
	bodyObjects := append([]fyne.CanvasObject(nil), content...)
	bodyObjects = append(bodyObjects, flowRows(actions, connectionPanelInnerWidth))
	body := container.NewVBox(bodyObjects...)
	return container.NewStack(background, container.New(layout.NewCustomPaddedLayout(6, 6, 8, 8), body))
}

func connectionInstallDetails(id model.ProviderID) (name, installCommand, signIn, verify, searchPaths string) {
	switch id {
	case model.ProviderClaude, model.ProviderClaudeAuth, model.ProviderClaude3, model.ProviderClaude4, model.ProviderClaude5:
		return "Claude CLI", claudeInstallCommand, "claude auth login", "claude --version", claudeSearchPaths
	default:
		if model.IsGrokAccount(id) {
			return "Grok CLI", grokInstallCommand, "grok login", "grok --version", grokSearchPaths
		}
	}
	return "Codex CLI", codexInstallCommand, "codex login", "codex --version", codexSearchPaths
}

func connectionInstallURL(id model.ProviderID) string {
	switch id {
	case model.ProviderClaude, model.ProviderClaudeAuth, model.ProviderClaude3, model.ProviderClaude4, model.ProviderClaude5:
		return claudeInstallURL
	default:
		if model.IsGrokAccount(id) {
			return grokInstallURL
		}
	}
	return codexInstallURL
}

func connectionColorKey(id model.ProviderID) string {
	if id == model.ProviderAntigravity {
		return "antigravity"
	}
	return string(id)
}

func setCanvasText(text *canvas.Text, value string, textColor color.Color) {
	if text.Text == value && sameColor(text.Color, textColor) {
		return
	}
	text.Text = value
	text.Color = textColor
	text.Refresh()
}

func setRectangleFill(rectangle *canvas.Rectangle, fill color.Color) {
	if sameColor(rectangle.FillColor, fill) {
		return
	}
	rectangle.FillColor = fill
	rectangle.Refresh()
}

func setCircleFill(circle *canvas.Circle, fill color.Color) {
	if sameColor(circle.FillColor, fill) {
		return
	}
	circle.FillColor = fill
	circle.Refresh()
}
