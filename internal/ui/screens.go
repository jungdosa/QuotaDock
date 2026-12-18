package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	qdatetime "github.com/jungdosa/QuotaDock/internal/datetime"
	"github.com/jungdosa/QuotaDock/internal/diagnostics"
	"github.com/jungdosa/QuotaDock/internal/i18n"
	"github.com/jungdosa/QuotaDock/internal/model"
	"github.com/jungdosa/QuotaDock/internal/security"
	"github.com/jungdosa/QuotaDock/internal/settings"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Screen int

const (
	NormalScreen Screen = iota
	CompactScreen
	NanoScreen
	SettingsScreen
)

func ScreenForDisplayMode(mode settings.DisplayMode) Screen {
	switch mode {
	case settings.ModeCompact:
		return CompactScreen
	case settings.ModeNano:
		return NanoScreen
	default:
		return NormalScreen
	}
}

const (
	NormalWidth float32 = 539
	// CompactWidth grew with the reset column: the previous 260 budget is
	// preserved for icon/label/meter/percent and the measured reset column plus
	// one extra column gap is added on top, so meters keep their old width.
	CompactWidth         float32 = 312
	NanoWidth            float32 = 360
	NanoCellMinimumWidth float32 = 90
	// SettingsWidth matches the normal widget so opening settings never
	// changes the window's width; everything inside is laid out to fit it.
	SettingsWidth float32 = NormalWidth
	// The widths left inside the page padding, a section card, a connection
	// card and a connection panel, in that order. Rows that could outgrow
	// them wrap or stack instead of widening the window.
	settingsInnerWidth        float32 = SettingsWidth - 60
	connectionCardInnerWidth  float32 = settingsInnerWidth - 3 - 4 - 14
	connectionPanelInnerWidth float32 = connectionCardInnerWidth - 16
	connectionPanelTextWidth  float32 = connectionPanelInnerWidth - 8
	SettingsHeight            float32 = 680
	// SettingsMaxHeight is where the settings window stops growing and its
	// body starts to scroll; it fits a 1080p work area at 100% scaling.
	SettingsMaxHeight      float32 = 900
	WindowCornerRadius     float32 = 8
	CompactIconWidth       float32 = 16
	CompactColumnGap       float32 = 2
	CompactPaddingLeft     float32 = 4
	CompactPaddingRight    float32 = 8
	CompactLabelPadding    float32 = 10
	CompactLabelMinWidth   float32 = 40
	CompactLabelMaxWidth   float32 = 140
	CompactPercentTextSize float32 = 12
	CompactHundredTextSize float32 = 11
	CompactPercentMargin   float32 = 8
	CompactPercentLead     float32 = 2
	CompactSymbolTextSize  float32 = 9
	CompactPercentOffset   float32 = -2
	CompactResetTextSize   float32 = 10
	// CompactAccountNameTextSize is the account name above a Claude group. It
	// sits two points above the reset type it used to borrow: at 10 the name was
	// the smallest thing on the screen even though it labels a whole group. It
	// now matches the row labels in size and stays quieter than them through
	// colour and weight instead.
	CompactAccountNameTextSize float32 = 12
	CompactResetPadding        float32 = 6
	CompactMeterMinWidth       float32 = 46
	CompactMeterHeight         float32 = 7
	CompactMeterGap            float32 = 2
	CompactDividerInset        float32 = 7
	CompactDividerPaddingY     float32 = 3
	CompactDividerAlpha        uint8   = 0x3D
	CompactRowHeight           float32 = 22
	UsageHeaderTextSize        float32 = 14
	UsageHeaderRowHeight       float32 = 19
	NanoBodyHeight             float32 = 26
	// NanoLabelTextSize is nano-scoped only: compact/normal type tokens
	// are separate constants, so this bump never leaks into other modes. The
	// row line height stays pinned to the former 7.5px metric (nanoRowHeight),
	// so the nano window height does not change.
	NanoLabelTextSize          float32 = 8.5
	nanoLabelReferenceTextSize float32 = 7.5
	NanoUsageBarHeight         float32 = 6
	NanoResetBarHeight         float32 = 2
	NanoResetGap               float32 = 1
	NanoLineGap                float32 = 2
	NormalRowGap               float32 = 4
	// NormalRowHeight was 38 while the tallest thing a row holds — the
	// percentage band over the meter over the reset bar — measures 29. The nine
	// spare points were multiplied by every row on the screen.
	NormalRowHeight float32 = 32
	// NormalBodyRowGap replaces the layout's own 6-point padding between rows.
	// Thirteen of those gaps on a four-provider window came to more than a
	// provider group's worth of height on their own.
	NormalBodyRowGap float32 = 2
	// NormalDividerGapBelow opens the space between a group divider and the
	// header beneath it. With the rows pulled tight, the line sat as close to
	// the next provider's name as to the last row above it, and the groups
	// stopped reading as groups; the extra room goes below the line only, so
	// each line still closes the group it follows.
	NormalDividerGapBelow float32 = 5
	NormalMeterHeight     float32 = 10
	// The normal-mode reset bar is thicker than compact/nano's 2px: the
	// row has the room, and 2px vanishes on high-DPI and dark themes.
	NormalResetBarHeight float32 = 3
	NormalResetBarGap    float32 = 1
	TitleBarHeight       float32 = 38
	TitleTextSize        float32 = 14
	TitleVersionTextSize float32 = 11
	LaneHeaderTextSize   float32 = 14
	PlanChipTextSize     float32 = 9
	CreditsTextSize      float32 = 10.5
	PlanChipPaddingX     float32 = 5
	PlanChipPaddingY     float32 = 1.5
	LaneHeaderChipGap    float32 = 6
	LaneHeaderIconGap    float32 = 6
	NormalResetLineGap   float32 = -2
	NormalLabelTextSize  float32 = 12
	NormalMetaTextSize   float32 = 11.5
	CompactLabelTextSize float32 = 12
	SettingsTextSize     float32 = 11
	ThresholdTextSize    float32 = 9
	// ThresholdLabelTextSize is the warning and danger names beside their sliders.
	ThresholdLabelTextSize float32 = 10
	// ButtonLabelPadding keeps translated button labels from touching the border.
	ButtonLabelPadding float32 = 9
	// The percentage sits in a band directly above the meter, flush with its right end.
	NormalPercentBandHeight float32 = 15
	NormalPercentInset      float32 = 1
	TooltipTextSize         float32 = 10.5
	TooltipGap              float32 = 4
	TooltipMargin           float32 = 4
	TooltipDelay                    = 400 * time.Millisecond
)

// Normal-mode label column sizing mirrors compact mode: the column is only as
// wide as the widest label of the *current* language plus a fixed gap, so adding
// a locale never widens the layout for everyone.
const (
	NormalLabelPadding    float32 = 6
	NormalLabelMinWidth   float32 = 56
	NormalLabelMaxWidth   float32 = 150
	NormalPercentTextSize float32 = 13
	// The reset column is measured the same way the label column is. It was a
	// flat 140 while its contents came to 71, and because the block is centred
	// in the column the leftover opened as a gap on either side of the reset
	// time. The ceiling keeps the old width as the limit, so a longer date
	// format or a wider locale still fits.
	NormalResetPadding float32 = 8
	// NormalResetLeadingInset keeps the left-aligned reset block off the
	// meter's right end; the column grows by the same amount so the widest
	// date still fits.
	NormalResetLeadingInset float32 = 5
	NormalResetMinWidth     float32 = 70
	NormalResetMaxWidth     float32 = 140
)

var normalFixedColumns = []float32{0, NormalResetMaxWidth}

func (v *View) normalLabelWidth(lanes []LaneState) float32 {
	maximum := float32(0)
	for _, lane := range lanes {
		for _, row := range lane.Rows {
			width := fyne.MeasureText(v.usageRowLabel(lane, row), NormalLabelTextSize, fyne.TextStyle{Bold: true}).Width
			maximum = max(maximum, width)
		}
		if len(lane.Rows) == 0 {
			maximum = max(maximum, fyne.MeasureText(v.laneStatusText(lane), NormalLabelTextSize, fyne.TextStyle{Bold: true}).Width)
		}
	}
	return min(NormalLabelMaxWidth, max(NormalLabelMinWidth, float32(math.Ceil(float64(maximum+NormalLabelPadding)))))
}

func normalRowColumnsFor(labelWidth float32) []float32 {
	return normalRowColumnsWith(labelWidth, NormalResetMaxWidth)
}

func normalRowColumnsWith(labelWidth, resetWidth float32) []float32 {
	return []float32{labelWidth, 0, resetWidth}
}

// normalResetWidth sizes the reset column the way compact already sizes its
// own: from the widest string the format can produce, not from the values on
// screen right now. Measuring live values would let the column breathe as a
// countdown ticked from "4h 18m" to "4h 8m", moving the meters beside it.
//
// The block is left-aligned after a fixed leading inset, so every row's reset
// time starts the same distance from its meter.
func (v *View) normalResetWidth() float32 {
	maximum := float32(0)
	// The countdown renders bold, but it is measured without: a theme is not
	// obliged to carry a bold monospace face, and asking for one it lacks takes
	// the process down inside the font cache. The date line below is the wider
	// of the two anyway, and the column's padding covers the difference.
	for _, pattern := range []string{"23h 59m", "6d 23h"} {
		maximum = max(maximum, fyne.MeasureText(pattern, NormalMetaTextSize, fyne.TextStyle{Monospace: true}).Width)
	}
	// A December date at two minutes to midnight is the widest moment every
	// supported format can render, so the column fits the longest reset time a
	// year can produce whatever language and format are in use.
	widest, err := qdatetime.FormatUnix(time.Date(2026, time.December, 28, 23, 58, 0, 0, time.Local).Unix(), time.Local, v.resolvedLanguage(), qdatetime.Format(v.config.DateTimeFormat))
	if err == nil {
		maximum = max(maximum, fyne.MeasureText(widest, NormalMetaTextSize, fyne.TextStyle{Monospace: true}).Width)
	}
	return min(NormalResetMaxWidth, max(NormalResetMinWidth, float32(math.Ceil(float64(maximum+NormalResetPadding+NormalResetLeadingInset)))))
}

var normalRowColumns = normalRowColumnsFor(120)

type Actions struct {
	BeginWindowDrag func() (int, int, error)
	MoveWindow      func(int, int) error
	EndWindowDrag   func()
	ToggleCompact   func()
	SetDisplayMode  func(settings.DisplayMode)
	OpenContextMenu func(fyne.Position)
	Refresh         func()
	ResizeWindow    func(fyne.Size)
	OpenSettings    func()
	Minimize        func()
	Close           func()
	CloseSettings   func()
	ConfigChanged   func(settings.Config)
	Inspect         func(model.ProviderID)
	Reconnect       func(model.ProviderID)
	// SignIn opens the embedded browser so the user can sign in to a provider
	// that supports the Auth method. Nil when no provider offers it.
	SignIn                 func(model.ProviderID)
	CheckUpdate            func()
	OpenURL                func(string) error
	Activity               func()
	AppVersion             string
	DemoMode               bool
	FirstRun               bool
	TrayPromotionSupported bool
	// WebAuthAvailable reports whether the embedded browser sign-in can run,
	// so the Claude Auth method reads as available instead of planned.
	WebAuthAvailable bool
	CancelSignIn     func(model.ProviderID)
}
type View struct {
	settingsScroll          *container.Scroll
	signingIn               map[model.ProviderID]bool
	Canvas                  fyne.Canvas
	Catalog                 *i18n.Catalog
	SystemLanguage          i18n.Language
	Actions                 Actions
	config                  settings.Config
	colors                  BrandColors
	state                   ViewState
	Root                    *fyne.Container
	Normal                  *fyne.Container
	Compact                 *fyne.Container
	Nano                    *fyne.Container
	Settings                *fyne.Container
	normalBody, compactBody *fyne.Container
	// Header wraps hold the full-width caption strips: the strip sits
	// outside the padded body so its titlebar tone reaches both window edges.
	normalHeaderWrap    *fyne.Container
	normalIntro         *fyne.Container
	firstRunEligible    bool
	firstRunDismissed   bool
	rescanStarted       map[model.ProviderID]time.Time
	compactHeaderWrap   *fyne.Container
	nanoBody            *fyne.Container
	lastRefreshText     *canvas.Text
	helpPopup           *widget.PopUp
	palettePopup        *widget.PopUp
	tooltipLayer        *fyne.Container
	tooltipObject       fyne.CanvasObject
	tooltipTimer        *time.Timer
	tooltipOwner        tooltipAnchor
	tooltipMu           sync.Mutex
	refreshButtons      []*SmallButton
	refreshing          bool
	connectionsBody     *fyne.Container
	normalCache         *normalBodyView
	compactCache        *compactBodyView
	nanoCache           *nanoBodyView
	connectionCache     []*connectionView
	openConnectionPanel connectionPanelSelection
	warningEntry        *widget.Entry
	dangerEntry         *widget.Entry
	warningSlider       *widget.Slider
	dangerSlider        *widget.Slider
	lastResizeRequest   fyne.Size
	screen              Screen
	// These belong to a reordering drag in progress: the arrangement it is
	// trying out, the provider it grabbed, the order and the slot geometry it
	// started from. All are cleared at rest, and nothing reaches the settings
	// file until the drag ends.
	dragOrder       []string
	dragLane        string
	dragBase        []string
	dragBounds      []laneBound
	dragGrabOffset  float32
	dragPlateHeight float32
	normalReorder   *LaneReorderSurface
	compactReorder  *LaneReorderSurface
	// nanoBar is the vertical title strip, held only while nano is standing on
	// its end so the window can be sized to whichever of the strip and the
	// readout is taller. It is nil in every other layout.
	nanoBar *fyne.Container
}

func NewView(c fyne.Canvas, catalog *i18n.Catalog, systemLanguage i18n.Language, config settings.Config, actions Actions) *View {
	validated := config.Validated()
	v := &View{Canvas: c, Catalog: catalog, SystemLanguage: systemLanguage, Actions: actions, config: validated, colors: currentBrandColors(validated.Theme), state: defaultViewState(), firstRunEligible: actions.FirstRun && !actions.DemoMode && ScreenForDisplayMode(validated.DisplayMode) == NormalScreen}
	v.build()
	// Start on the screen the settings ask for. Starting on the normal screen
	// and switching afterwards asked the window for the normal size first, so
	// a widget saved in nano came up at the wrong size for a frame before it
	// snapped to the right one — logged as a 539-wide request preceding a
	// 136-wide one on every nano launch.
	v.Show(ScreenForDisplayMode(validated.DisplayMode))
	return v
}
func (v *View) build() {
	v.Normal = v.buildNormal()
	v.Compact = v.buildCompact()
	v.Nano = v.buildNano()
	v.Settings = v.buildSettings()
	// The tooltip layer sits above every screen but is made of plain canvas
	// objects only, so pointer events fall straight through to the controls
	// underneath (the Fyne equivalent of pointer-events: none). A widget.PopUp
	// must never be used here: its full-canvas overlay consumes the first click.
	v.tooltipLayer = container.NewWithoutLayout()
	v.Root = container.NewStack(v.Normal, v.Compact, v.Nano, v.Settings, v.tooltipLayer)
}
func (v *View) Show(screen Screen) {
	v.dismissTooltip()
	v.dismissPalette()
	v.noteActivity()
	v.screen = screen
	switch screen {
	case NormalScreen:
		v.config.DisplayMode = settings.ModeNormal
	case CompactScreen:
		v.config.DisplayMode = settings.ModeCompact
	case NanoScreen:
		v.config.DisplayMode = settings.ModeNano
	}
	v.renderCurrentScreen()
	v.Normal.Hide()
	v.Compact.Hide()
	v.Nano.Hide()
	v.Settings.Hide()
	switch screen {
	case CompactScreen:
		v.Compact.Show()
	case NanoScreen:
		v.Nano.Show()
	case SettingsScreen:
		v.Settings.Show()
	default:
		v.Normal.Show()
	}
}
func (v *View) Screen() Screen { return v.screen }
func (v *View) SetState(state ViewState) {
	v.dismissPalette()
	v.noteActivity()
	v.state = cloneState(state)
	for i := range v.state.Lanes {
		lane := &v.state.Lanes[i]
		sortLaneRows(lane.Provider, lane.Rows)
		assignUniqueDisplayLabels(lane.Rows)
	}
	v.renderCurrentScreen()
	v.refreshLastRefreshText()
	v.resizeCurrentWidget()
}
func (v *View) SetConfig(config settings.Config) {
	v.noteActivity()
	oldLanguage := v.config.Language
	oldTheme := v.config.Theme
	oldWarningsEnabled := v.config.WarningsEnabled
	oldShowClaude := v.config.ShowClaude
	oldShowClaudeAuth := v.config.ShowClaudeAuth
	oldClaudeAccounts := v.config.ClaudeAccounts
	oldCodexAccounts, oldShowCodex := v.config.CodexAccounts, v.config.ShowCodex
	oldGrokAccounts := v.config.GrokAccounts
	oldNanoVertical := v.config.NanoVertical
	current := v.screen

	v.config = config.Validated()
	v.colors = currentBrandColors(v.config.Theme)
	v.updateUsageColumnHeaders()
	v.syncThresholdEntries()
	if v.Actions.ConfigChanged != nil {
		v.Actions.ConfigChanged(v.config)
	}
	// Nano's orientation moves the title bar from the top edge to the right one,
	// which is a different frame rather than a different arrangement inside the
	// same one, so it rebuilds like a theme or language change does.
	if (oldLanguage != v.config.Language || oldTheme != v.config.Theme || oldWarningsEnabled != v.config.WarningsEnabled || oldShowClaude != v.config.ShowClaude || oldShowClaudeAuth != v.config.ShowClaudeAuth || oldShowCodex != v.config.ShowCodex || oldNanoVertical != v.config.NanoVertical) && v.Root != nil {
		v.rebuildScreens(current)
		v.resizeCurrentWidget()
		return
	}
	if (oldClaudeAccounts != v.config.ClaudeAccounts || oldCodexAccounts != v.config.CodexAccounts || oldGrokAccounts != v.config.GrokAccounts) && v.Root != nil {
		// Adding or removing an account changes the connection list. Rebuilding
		// the usage screens here made the + and − buttons wait on the whole window.
		v.Settings = v.buildSettings()
		if len(v.Root.Objects) >= 4 {
			v.Root.Objects[3] = v.Settings
			v.Root.Refresh()
		}
		if current == SettingsScreen {
			v.Show(SettingsScreen)
		}
		v.refreshLastRefreshText()
		v.resizeCurrentWidget()
		return
	}
	v.renderCurrentScreen()
	// Timestamps follow the date/time setting, so a format change must
	// repaint the footer and refresh tooltips without waiting for new data.
	v.refreshLastRefreshText()
	v.resizeCurrentWidget()
}

// RefreshTheme rebuilds custom canvas objects after the system theme variant
// changes. Standard Fyne widgets refresh themselves through app settings.
func (v *View) RefreshTheme() {
	if v.config.Theme != settings.ThemeSystem || v.Root == nil {
		return
	}
	nextColors := currentBrandColors(v.config.Theme)
	if nextColors.Background == v.colors.Background {
		return
	}
	current := v.screen

	v.colors = nextColors
	v.rebuildScreens(current)
}

func (v *View) rebuildScreens(current Screen) {
	v.dismissTooltip()
	v.dismissPalette()
	root := v.Root
	v.normalCache = nil
	v.compactCache = nil
	v.nanoCache = nil
	v.connectionCache = nil
	v.refreshButtons = nil
	v.Normal = v.buildNormal()
	v.Compact = v.buildCompact()
	v.Nano = v.buildNano()
	v.Settings = v.buildSettings()
	root.Objects = []fyne.CanvasObject{v.Normal, v.Compact, v.Nano, v.Settings, v.tooltipLayer}
	v.Root = root
	v.Root.Refresh()
	v.Show(current)
}
func (v *View) resizeCurrentWidget() {
	if v.Actions.ResizeWindow == nil {
		return
	}
	size := v.MinimumSize(v.screen)
	if size == v.lastResizeRequest {
		return
	}
	v.lastResizeRequest = size
	v.Actions.ResizeWindow(size)
}
func (v *View) text(key string) string {
	lang := i18n.Language(v.config.Language)
	return v.Catalog.Text(lang, v.SystemLanguage, key)
}

func (v *View) resolvedLanguage() i18n.Language {
	language := i18n.Language(v.config.Language)
	if language == i18n.System {
		language = v.SystemLanguage
	}
	if !i18n.IsSupported(language) {
		return i18n.English
	}
	return language
}

// titleButtons is the one place the title actions and their order are decided,
// so the strip vertical nano stands on its end carries the same buttons in the
// same sequence as the bar every other screen lays across the top.
//
// Nano gains one the others have no use for: the orientation toggle, which only
// governs how nano itself is drawn.
func (v *View) titleButtons(mode settings.DisplayMode) []*SmallButton {
	buttons := []*SmallButton{
		NewSmallIconButton(displayModeResource(mode, v.colors), v.displayModeTooltip(mode), v.Actions.ToggleCompact, v.colors),
	}
	if mode == settings.ModeNano {
		buttons = append(buttons, NewSmallIconButton(nanoOrientationResource(v.config.NanoVertical, v.colors), v.nanoOrientationTooltip(), v.toggleNanoOrientation, v.colors))
	}
	return append(buttons,
		v.newRefreshButton(),
		v.newThemeButton(),
		NewSmallIconButton(theme.SettingsIcon(), v.text(i18n.KeySettings), v.Actions.OpenSettings, v.colors),
		NewSmallIconButton(theme.WindowMinimizeIcon(), v.text(i18n.KeyMinimize), v.Actions.Minimize, v.colors),
		NewSmallIconButton(theme.CancelIcon(), v.text(i18n.KeyClose), v.Actions.Close, v.colors),
	)
}

func (v *View) windowTitle(mode settings.DisplayMode) *fyne.Container {
	title := textLabel(v.text(i18n.KeyAppTitle), TitleTextSize, v.colors.Text, true, false)
	titleObjects := []fyne.CanvasObject{title, v.titleVersionLabel(v.text(i18n.KeyAppTitle), TitleTextSize, v.Actions.AppVersion)}
	if v.Actions.DemoMode {
		demoText := textLabel("DEMO", 10, v.colors.Accent, true, false)
		demoBackground := canvas.NewRectangle(v.colors.PlanChip)
		demoBackground.CornerRadius = 6
		titleObjects = append(titleObjects, container.NewStack(demoBackground, container.New(layout.NewCustomPaddedLayout(2, 2, 5, 5), container.NewCenter(demoText))))
	}
	titleGroup := container.NewHBox(titleObjects...)
	buttons := v.titleButtons(mode)
	buttonObjects := make([]fyne.CanvasObject, 0, len(buttons))
	for _, button := range buttons {
		buttonObjects = append(buttonObjects, v.bindTitleButton(button))
	}
	dragTitle := container.NewStack(
		NewDragSurface(v.Actions.BeginWindowDrag, v.Actions.MoveWindow, v.Actions.EndWindowDrag),
		container.New(layout.NewCustomPaddedLayout(0, 0, 8, 0), titleGroup),
	)
	widths := make([]float32, 0, len(buttonObjects)+1)
	widths = append(widths, 0)
	for range buttonObjects {
		widths = append(widths, 24)
	}
	row := container.New(NewColumnLayout(widths, 2, TitleBarHeight), append([]fyne.CanvasObject{dragTitle}, buttonObjects...)...)
	gradient := canvas.NewLinearGradient(v.colors.TitleTop, v.colors.TitleBottom, 0)
	divider := canvas.NewRectangle(v.colors.TitleDivider)
	divider.SetMinSize(fyne.NewSize(1, 1))
	dividerOverlay := container.NewBorder(nil, divider, nil, nil)
	background := container.NewStack(gradient, dividerOverlay)
	return container.NewStack(background, row)
}

// titleVersionLabel renders "vX.Y.Z" in small secondary type, bottom-aligned
// with the neighbouring title text: both labels are centred by their em box,
// so padding the smaller one down by the height difference lines their
// bottoms up instead of their centres.
func (v *View) titleVersionLabel(titleText string, titleSize float32, appVersion string) fyne.CanvasObject {
	versionLabel := textLabel("v"+appVersion, TitleVersionTextSize, v.colors.Secondary, false, false)
	titleHeight := fyne.MeasureText(titleText, titleSize, fyne.TextStyle{Bold: true}).Height
	versionHeight := fyne.MeasureText("v"+appVersion, TitleVersionTextSize, fyne.TextStyle{}).Height
	drop := max(float32(0), titleHeight-versionHeight)
	return container.New(layout.NewCustomPaddedLayout(drop, 0, 4, 0), versionLabel)
}

func (v *View) displayModeTooltip(mode settings.DisplayMode) string {
	mode = settings.NextDisplayMode(mode)
	key := i18n.KeyDisplayNormal
	switch mode {
	case settings.ModeCompact:
		key = i18n.KeyCompact
	case settings.ModeNano:
		key = i18n.KeyNano
	}
	return fmt.Sprintf(v.text(i18n.KeyTooltipDisplay), v.text(key))
}

func (v *View) newRefreshButton() *SmallButton {
	icon := theme.ViewRefreshIcon()
	if v.refreshing {
		icon = busyResource(v.colors)
	}
	button := NewSmallIconButton(icon, v.refreshTooltip(), v.Actions.Refresh, v.colors)
	button.Disabled = v.refreshing
	v.refreshButtons = append(v.refreshButtons, button)
	return button
}

func (v *View) newThemeButton() *SmallButton {
	return NewSmallIconButton(themeModeResource(v.config.Theme, v.colors), v.themeTooltip(), v.cycleTheme, v.colors)
}

func (v *View) themeTooltip() string {
	key := i18n.KeyTooltipThemeLight
	switch v.config.Theme {
	case settings.ThemeDark:
		key = i18n.KeyTooltipThemeDark
	case settings.ThemeSystem:
		key = i18n.KeyTooltipThemeSystem
	}
	return fmt.Sprintf(v.text(i18n.KeyTooltipTheme), v.text(key))
}

func (v *View) refreshTooltip() string {
	if v.refreshing {
		return v.text(i18n.KeyLoading)
	}
	return fmt.Sprintf(v.text(i18n.KeyTooltipRefresh), v.formatTimestamp(v.state.LastRefresh))
}

// formatTimestamp renders every UI timestamp through the shared date/time
// setting, matching resetStrings so no surface bypasses the user's format.
func (v *View) formatTimestamp(value time.Time) string {
	if value.IsZero() {
		return "—"
	}
	lang := v.resolvedLanguage()
	formatted, err := qdatetime.FormatUnix(value.Unix(), time.Local, lang, qdatetime.Format(v.config.DateTimeFormat))
	if err != nil {
		return value.Local().Format("15:04")
	}
	return formatted
}

// tooltipAnchor is any canvas object that can own the shared passive tooltip.
// The tooltip re-reads the anchor's state at show time, so hovering again after
// a click always displays the freshest text.
type tooltipAnchor interface {
	fyne.CanvasObject
	tooltipActive() bool
	tooltipValue() string
}

func (v *View) bindTitleButton(button *SmallButton) *SmallButton {
	if button == nil {
		return nil
	}
	button.OnHoverStart = v.scheduleTooltip
	button.OnHoverEnd = v.dismissTooltipFor
	return button
}

func (v *View) bindToggle(toggle *Toggle) *Toggle {
	if toggle == nil {
		return nil
	}
	toggle.OnHoverStart = func(anchor *Toggle) { v.scheduleAnchorTooltip(anchor) }
	toggle.OnHoverEnd = func(anchor *Toggle) { v.dismissAnchorTooltip(anchor) }
	return toggle
}

func (v *View) bindConnectionMethodButton(button *ConnectionMethodButton) *ConnectionMethodButton {
	if button == nil {
		return nil
	}
	button.OnHoverStart = func(anchor *ConnectionMethodButton) { v.scheduleAnchorTooltip(anchor) }
	button.OnHoverEnd = func(anchor *ConnectionMethodButton) { v.dismissAnchorTooltip(anchor) }
	return button
}

func (v *View) scheduleTooltip(button *SmallButton) { v.scheduleAnchorTooltip(button) }

func (v *View) scheduleAnchorTooltip(anchor tooltipAnchor) {
	v.dismissTooltip()
	if anchor == nil || anchor.tooltipValue() == "" || v.Canvas == nil {
		return
	}
	v.tooltipMu.Lock()
	v.tooltipOwner = anchor
	v.tooltipTimer = diagnostics.AfterFunc(TooltipDelay, "tooltip_delay", func() {
		fyne.Do(func() { v.showTooltip(anchor) })
	})
	v.tooltipMu.Unlock()
}

func (v *View) showTooltip(anchor tooltipAnchor) {
	v.tooltipMu.Lock()
	if anchor == nil || v.tooltipOwner != anchor || !anchor.tooltipActive() || anchor.tooltipValue() == "" || v.Canvas == nil || v.tooltipLayer == nil {
		v.tooltipMu.Unlock()
		return
	}
	timer := v.tooltipTimer
	v.tooltipTimer = nil
	v.tooltipMu.Unlock()
	if timer != nil {
		timer.Stop()
	}

	content := v.tooltipContent(anchor.tooltipValue())
	size := content.MinSize()
	origin := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
	position := tooltipPosition(origin, anchor.Size(), size, v.Canvas.Size())

	v.tooltipMu.Lock()
	if v.tooltipOwner != anchor || !anchor.tooltipActive() {
		v.tooltipMu.Unlock()
		return
	}
	v.tooltipObject = content
	v.tooltipMu.Unlock()
	content.Resize(size)
	content.Move(position)
	v.tooltipLayer.Add(content)
	v.tooltipLayer.Refresh()
}

func (v *View) tooltipContent(value string) fyne.CanvasObject {
	background := canvas.NewRectangle(v.colors.Card)
	background.CornerRadius = 4
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1
	lines := strings.Split(value, "\n")
	labels := make([]fyne.CanvasObject, 0, len(lines))
	for _, line := range lines {
		labels = append(labels, textLabel(line, TooltipTextSize, v.colors.Text, false, false))
	}
	body := container.New(&CompactRowsLayout{Gap: 1}, labels...)
	return container.NewStack(background, container.New(layout.NewCustomPaddedLayout(3, 3, 6, 6), body))
}

func tooltipPosition(anchor fyne.Position, anchorSize, tooltipSize, canvasSize fyne.Size) fyne.Position {
	x := anchor.X + (anchorSize.Width-tooltipSize.Width)/2
	y := anchor.Y + anchorSize.Height + TooltipGap
	maxX := max(TooltipMargin, canvasSize.Width-tooltipSize.Width-TooltipMargin)
	x = min(maxX, max(TooltipMargin, x))
	if y+tooltipSize.Height > canvasSize.Height-TooltipMargin {
		y = anchor.Y - tooltipSize.Height - TooltipGap
	}
	y = max(TooltipMargin, y)
	return fyne.NewPos(x, y)
}

func (v *View) dismissTooltipFor(button *SmallButton) { v.dismissAnchorTooltip(button) }

func (v *View) dismissAnchorTooltip(anchor tooltipAnchor) {
	v.tooltipMu.Lock()
	matches := v.tooltipOwner == anchor
	v.tooltipMu.Unlock()
	if matches {
		v.dismissTooltip()
	}
}

func (v *View) dismissTooltip() {
	v.tooltipMu.Lock()
	timer := v.tooltipTimer
	object := v.tooltipObject
	v.tooltipTimer = nil
	v.tooltipObject = nil
	v.tooltipOwner = nil
	v.tooltipMu.Unlock()
	if timer != nil {
		timer.Stop()
	}
	if object != nil && v.tooltipLayer != nil {
		v.tooltipLayer.Remove(object)
		v.tooltipLayer.Refresh()
	}
}

func (v *View) cycleTheme() {
	cfg := v.config
	switch cfg.Theme {
	case settings.ThemeLight:
		cfg.Theme = settings.ThemeDark
	case settings.ThemeDark:
		cfg.Theme = settings.ThemeSystem
	default:
		cfg.Theme = settings.ThemeLight
	}
	v.SetConfig(cfg)
}

func (v *View) SetRefreshing(refreshing bool) {
	if v.refreshing == refreshing {
		return
	}
	v.refreshing = refreshing
	v.noteActivity()
	v.refreshLastRefreshText()
	for _, button := range v.refreshButtons {
		if refreshing {
			button.SetIcon(busyResource(v.colors))
		} else {
			button.SetIcon(theme.ViewRefreshIcon())
		}
		button.SetDisabled(refreshing)
	}
}

func (v *View) noteActivity() {
	if v.Actions.Activity != nil {
		v.Actions.Activity()
	}
}

type DragSurface struct {
	widget.BaseWidget
	OnDragStart func() (int, int, error)
	OnDrag      func(int, int) error
	OnDragEnd   func()
	dragging    bool
	grabOffsetX int
	grabOffsetY int
}

var _ fyne.Draggable = (*DragSurface)(nil)

func NewDragSurface(onDragStart func() (int, int, error), onDrag func(int, int) error, onDragEnd func()) *DragSurface {
	d := &DragSurface{OnDragStart: onDragStart, OnDrag: onDrag, OnDragEnd: onDragEnd}
	d.ExtendBaseWidget(d)
	return d
}
func (d *DragSurface) Dragged(_ *fyne.DragEvent) {
	if !d.dragging {
		if d.OnDragStart == nil {
			return
		}
		offsetX, offsetY, err := d.OnDragStart()
		if err != nil {
			return
		}
		d.grabOffsetX = offsetX
		d.grabOffsetY = offsetY
		d.dragging = true
	}
	if d.OnDrag != nil {
		_ = d.OnDrag(d.grabOffsetX, d.grabOffsetY)
	}
}
func (d *DragSurface) DragEnd() {
	if !d.dragging {
		return
	}
	d.dragging = false
	d.grabOffsetX = 0
	d.grabOffsetY = 0
	if d.OnDragEnd != nil {
		d.OnDragEnd()
	}
}
func (d *DragSurface) CreateRenderer() fyne.WidgetRenderer {
	return &singleRenderer{object: canvas.NewRectangle(color.Transparent), min: fyne.NewSize(1, TitleBarHeight)}
}

type NanoSurface struct {
	widget.BaseWidget
	drag        *DragSurface
	onTapped    func()
	onSecondary func(fyne.Position)
}

var _ fyne.Tappable = (*NanoSurface)(nil)
var _ fyne.SecondaryTappable = (*NanoSurface)(nil)
var _ fyne.Draggable = (*NanoSurface)(nil)

func NewNanoSurface(onDragStart func() (int, int, error), onDrag func(int, int) error, onDragEnd, onTapped func(), onSecondary func(fyne.Position)) *NanoSurface {
	s := &NanoSurface{drag: NewDragSurface(onDragStart, onDrag, onDragEnd), onTapped: onTapped, onSecondary: onSecondary}
	s.ExtendBaseWidget(s)
	return s
}

func (s *NanoSurface) Tapped(*fyne.PointEvent) {
	if s.onTapped != nil {
		s.onTapped()
	}
}

func (s *NanoSurface) TappedSecondary(event *fyne.PointEvent) {
	if s.onSecondary != nil && event != nil {
		s.onSecondary(event.Position)
	}
}

func (s *NanoSurface) Dragged(event *fyne.DragEvent) { s.drag.Dragged(event) }
func (s *NanoSurface) DragEnd()                      { s.drag.DragEnd() }
func (s *NanoSurface) CreateRenderer() fyne.WidgetRenderer {
	return &singleRenderer{object: canvas.NewRectangle(color.Transparent), min: fyne.NewSize(1, NanoBodyHeight)}
}

func (v *View) roundedScreen(background color.Color, content fyne.CanvasObject) *fyne.Container {
	page := canvas.NewRectangle(background)
	page.CornerRadius = WindowCornerRadius
	return container.NewStack(page, content)
}

func (v *View) buildNormal() *fyne.Container {
	v.normalBody = container.New(&CompactRowsLayout{Gap: NormalBodyRowGap})
	v.normalHeaderWrap = container.NewStack()
	v.normalIntro = container.NewVBox()
	v.renderNormalBody()
	// The reorder surface is stacked directly on the body, not on the padded
	// wrapper, so a drag position and a row position are the same number.
	v.normalReorder = v.newLaneReorderSurface()
	padded := container.New(layout.NewCustomPaddedLayout(4, 8, 12, 12), container.NewStack(v.normalBody, v.normalReorder))
	v.lastRefreshText = textLabel(v.lastRefreshLabel(), 9.5, v.colors.Text, false, true)
	v.lastRefreshText.Alignment = fyne.TextAlignTrailing
	footer := container.New(layout.NewCustomPaddedLayout(0, 6, 12, 12), v.lastRefreshText)
	top := container.NewBorder(v.normalIntro, nil, nil, nil, v.normalHeaderWrap)
	body := container.NewBorder(top, footer, nil, nil, padded)
	return v.roundedScreen(v.colors.Background, container.NewBorder(v.windowTitle(settings.ModeNormal), nil, nil, nil, body))
}
func (v *View) buildCompact() *fyne.Container {
	v.compactBody = container.New(&CompactRowsLayout{Gap: 1})
	v.compactReorder = v.newLaneReorderSurface()
	v.compactHeaderWrap = container.NewStack()
	v.renderCompactBody()
	rows := container.New(layout.NewCustomPaddedLayout(2, 2, CompactPaddingLeft, CompactPaddingRight), container.NewStack(v.compactBody, v.compactReorder))
	content := container.NewBorder(v.compactHeaderWrap, nil, nil, nil, rows)
	return v.roundedScreen(v.colors.Background, container.NewBorder(v.windowTitle(settings.ModeCompact), nil, nil, nil, content))
}
func (v *View) buildNano() *fyne.Container {
	v.nanoBody = container.New(layout.NewGridLayoutWithColumns(1))
	v.renderNanoBody()
	visual := container.New(layout.NewCustomPaddedLayout(3, 3, 4, 4), v.nanoBody)
	gestures := NewNanoSurface(v.Actions.BeginWindowDrag, v.Actions.MoveWindow, v.Actions.EndWindowDrag, func() {
		if v.Actions.SetDisplayMode != nil {
			v.Actions.SetDisplayMode(settings.ModeCompact)
		}
	}, v.Actions.OpenContextMenu)
	body := container.NewStack(visual, gestures)
	if v.config.NanoVertical {
		// The bar moves to the right edge and the cards stack beneath each
		// other, so the readout parks against the side of a screen instead of
		// along the top of one.
		v.nanoBar = v.windowTitleVertical()
		// The strip is held to its width only. The border layout hands the
		// right edge the whole window height, and a wrapper that also fixed
		// the height left a bare band of window background beneath the last
		// button whenever the cards ran taller than the actions — measured on
		// the real frame as the only spare space in the upright window.
		strip := container.New(&NanoBarLayout{Width: NanoBarWidth}, v.nanoBar)
		return v.roundedScreen(v.colors.Background, container.NewBorder(nil, nil, nil, strip, body))
	}
	v.nanoBar = nil
	return v.roundedScreen(v.colors.Background, container.NewBorder(v.windowTitle(settings.ModeNano), nil, nil, nil, body))
}
func (v *View) renderNormalBody() {
	v.syncFirstRunCard()
	v.syncNormalBody()
}
func (v *View) renderCompactBody() { v.syncCompactBody() }
func (v *View) renderNanoBody()    { v.syncNanoBody() }
func (v *View) lastRefreshLabel() string {
	if v.refreshing {
		return v.text(i18n.KeyLoading)
	}
	return fmt.Sprintf(v.text(i18n.KeyLastRefresh), v.formatTimestamp(v.state.LastRefresh))
}
func (v *View) refreshLastRefreshText() {
	if v.lastRefreshText != nil {
		setCanvasText(v.lastRefreshText, v.lastRefreshLabel(), v.colors.Text)
	}
	tooltip := v.refreshTooltip()
	dismiss := false
	for _, button := range v.refreshButtons {
		button.Tooltip = tooltip
		v.tooltipMu.Lock()
		dismiss = dismiss || v.tooltipOwner == button
		v.tooltipMu.Unlock()
	}
	if dismiss {
		v.dismissTooltip()
	}
}

// laneOrder is the single answer to "which provider comes first". Every screen
// asks it, so a drag in one of them moves the provider in all of them. It
// normalizes on each call rather than trusting the stored list, which lets a
// test build a View from a bare Config.
//
// A drag in progress answers with the arrangement it is trying out, so the
// screens redraw as the pointer travels while the settings file stays as it
// was until the drag ends.
func (v *View) laneOrder() []string {
	if v.dragOrder != nil {
		return v.dragOrder
	}
	return settings.NormalizeLaneOrder(v.config.LaneOrder)
}

// claudeAccountsShown reports which Claude accounts are drawn and whether
// more than one is, which is what decides between the plain "Claude" label
// and the per-account names. An account is drawn when it exists, Claude is
// shown, and it is within the configured count. The first account is the one
// exception: its Auto fallback shares the second account's browser profile,
// so that duplicate is hidden. Explicit Auth uses its own profile.
func claudeAccountsShown(lanes map[model.ProviderID]LaneState, config settings.Config) (shown map[model.ProviderID]bool, several bool) {
	shown = make(map[model.ProviderID]bool, settings.MaxClaudeAccounts)
	count := 0
	for _, id := range model.ClaudeAccountIDs() {
		lane, present := lanes[id]
		if !present || !config.ShowClaude || model.ClaudeAccountIndex(id) > claudeAccountCount(config) {
			continue
		}
		if id == model.ProviderClaude && claudeAccountCount(config) >= 2 && lane.Source == model.SourceWebSignIn && config.ConnectionMethods[string(id)] != settings.ConnectionMethodAuth {
			continue
		}
		shown[id] = true
		count++
	}
	return shown, count >= 2
}

func (v *View) claudeAccountsShown(lanes map[model.ProviderID]LaneState) (map[model.ProviderID]bool, bool) {
	return claudeAccountsShown(lanes, v.config)
}

// claudeAccountCount is how many Claude accounts a config asks for, read the
// way validation resolves it: the count, raised to two by the older flag. The
// screens read it through here rather than from the field so a config that
// has set the flag but not yet been validated still shows its second account.
func claudeAccountCount(config settings.Config) int {
	count := max(1, config.ClaudeAccounts)
	if config.ShowClaudeAuth && count < 2 {
		count = 2
	}
	return min(settings.MaxClaudeAccounts, count)
}

// antigravityRowsFor keeps only the readings whose half of the Antigravity
// lane the user still shows.
func (v *View) antigravityRowsFor(lane LaneState) LaneState {
	filtered := lane
	filtered.Rows = nil
	for _, row := range lane.Rows {
		gemini := antigravityRowIsGemini(row)
		if gemini && v.config.ShowAGGemini || !gemini && v.config.ShowAGClaude {
			filtered.Rows = append(filtered.Rows, row)
		}
	}
	return filtered
}

func (v *View) laneVisible(id model.ProviderID) bool {
	switch id {
	case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
		return v.config.ShowCodex && model.CodexAccountIndex(id) <= accountCount(v.config, id)
	case model.ProviderAntigravity:
		return v.config.ShowAGGemini || v.config.ShowAGClaude
	default:
		if model.IsGrokAccount(id) {
			return v.config.ShowGrok && model.GrokAccountIndex(id) <= accountCount(v.config, id)
		}
	}
	return false
}

func (v *View) visibleLanes() []LaneState {
	lanes := make(map[model.ProviderID]LaneState, len(v.state.Lanes))
	for _, lane := range v.state.Lanes {
		lanes[lane.Provider] = lane
	}
	shown, several := v.claudeAccountsShown(lanes)
	out := []LaneState{}
	for _, entry := range v.laneOrder() {
		id := model.ProviderID(entry)
		lane, present := lanes[id]
		if !present {
			continue
		}
		if model.IsClaudeAccount(id) {
			if !shown[id] {
				continue
			}
			lane.Name = claudeAccountDisplayName(v.config, id, several)
			out = append(out, lane)
			continue
		}
		if model.IsCodexAccount(id) || model.IsGrokAccount(id) {
			lane.Name = accountDisplayName(v.config, id)
		}
		switch id {
		case model.ProviderAntigravity:
			if !v.laneVisible(id) {
				continue
			}
			lane = v.antigravityRowsFor(lane)
		default:
			if !v.laneVisible(id) {
				continue
			}
		}
		out = append(out, lane)
	}
	return out
}

func claudeAccountDisplayName(config settings.Config, id model.ProviderID, dual bool) string {
	if !dual {
		return "Claude"
	}
	// The first two keep the names they have always had; later accounts are
	// numbered until the user names them.
	switch index := model.ClaudeAccountIndex(id); {
	case id == model.ProviderClaudeAuth:
		return "Claude Auth"
	case index >= 3:
		return fmt.Sprintf("Claude %d", index)
	}
	return "Claude CLI"
}
func antigravityRowIsGemini(row UsageRowState) bool {
	return strings.Contains(strings.ToLower(row.Label), "gemini")
}
func (v *View) laneHeader(lane LaneState) fyne.CanvasObject {
	object, _ := v.makeLaneHeader(lane)
	return object
}
func (v *View) laneStatusText(l LaneState) string {
	if l.ErrorKey != "" {
		return v.text(l.ErrorKey)
	}
	return "—"
}
func (v *View) normalStatusRow(lane LaneState) fyne.CanvasObject {
	object, _ := v.makeNormalStatusRow(lane)
	return object
}
func (v *View) compactStatusRow(lane LaneState) fyne.CanvasObject {
	object, _ := v.makeCompactStatusRow(lane)
	return object
}
func (v *View) displayPercent(row UsageRowState) float64 {
	if v.config.UsageMode == settings.UsageRemaining {
		return 100 - row.Percent
	}
	return row.Percent
}

// resetRemainingPercent drives every reset-time bar: it always shows the
// remaining share of the window, draining toward the reset moment, regardless
// of the Used/Remaining display method. One consistent reading in all modes:
// a full bar means the window just reset, an empty bar means reset is due.
func (v *View) resetRemainingPercent(row UsageRowState, now time.Time) float64 {
	return 100 - resetProgress(row, now)
}

// resetBarColor keeps every reset-time bar achromatic and quiet: the bar
// never borrows provider or severity hues, so it stays readable next to a
// warning-colored meter in all three display modes.
func (v *View) resetBarColor() color.Color {
	return buttonAlpha(v.colors.Text, 0x48)
}
func (v *View) severity(percent float64) (model.AlertLevel, color.Color) {
	level := model.AlertNormal
	if v.config.WarningsEnabled {
		level = model.ClassifyUsage(percent, v.config.WarningPercent, v.config.DangerPercent)
	}
	var clr color.Color = v.colors.PercentNormal
	switch level {
	case model.AlertWarning:
		clr = v.colors.PaletteColor(v.config.WarningColor)
	case model.AlertDanger:
		clr = v.colors.PaletteColor(v.config.DangerColor)
	}
	return level, clr
}
func providerColorID(id model.ProviderID, row UsageRowState, c settings.Config) string {
	return c.ProviderColors[providerColorKey(id, row)]
}
func providerColorKey(id model.ProviderID, row UsageRowState) string {
	if model.IsClaudeAccount(id) {
		return string(id)
	}
	if model.IsCodexAccount(id) {
		return string(id)
	}
	if model.IsGrokAccount(id) {
		return string(id)
	}
	if antigravityRowIsGemini(row) {
		return "antigravity-gemini"
	}
	return "antigravity"
}
func (v *View) showProviderPalette(meter *SegmentedMeter, key string) {
	if v.Canvas == nil || meter == nil {
		return
	}
	current := v.config.ProviderColors[key]
	defaultID := settings.Default().ProviderColors[key]
	selectColor := func(id string) {
		cfg := v.config
		cfg.ProviderColors[key] = id
		v.SetConfig(cfg)
	}
	v.showColorPalette(meter, current, defaultID, true, selectColor)
}

// showColorPalette is the single palette surface for provider meters and
// warning/danger controls. Callers choose whether the provider-default reset
// swatch is present; the 16 allowlisted colors and popup geometry stay shared.
func (v *View) showColorPalette(anchor fyne.CanvasObject, current, defaultID string, includeReset bool, selectColor func(string)) {
	if v.Canvas == nil || anchor == nil {
		return
	}
	v.dismissPalette()
	v.noteActivity()
	choose := func(id string) {
		v.dismissPalette()
		if selectColor != nil {
			selectColor(id)
		}
	}
	objects := make([]fyne.CanvasObject, 0, 20)
	if includeReset {
		objects = append(objects, NewPaletteSwatch(v.colors.PaletteColor(defaultID), current == defaultID, true, func() { choose(defaultID) }, v.colors))
	}
	for _, paletteID := range security.PaletteIDs() {
		id := paletteID
		selected := current == id && (!includeReset || current != defaultID)
		objects = append(objects, NewPaletteSwatch(v.colors.PaletteColor(id), selected, false, func() { choose(id) }, v.colors))
	}
	for len(objects)%5 != 0 {
		objects = append(objects, layout.NewSpacer())
	}
	grid := container.NewGridWithColumns(5, objects...)
	background := canvas.NewRectangle(v.colors.Card)
	background.CornerRadius = 8
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1
	content := container.NewStack(background, container.New(layout.NewCustomPaddedLayout(7, 7, 7, 7), grid))
	popup := widget.NewPopUp(content, v.Canvas)
	size := content.MinSize()
	popup.Resize(size)
	position := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor)
	x := position.X
	y := position.Y + anchor.Size().Height + 3
	canvasSize := v.Canvas.Size()
	if x+size.Width > canvasSize.Width {
		x = canvasSize.Width - size.Width - 4
	}
	if x < 4 {
		x = 4
	}
	if y+size.Height > canvasSize.Height {
		y = position.Y - size.Height - 3
	}
	if y < 4 {
		y = 4
	}
	v.palettePopup = popup
	popup.ShowAtPosition(fyne.NewPos(x, y))
}
func (v *View) dismissPalette() {
	if v.palettePopup != nil {
		v.palettePopup.Hide()
		v.palettePopup = nil
	}
}
func (v *View) normalUsageRow(lane LaneState, row UsageRowState) fyne.CanvasObject {
	object, _ := v.makeNormalUsageRow(lane, row, time.Now())
	return object
}
func (v *View) compactUsageRow(lane LaneState, row UsageRowState, showIcon bool) fyne.CanvasObject {
	object, _ := v.makeCompactUsageRow(lane, row, showIcon, v.compactLabelWidth(v.visibleLanes()), time.Now())
	return object
}

// laneIconKind picks the mark for a whole provider group. Antigravity is the
// only lane that draws two different logos across its rows, so its header
// follows the first row it actually shows — which is the mark compact already
// puts at the top of that same group.
func laneIconKind(lane LaneState) ProviderIconKind {
	if len(lane.Rows) > 0 {
		return providerIconKind(lane, lane.Rows[0])
	}
	return providerIconKind(lane, UsageRowState{})
}

func providerIconKind(lane LaneState, row UsageRowState) ProviderIconKind {
	switch lane.Provider {
	case model.ProviderClaude, model.ProviderClaudeAuth, model.ProviderClaude3, model.ProviderClaude4, model.ProviderClaude5:
		return ProviderIconClaude
	case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
		return ProviderIconCodex
	case model.ProviderAntigravity:
		if antigravityRowIsGemini(row) {
			return ProviderIconGemini
		}
		return ProviderIconAGClaude
	default:
		if model.IsGrokAccount(lane.Provider) {
			return ProviderIconGrok
		}
	}
	return ProviderIconClaude
}
func (v *View) usageRowLabel(lane LaneState, row UsageRowState) string {
	language := i18n.Language(v.config.Language)
	if language == i18n.System {
		language = v.SystemLanguage
	}
	if language == i18n.Korean {
		return koreanUsageLabel(lane, row)
	}
	return englishUsageLabel(lane, row)
}

func (v *View) compactLabelWidth(lanes []LaneState) float32 {
	maximum := float32(0)
	for _, lane := range lanes {
		for _, row := range lane.Rows {
			width := fyne.MeasureText(v.usageRowLabel(lane, row), CompactLabelTextSize, fyne.TextStyle{Bold: true}).Width
			maximum = max(maximum, width)
		}
	}
	return min(CompactLabelMaxWidth, max(CompactLabelMinWidth, float32(math.Ceil(float64(maximum+CompactLabelPadding)))))
}

type compactWidthBudget struct {
	Icon          float32
	Label         float32
	Meter         float32
	MeterMinimum  float32
	Percent       float32
	Reset         float32
	Gaps          float32
	Padding       float32
	RequiredTotal float32
	Total         float32
}

func compactPercentTextWidth() float32 {
	maximum := float32(0)
	for value := 0; value <= 100; value++ {
		number := strconv.Itoa(value)
		numberSize := CompactPercentTextSize
		if value == 100 {
			numberSize = CompactHundredTextSize
		}
		width := fyne.MeasureText(number, numberSize, fyne.TextStyle{Bold: true}).Width +
			fyne.MeasureText("%", CompactSymbolTextSize, fyne.TextStyle{Bold: true}).Width
		maximum = max(maximum, width)
	}
	return maximum
}

func compactPercentColumnWidth() float32 {
	return float32(math.Ceil(float64(compactPercentTextWidth() + CompactPercentMargin)))
}

// compactResetColumnWidth sizes the reset column for the widest countdown
// resetStrings can produce, so every row's reset time right-aligns on one edge.
func compactResetColumnWidth() float32 {
	maximum := float32(0)
	for _, pattern := range []string{"23h 59m", "6d 23h"} {
		maximum = max(maximum, fyne.MeasureText(pattern, CompactResetTextSize, fyne.TextStyle{Monospace: true}).Width)
	}
	return float32(math.Ceil(float64(maximum + CompactResetPadding)))
}

func compactLayoutWidthBudget(labelWidth float32) compactWidthBudget {
	budget := compactWidthBudget{
		Icon:         CompactIconWidth,
		Label:        labelWidth,
		MeterMinimum: CompactMeterMinWidth,
		Percent:      compactPercentColumnWidth(),
		Reset:        compactResetColumnWidth(),
		Gaps:         4 * CompactColumnGap,
		Padding:      CompactPaddingLeft + CompactPaddingRight,
	}
	budget.RequiredTotal = budget.Icon + budget.Label + budget.MeterMinimum + budget.Percent + budget.Reset + budget.Gaps + budget.Padding
	budget.Meter = max(float32(1), CompactWidth-budget.Icon-budget.Label-budget.Percent-budget.Reset-budget.Gaps-budget.Padding)
	budget.Total = budget.Icon + budget.Label + budget.Meter + budget.Percent + budget.Reset + budget.Gaps + budget.Padding
	return budget
}

func compactRowColumns(labelWidth float32) []float32 {
	budget := compactLayoutWidthBudget(labelWidth)
	return []float32{budget.Icon, budget.Label, 0, budget.Percent, budget.Reset}
}
func koreanUsageLabel(lane LaneState, row UsageRowState) string {
	if model.IsClaudeAccount(lane.Provider) && strings.Contains(strings.ToLower(row.Label), "fable") {
		return "Fable 주간"
	}
	if lane.Provider == model.ProviderAntigravity {
		group := "Claude"
		if antigravityRowIsGemini(row) {
			group = "Gemini"
		}
		if period := koreanUsagePeriodLabel(row.WindowMinutes); period != "" {
			return group + " " + period
		}
		return group
	}
	if model.IsCodexAccount(lane.Provider) {
		// A model-scoped limit names its group ("Spark 세션"); the account-wide
		// limit keeps the bare period, as the lane header already says Codex.
		if group := codexRowGroup(row); group != "" {
			if period := koreanUsagePeriodLabel(row.WindowMinutes); period != "" {
				return group + " " + period
			}
			return group
		}
	}
	if row.DisplayLabel != "" {
		localized := koreanDisplayLabel(row.DisplayLabel)
		if localized != row.DisplayLabel || strings.Contains(row.DisplayLabel, " · ") || strings.Contains(row.DisplayLabel, " (") {
			return localized
		}
	}
	if period := koreanUsagePeriodLabel(row.WindowMinutes); period != "" {
		return period
	}
	if row.DisplayLabel != "" {
		return row.DisplayLabel
	}
	return usageLabel(row, false)
}
func koreanDisplayLabel(label string) string {
	for _, base := range []string{"Weekly", "주간"} {
		if strings.HasPrefix(label, base+" · ") || strings.HasPrefix(label, base+" (") || label == base {
			return "주간" + strings.TrimPrefix(label, base)
		}
	}
	for _, base := range []string{"Session", "세션"} {
		if strings.HasPrefix(label, base+" · ") || strings.HasPrefix(label, base+" (") || label == base {
			return "세션" + strings.TrimPrefix(label, base)
		}
	}
	return label
}
func koreanUsagePeriodLabel(minutes int) string {
	switch {
	case minutes == 300:
		return "세션"
	case minutes >= 10080:
		return "주간"
	default:
		return ""
	}
}
func englishUsageLabel(lane LaneState, row UsageRowState) string {
	if model.IsClaudeAccount(lane.Provider) && strings.Contains(strings.ToLower(row.Label), "fable") {
		return "Fable Weekly"
	}
	if lane.Provider == model.ProviderAntigravity {
		group := "Claude"
		if antigravityRowIsGemini(row) {
			group = "Gemini"
		}
		if period := usagePeriodLabel(row.WindowMinutes); period != "" {
			return group + " " + period
		}
		return group
	}
	if model.IsCodexAccount(lane.Provider) {
		// Mirrors the Korean path: model-scoped rows say which model, the
		// account-wide row says only the period.
		if group := codexRowGroup(row); group != "" {
			if period := usagePeriodLabel(row.WindowMinutes); period != "" {
				return group + " " + period
			}
			return group
		}
	}
	if strings.Contains(row.DisplayLabel, " · ") || strings.Contains(row.DisplayLabel, "(") {
		return row.DisplayLabel
	}
	if period := usagePeriodLabel(row.WindowMinutes); period != "" {
		return period
	}
	if row.DisplayLabel != "" {
		return row.DisplayLabel
	}
	return usageLabel(row, false)
}
func usagePeriodLabel(minutes int) string {
	switch {
	case minutes == 300:
		return "Session"
	case minutes >= 10080:
		return "Weekly"
	default:
		return ""
	}
}
func usageLabel(row UsageRowState, compact bool) string {
	if !compact && row.DisplayLabel != "" {
		return row.DisplayLabel
	}
	value := row.Label
	if compact {
		switch value {
		case "Claude and GPT models", "Claude/GPT Models":
			return "AG Claude"
		case "Gemini Models":
			return "AG Gemini"
		}
	} else {
		suffix := ""
		if row.WindowMinutes == 300 {
			suffix = " 5H"
		} else if row.WindowMinutes >= 10080 {
			suffix = " 7D"
		}
		switch value {
		case "Claude and GPT models", "Claude/GPT Models":
			return "Claude/GPT" + suffix
		case "Gemini Models":
			return "Gemini" + suffix
		}
	}
	if len([]rune(value)) > 14 {
		return string([]rune(value)[:14])
	}
	return value
}

func wrapMonospace(value string, maxWidth, textSize float32) []string {
	words := strings.Fields(value)
	if len(words) == 0 {
		return []string{"—"}
	}
	lines := []string{}
	current := ""
	for _, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if current != "" && fyne.MeasureText(candidate, textSize, fyne.TextStyle{Monospace: true}).Width > maxWidth {
			lines = append(lines, current)
			current = word
		} else {
			current = candidate
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func resetProgress(row UsageRowState, now time.Time) float64 {
	if row.DisplayOverride {
		return 100 - clampPercent(row.DisplayRemainingPercent)
	}
	if row.ResetsAt.IsZero() || row.WindowMinutes <= 0 {
		return 0
	}
	remaining := row.ResetsAt.Sub(now).Minutes()
	return 100 - clampPercent(remaining/float64(row.WindowMinutes)*100)
}
func resetStrings(row UsageRowState, now time.Time, c settings.Config, systemLanguages ...i18n.Language) (string, string) {
	if row.DisplayOverride {
		return row.DisplayRemaining, row.DisplayReset
	}
	if row.ResetsAt.IsZero() {
		return "—", "—"
	}
	d := row.ResetsAt.Sub(now)
	if d < 0 {
		d = 0
	}
	totalHours := int(d.Hours())
	var until string
	if totalHours >= 24 {
		until = fmt.Sprintf("%dd %dh", totalHours/24, totalHours%24)
	} else {
		until = fmt.Sprintf("%dh %02dm", totalHours, int(d.Minutes())%60)
	}
	systemLanguage := i18n.English
	if len(systemLanguages) > 0 {
		systemLanguage = systemLanguages[0]
	}
	language := i18n.Language(c.Language)
	if language == i18n.System {
		language = systemLanguage
	}
	if !i18n.IsSupported(language) {
		language = i18n.English
	}
	at, _ := qdatetime.FormatUnix(row.ResetsAt.Unix(), time.Local, language, qdatetime.Format(c.DateTimeFormat))
	return until, at
}

func (v *View) buildSettings() *fyne.Container {
	content := container.NewVBox(
		v.section(v.text(i18n.KeyGroupUsage), v.usageSettings()),
		v.section(v.text(i18n.KeyGroupBehavior), v.behaviorSettings()),
		v.section(v.text(i18n.KeyGroupDisplay), v.displaySettings()),
		v.section(v.text(i18n.KeyGroupConnections), v.connectionSettings()),
	)
	closeSettings := func() {
		if v.Actions.CloseSettings != nil {
			v.Actions.CloseSettings()
			return
		}
		v.Show(ScreenForDisplayMode(v.config.DisplayMode))
	}
	back := NewSmallIconButton(theme.NavigateBackIcon(), v.text(i18n.KeyTooltipBack), closeSettings, v.colors)
	bar := v.settingsTitleBar(back, v.Actions.AppVersion, closeSettings)
	page := canvas.NewRectangle(v.colors.SettingsBackground)
	page.CornerRadius = WindowCornerRadius
	// More accounts or a longer translation can make the settings taller
	// than a display. Past SettingsMaxHeight the title stays fixed and
	// everything below it scrolls; shorter settings show whole, unscrolled.
	var settingsBody fyne.CanvasObject = content
	v.settingsScroll = nil
	if content.MinSize().Height+bar.MinSize().Height+12+theme.Padding() > SettingsMaxHeight {
		v.settingsScroll = container.NewVScroll(content)
		settingsBody = v.settingsScroll
	}
	body := container.NewBorder(bar, nil, nil, nil, container.New(layout.NewCustomPaddedLayout(4, 8, 12, 12), settingsBody))
	return container.NewStack(page, body)
}

func (v *View) settingsTitleBar(back *SmallButton, appVersion string, closeSettings func()) *fyne.Container {
	// Identical product mark to the widget titlebars — same size and the same
	// all-caps text (mixed case reads smaller at an equal point size) — then
	// the version on the shared baseline and the screen name.
	product := container.NewHBox(
		textLabel(v.text(i18n.KeyAppTitle), TitleTextSize, v.colors.Text, true, false),
		v.titleVersionLabel(v.text(i18n.KeyAppTitle), TitleTextSize, appVersion),
		container.New(layout.NewCustomPaddedLayout(0, 0, 6, 0), textLabel(v.text(i18n.KeySettingsTitle), TitleTextSize, v.colors.Text, true, false)),
	)
	dragProduct := container.NewStack(
		NewDragSurface(v.Actions.BeginWindowDrag, v.Actions.MoveWindow, v.Actions.EndWindowDrag),
		product,
	)
	back = v.bindTitleButton(back)
	help := v.bindTitleButton(NewSmallIconButton(theme.HelpIcon(), v.text(i18n.KeyHelp), v.showHelp, v.colors))
	themeButton := v.bindTitleButton(v.newThemeButton())
	update := v.bindTitleButton(NewOutlinedSmallButton(v.text(i18n.KeyUpdate), v.text(i18n.KeyUpdate), func() {
		v.noteActivity()
		if v.Actions.CheckUpdate != nil {
			v.Actions.CheckUpdate()
		}
	}, v.colors))
	done := v.bindTitleButton(NewPrimarySmallButton(v.text(i18n.KeyDone), v.text(i18n.KeyDone), closeSettings, v.colors))
	separator := canvas.NewRectangle(buttonAlpha(v.colors.TitleDivider, 0xA0))
	separator.SetMinSize(fyne.NewSize(1, 16))
	separatorCell := container.NewCenter(separator)
	widths := []float32{24, 0, 24, 24, 1, buttonWidthFor(update, 68), buttonWidthFor(done, 48)}
	gaps := []float32{6, 6, 6, 8, 8, 6}
	title := container.New(NewGapColumnLayout(widths, gaps, TitleBarHeight), back, dragProduct, themeButton, help, separatorCell, update, done)
	divider := canvas.NewRectangle(v.colors.TitleDivider)
	divider.SetMinSize(fyne.NewSize(1, 1))
	content := container.NewBorder(nil, divider, nil, nil, title)
	gradient := canvas.NewLinearGradient(v.colors.TitleTop, v.colors.TitleBottom, 0)
	return container.NewStack(gradient, content)
}
func helpRichText(text string, colorName fyne.ThemeColorName, bold bool, width, height float32) fyne.CanvasObject {
	content := widget.NewRichText(&widget.TextSegment{
		Style: widget.RichTextStyle{
			ColorName: colorName,
			Inline:    true,
			TextStyle: fyne.TextStyle{Bold: bold},
		},
		Text: text,
	})
	content.Wrapping = fyne.TextWrapWord
	return container.NewGridWrap(fyne.NewSize(width, height), content)
}

// helpParagraphs lays out help copy at a fixed width and as tall as the text
// needs once wrapped. Each line break in the text starts a paragraph of its
// own, so a translation that runs longer grows the card instead of spilling
// over the line below it.
func helpParagraphs(text string, colorName fyne.ThemeColorName, bold bool, width float32) fyne.CanvasObject {
	paragraphs := container.NewVBox()
	for _, paragraph := range strings.Split(text, "\n") {
		if strings.TrimSpace(paragraph) == "" {
			continue
		}
		content := widget.NewRichText(&widget.TextSegment{
			Style: widget.RichTextStyle{
				ColorName: colorName,
				Inline:    true,
				TextStyle: fyne.TextStyle{Bold: bold},
			},
			Text: paragraph,
		})
		content.Wrapping = fyne.TextWrapWord
		// A wrapped text only knows its height after it has been given a width.
		content.Resize(fyne.NewSize(width, content.MinSize().Height))
		paragraphs.Add(container.NewGridWrap(fyne.NewSize(width, content.MinSize().Height), content))
	}
	return paragraphs
}

// A help popup sits inside the settings window, so it is sized from the same
// width: the popup, then the text column inside its card padding.
const (
	helpPopupWidth    float32 = SettingsWidth - 24
	helpCardTextWidth float32 = helpPopupWidth - 32 - 4 - 4 - 20 - 20
)

func (v *View) helpProviderCard(title, description, retry string, accent color.Color) fyne.CanvasObject {
	background := canvas.NewRectangle(v.colors.Card)
	background.CornerRadius = 7
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1

	providerBorder := canvas.NewRectangle(accent)
	providerBorder.CornerRadius = 2
	providerBorder.SetMinSize(fyne.NewSize(4, 1))
	text := container.NewVBox(
		textLabel(title, 13, v.colors.Text, true, false),
		helpParagraphs(description, theme.ColorNameForeground, false, helpCardTextWidth),
		helpParagraphs(retry, theme.ColorNameForeground, false, helpCardTextWidth),
	)
	content := container.New(layout.NewCustomPaddedLayout(8, 8, 10, 10), text)
	bordered := container.NewBorder(nil, nil, providerBorder, nil, content)
	return container.NewStack(background, bordered)
}

func (v *View) showHelp() {
	if v.Canvas == nil {
		return
	}
	v.noteActivity()
	if v.helpPopup != nil {
		v.helpPopup.Hide()
	}
	closeHelp := widget.NewButton(v.text(i18n.KeyDone), func() {
		if v.helpPopup != nil {
			v.helpPopup.Hide()
			v.helpPopup = nil
		}
	})
	privacyBackground := canvas.NewRectangle(v.colors.TitleBottom)
	privacyBackground.CornerRadius = 6
	privacyBackground.StrokeColor = v.colors.CardBorder
	privacyBackground.StrokeWidth = 1
	privacy := container.NewStack(
		privacyBackground,
		container.New(layout.NewCustomPaddedLayout(6, 6, 10, 10),
			helpParagraphs(v.text(i18n.KeyHelpCredentials), theme.ColorNameDisabled, false, helpCardTextWidth),
		),
	)
	body := container.NewVBox(
		textLabel(v.text(i18n.KeyHelpTitle), 15, v.colors.Text, true, false),
		helpParagraphs(v.text(i18n.KeyHelpIntro), theme.ColorNameForeground, false, helpCardTextWidth+20),
		v.helpProviderCard(
			v.text(i18n.KeyHelpClaudeTitle),
			v.text(i18n.KeyHelpClaude),
			v.text(i18n.KeyHelpClaudeRetry),
			v.colors.PaletteColor(v.config.ProviderColors["claude"]),
		),
		v.helpProviderCard(
			v.text(i18n.KeyHelpCodexTitle),
			v.text(i18n.KeyHelpCodex),
			v.text(i18n.KeyHelpCodexRetry),
			v.colors.PaletteColor(v.config.ProviderColors["codex"]),
		),
		v.helpProviderCard(
			v.text(i18n.KeyHelpAntigravityTitle),
			v.text(i18n.KeyHelpAntigravity),
			v.text(i18n.KeyHelpAntigravityRetry),
			v.colors.PaletteColor(v.config.ProviderColors["antigravity"]),
		),
		privacy,
		container.NewHBox(layout.NewSpacer(), closeHelp),
	)
	background := canvas.NewRectangle(v.colors.SettingsBackground)
	background.CornerRadius = WindowCornerRadius
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1
	card := container.NewStack(background, container.New(layout.NewCustomPaddedLayout(16, 16, 16, 16), body))
	v.helpPopup = widget.NewModalPopUp(card, v.Canvas)
	v.helpPopup.Resize(fyne.NewSize(helpPopupWidth, card.MinSize().Height))
	v.helpPopup.Show()
}

func (v *View) showConnectionHelp(id model.ProviderID) {
	if v.Canvas == nil {
		return
	}
	v.noteActivity()
	if v.helpPopup != nil {
		v.helpPopup.Hide()
	}
	titleKey, descriptionKey, retryKey := connectionHelpKeys(id)
	closeHelp := widget.NewButton(v.text(i18n.KeyDone), func() {
		if v.helpPopup != nil {
			v.helpPopup.Hide()
			v.helpPopup = nil
		}
	})
	body := container.NewVBox(
		v.helpProviderCard(
			v.text(titleKey),
			v.text(descriptionKey),
			v.text(retryKey),
			v.colors.PaletteColor(v.config.ProviderColors[connectionColorKey(id)]),
		),
		container.NewHBox(layout.NewSpacer(), closeHelp),
	)
	background := canvas.NewRectangle(v.colors.SettingsBackground)
	background.CornerRadius = WindowCornerRadius
	background.StrokeColor = v.colors.CardBorder
	background.StrokeWidth = 1
	card := container.NewStack(background, container.New(layout.NewCustomPaddedLayout(14, 14, 14, 14), body))
	v.helpPopup = widget.NewModalPopUp(card, v.Canvas)
	v.helpPopup.Resize(fyne.NewSize(helpPopupWidth, card.MinSize().Height))
	v.helpPopup.Show()
}

func connectionHelpKeys(id model.ProviderID) (string, string, string) {
	switch id {
	case model.ProviderCodex, model.ProviderCodex2, model.ProviderCodex3, model.ProviderCodex4, model.ProviderCodex5:
		return i18n.KeyHelpCodexTitle, i18n.KeyHelpCodex, i18n.KeyHelpCodexRetry
	case model.ProviderAntigravity:
		return i18n.KeyHelpAntigravityTitle, i18n.KeyHelpAntigravity, i18n.KeyHelpAntigravityRetry
	default:
		if model.IsGrokAccount(id) {
			return i18n.KeyHelpGrokTitle, i18n.KeyHelpGrok, i18n.KeyHelpGrokRetry
		}
		return i18n.KeyHelpClaudeTitle, i18n.KeyHelpClaude, i18n.KeyHelpClaudeRetry
	}
}
func (v *View) section(title string, body fyne.CanvasObject) fyne.CanvasObject {
	card := canvas.NewRectangle(v.colors.Card)
	card.CornerRadius = 10
	card.StrokeColor = v.colors.CardBorder
	card.StrokeWidth = 1
	heading := textLabel(trackedUpper(title), 11, v.colors.Accent, true, false)
	return container.NewStack(card, container.New(layout.NewCustomPaddedLayout(6, 7, 10, 10), container.NewVBox(heading, body)))
}
func (v *View) settingRow(label string, control fyne.CanvasObject, width float32) fyne.CanvasObject {
	return v.settingRowSized(label, control, 122, 10, width)
}
func (v *View) settingRowSized(label string, control fyne.CanvasObject, labelWidth, gap, controlWidth float32) fyne.CanvasObject {
	height := settingsRowHeight
	if _, dropDown := control.(*widget.Select); dropDown {
		height = settingsSelectRowHeight
		// A drop-down draws its value at the theme's text size, a step above
		// the labels beside it; here it is set to match them.
		control = container.NewThemeOverride(control, settingsControlTheme{Theme: fyne.CurrentApp().Settings().Theme(), text: SettingsTextSize, innerPadding: settingsSelectPadding})
	}
	return container.New(&SettingRowLayout{LabelWidth: labelWidth, Gap: gap, ControlWidth: controlWidth, Height: height}, textLabel(label, SettingsTextSize, v.colors.Label, true, false), control)
}

// The settings screen keeps its rows close: the window is only as wide as the
// widget, so height is what it has to spend carefully.
const (
	settingsRowHeight float32 = 22
	settingsRowGap    float32 = 2
	// A row holding a drop-down keeps the height the drop-down needs.
	settingsSelectRowHeight float32 = 22
	// settingsSelectPadding is the padding inside a drop-down's box.
	settingsSelectPadding float32 = 5
	// thresholdBoxHeight is the warning and danger number boxes' height.
	thresholdBoxHeight float32 = 24
)

// settingsControlTheme is the app theme adjusted for one settings control:
// its text at a given size and the padding inside its box tightened, so the
// box can be lower without clipping what it holds. A zero field keeps the
// app theme's value.
type settingsControlTheme struct {
	fyne.Theme
	text         float32
	innerPadding float32
}

func (t settingsControlTheme) Size(name fyne.ThemeSizeName) float32 {
	switch {
	case name == theme.SizeNameText && t.text > 0:
		return t.text
	case name == theme.SizeNameInnerPadding && t.innerPadding > 0:
		return t.innerPadding
	}
	return t.Theme.Size(name)
}

// settingsPairRow is two settings that share a line when the section is wide
// enough for two columns.
type settingsPairRow struct{ left, right fyne.CanvasObject }

func settingsPair(left, right fyne.CanvasObject) settingsPairRow {
	return settingsPairRow{left: left, right: right}
}

// settingsRows lays a section's pairs out in two columns, or one under the
// other when any pair is too wide for half the section. The whole section
// switches together so its controls stay on one vertical line either way.
func settingsRows(pairs ...settingsPairRow) fyne.CanvasObject {
	stacked := false
	for _, pair := range pairs {
		if 2*max(pair.left.MinSize().Width, pair.right.MinSize().Width)+theme.Padding() > settingsInnerWidth {
			stacked = true
			break
		}
	}
	rows := make([]fyne.CanvasObject, 0, 2*len(pairs))
	for _, pair := range pairs {
		if !stacked {
			rows = append(rows, container.NewGridWithColumns(2, pair.left, pair.right))
			continue
		}
		for _, object := range []fyne.CanvasObject{pair.left, pair.right} {
			if _, spacer := object.(*layout.Spacer); !spacer {
				rows = append(rows, object)
			}
		}
	}
	return container.New(layout.NewCustomPaddedVBoxLayout(settingsRowGap), rows...)
}

const (
	halfSettingGap      float32 = 8
	thresholdTrackWidth float32 = 76
	// settingLabelGap is the breathing room kept between the longest settings
	// label and its control.
	settingLabelGap     float32 = 10
	settingLabelMinimum float32 = 96
	settingLabelMaximum float32 = 190
)

// settingLabelKeys lists every label that shares the settings label column.
// Measuring all of them in the active language keeps controls on one vertical
// line for any translation, instead of the per-row hardcoded widths that kept
// leaving single rows (e.g. "Start with Windows") out of alignment.
var settingLabelKeys = []string{
	i18n.KeyShowClaude, i18n.KeyShowClaudeAuth, i18n.KeyShowCodex, i18n.KeyShowAGGemini, i18n.KeyShowAGClaude, i18n.KeyShowGrok,
	i18n.KeyUsageMode, i18n.KeyWarnings,
	i18n.KeyAutoStart, i18n.KeyAlwaysOnTop, i18n.KeyPromoteTray, i18n.KeyRefreshInterval,
	i18n.KeyLanguage, i18n.KeyDateTime,
}

func (v *View) settingLabelWidth() float32 {
	maximum := float32(0)
	for _, key := range settingLabelKeys {
		width := fyne.MeasureText(v.text(key), SettingsTextSize, fyne.TextStyle{Bold: true}).Width
		maximum = max(maximum, width)
	}
	return min(settingLabelMaximum, max(settingLabelMinimum, float32(math.Ceil(float64(maximum+settingLabelGap)))))
}

func (v *View) halfToggleRow(key string, value bool, labelWidth float32, set func(*settings.Config, bool)) fyne.CanvasObject {
	return v.settingRowSized(v.text(key), NewToggle(value, func(on bool) { cfg := v.config; set(&cfg, on); v.SetConfig(cfg) }, v.colors), labelWidth, 8, ToggleWidth)
}
func (v *View) halfTooltipToggleRow(key, tooltipKey string, value bool, labelWidth float32, set func(*settings.Config, bool)) fyne.CanvasObject {
	toggle := NewTooltipToggle(value, v.text(tooltipKey), func(on bool) { cfg := v.config; set(&cfg, on); v.SetConfig(cfg) }, v.colors)
	return v.settingRowSized(v.text(key), v.bindToggle(toggle), labelWidth, 8, ToggleWidth)
}

// showWithCreditsRow is a provider-visibility row with a second, smaller
// "credits" toggle after it, controlling the paid-balance meta text.
func (v *View) showWithCreditsRow(key string, shown bool, setShown func(*settings.Config, bool), creditsOn bool, setCredits func(*settings.Config, bool)) fyne.CanvasObject {
	showToggle := NewToggle(shown, func(on bool) { cfg := v.config; setShown(&cfg, on); v.SetConfig(cfg) }, v.colors)
	creditsLabel := textLabel(v.text(i18n.KeyCreditsToggle), SettingsTextSize, v.colors.Label, false, false)
	creditsToggle := NewToggle(creditsOn, func(on bool) { cfg := v.config; setCredits(&cfg, on); v.SetConfig(cfg) }, v.colors)
	labelWidth := float32(math.Ceil(float64(fyne.MeasureText(v.text(i18n.KeyCreditsToggle), SettingsTextSize, fyne.TextStyle{}).Width))) + 2
	control := container.New(NewGapColumnLayout([]float32{ToggleWidth, labelWidth, ToggleWidth}, []float32{16, 6}, settingsRowHeight), showToggle, creditsLabel, creditsToggle)
	return v.settingRowSized(v.text(key), control, v.settingLabelWidth(), 8, 0)
}
func (v *View) toggleRow(key string, value bool, set func(*settings.Config, bool)) fyne.CanvasObject {
	return v.settingRow(v.text(key), NewToggle(value, func(on bool) { cfg := v.config; set(&cfg, on); v.SetConfig(cfg) }, v.colors), ToggleWidth)
}
func (v *View) usageSettings() fyne.CanvasObject {
	remainingLabel := v.text(i18n.KeyUsageRemaining)
	usageLabel := v.text(i18n.KeyUsageUsed)
	selectedMode := usageLabel
	if v.config.UsageMode == settings.UsageRemaining {
		selectedMode = remainingLabel
	}
	mode := NewRadioGroup([]string{remainingLabel, usageLabel}, selectedMode, func(value string) {
		cfg := v.config
		if value == remainingLabel {
			cfg.UsageMode = settings.UsageRemaining
		} else {
			cfg.UsageMode = settings.UsageUsed
		}
		v.SetConfig(cfg)
	}, v.colors)

	claudeRow := v.halfToggleRow(i18n.KeyShowClaude, v.config.ShowClaude, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.ShowClaude = b })
	codexRow := v.halfToggleRow(i18n.KeyShowCodex, v.config.ShowCodex, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.ShowCodex = b })
	if creditsDisplayEnabled {
		claudeRow = v.showWithCreditsRow(i18n.KeyShowClaude, v.config.ShowClaude, func(c *settings.Config, b bool) { c.ShowClaude = b },
			v.config.ShowClaudeCredits, func(c *settings.Config, b bool) { c.ShowClaudeCredits = b })
		codexRow = v.showWithCreditsRow(i18n.KeyShowCodex, v.config.ShowCodex, func(c *settings.Config, b bool) { c.ShowCodex = b },
			v.config.ShowCodexCredits, func(c *settings.Config, b bool) { c.ShowCodexCredits = b })
	}
	rows := []settingsPairRow{
		settingsPair(claudeRow, codexRow),
		settingsPair(
			v.halfToggleRow(i18n.KeyShowAGGemini, v.config.ShowAGGemini, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.ShowAGGemini = b }),
			v.halfToggleRow(i18n.KeyShowAGClaude, v.config.ShowAGClaude, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.ShowAGClaude = b }),
		),
		settingsPair(
			v.halfToggleRow(i18n.KeyShowGrok, v.config.ShowGrok, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.ShowGrok = b }),
			v.halfToggleRow(i18n.KeyShowClaudeAuth, v.config.ShowClaudeAuth, v.settingLabelWidth(), func(c *settings.Config, b bool) {
				// The toggle shows or hides every account past the first, so off
				// drops to one account and on brings back at least the second.
				c.ShowClaudeAuth = b
				if !b {
					c.ClaudeAccounts = 1
				} else if c.ClaudeAccounts < 2 {
					c.ClaudeAccounts = 2
				}
			}),
		),
		settingsPair(
			v.settingRowSized(v.text(i18n.KeyUsageMode), mode, v.settingLabelWidth(), halfSettingGap, 0),
			v.halfToggleRow(i18n.KeyWarnings, v.config.WarningsEnabled, v.settingLabelWidth(), func(c *settings.Config, on bool) {
				c.WarningsEnabled = on
			}),
		),
	}
	if v.config.WarningsEnabled {
		// Warning and danger sit side by side, one in each column, when the
		// section has two columns; in a stacked section they follow suit.
		rows = append(rows, settingsPair(
			v.thresholdSliderControl(i18n.KeyWarningThreshold, v.config.WarningPercent, v.config.WarningColor, true),
			v.thresholdSliderControl(i18n.KeyDangerThreshold, v.config.DangerPercent, v.config.DangerColor, false),
		))
	} else {
		v.warningEntry = nil
		v.dangerEntry = nil
		v.warningSlider = nil
		v.dangerSlider = nil
	}
	return settingsRows(rows...)
}

func (v *View) thresholdSliderControl(key string, value float64, colorID string, warning bool) fyne.CanvasObject {
	apply := func(cfg *settings.Config, next float64) {
		if warning {
			cfg.WarningPercent = math.Round(next)
		} else {
			cfg.DangerPercent = math.Round(next)
		}
	}
	slider := widget.NewSlider(1, 99)
	slider.Step = 1
	slider.Value = value
	slider.OnChanged = func(next float64) {
		cfg := v.config
		apply(&cfg, next)
		v.SetConfig(cfg)
	}
	entry := v.thresholdEntry(value, apply)
	dot := NewPaletteDotButton(colorID, v.Canvas, nil, v.colors)
	dot.OnShowPalette = func() {
		v.showColorPalette(dot, dot.ID, "", false, func(id string) {
			dot.ID = id
			dot.Refresh()
			cfg := v.config
			if warning {
				cfg.WarningColor = id
			} else {
				cfg.DangerColor = id
			}
			v.SetConfig(cfg)
		})
	}
	if warning {
		v.warningEntry = entry
		v.warningSlider = slider
	} else {
		v.dangerEntry = entry
		v.dangerSlider = slider
	}
	// The two threshold names share a column, sized for the wider of them so
	// neither row's slider starts further in than the other's.
	thresholdLabel := textLabel(shortThresholdLabel(v.text(key)), ThresholdLabelTextSize, v.colors.Label, true, false)
	thresholdLabelWidth := float32(48)
	for _, name := range []string{i18n.KeyWarningThreshold, i18n.KeyDangerThreshold} {
		measured := fyne.MeasureText(shortThresholdLabel(v.text(name)), ThresholdLabelTextSize, fyne.TextStyle{Bold: true}).Width
		thresholdLabelWidth = max(thresholdLabelWidth, float32(math.Ceil(float64(measured)))+2)
	}
	// Tighter padding lets the number sit in a lower box without scrolling.
	entryControl := container.NewGridWrap(fyne.NewSize(34, thresholdBoxHeight),
		container.NewThemeOverride(entry, settingsControlTheme{Theme: fyne.CurrentApp().Settings().Theme(), text: SettingsTextSize, innerPadding: 4}))
	controls := container.New(
		NewGapColumnLayout(
			[]float32{thresholdLabelWidth, thresholdTrackWidth, 34, 10, 22},
			[]float32{4, 6, 2, 6},
			thresholdBoxHeight,
		),
		thresholdLabel,
		slider,
		entryControl,
		textLabel("%", ThresholdTextSize, v.colors.Label, true, false),
		dot,
	)
	return controls
}

func shortThresholdLabel(label string) string {
	label = strings.TrimSuffix(label, " threshold")
	return strings.TrimSuffix(label, " 임계값")
}

func (v *View) thresholdEntry(value float64, apply func(*settings.Config, float64)) *widget.Entry {
	entry := widget.NewEntry()
	entry.OnChanged = func(string) { v.noteActivity() }
	entry.SetText(formatThreshold(value))
	entry.OnSubmitted = func(raw string) {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if err != nil {
			v.syncThresholdEntries()
			return
		}
		cfg := v.config
		apply(&cfg, parsed)
		v.SetConfig(cfg)
	}
	return entry
}

func formatThreshold(value float64) string {
	return strconv.Itoa(int(math.Round(value)))
}

func (v *View) syncThresholdEntries() {
	if v.warningEntry != nil {
		value := formatThreshold(v.config.WarningPercent)
		if v.warningEntry.Text != value {
			v.warningEntry.SetText(value)
		}
	}
	if v.dangerEntry != nil {
		value := formatThreshold(v.config.DangerPercent)
		if v.dangerEntry.Text != value {
			v.dangerEntry.SetText(value)
		}
	}
	if v.warningSlider != nil && !approxEqual(v.warningSlider.Value, v.config.WarningPercent) {
		v.warningSlider.Value = v.config.WarningPercent
		v.warningSlider.Refresh()
	}
	if v.dangerSlider != nil && !approxEqual(v.dangerSlider.Value, v.config.DangerPercent) {
		v.dangerSlider.Value = v.config.DangerPercent
		v.dangerSlider.Refresh()
	}
}
func (v *View) behaviorSettings() fyne.CanvasObject {
	refresh := widget.NewSelect([]string{"15s", "30s", "60s", "5m", "15m"}, func(value string) {
		mapping := map[string]int{"15s": 15, "30s": 30, "60s": 60, "5m": 300, "15m": 900}
		cfg := v.config
		cfg.RefreshSeconds = mapping[value]
		v.SetConfig(cfg)
	})
	selectedRefresh := map[int]string{15: "15s", 30: "30s", 60: "60s", 300: "5m", 900: "15m"}[v.config.RefreshSeconds]
	if selectedRefresh == "" {
		selectedRefresh = "5m"
	}
	refresh.SetSelected(selectedRefresh)
	var promoteTrayIcon fyne.CanvasObject = layout.NewSpacer()
	if v.Actions.TrayPromotionSupported {
		promoteTrayIcon = v.halfTooltipToggleRow(i18n.KeyPromoteTray, i18n.KeyTooltipPromoteTray, v.config.PromoteTrayIcon, v.settingLabelWidth(), func(c *settings.Config, b bool) {
			c.PromoteTrayIcon = b
		})
	}
	return settingsRows(
		settingsPair(
			v.halfToggleRow(i18n.KeyAutoStart, v.config.AutoStart, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.AutoStart = b }),
			v.settingRowSized(v.text(i18n.KeyRefreshInterval), refresh, v.settingLabelWidth(), halfSettingGap, 110),
		),
		settingsPair(
			// Start-minimized sits directly under the startup toggle it belongs
			// to: it only means anything when starting with Windows is on, and
			// putting an unrelated row between them hid that relationship.
			//
			// The taskbar toggle was removed from the UI: ✕ already hides to
			// the tray, so the entry only added noise. The stored setting and
			// platform behaviour remain (default: visible in taskbar).
			v.halfToggleRow(i18n.KeyStartMinimized, v.config.StartMinimized, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.StartMinimized = b }),
			promoteTrayIcon,
		),
		settingsPair(
			v.halfToggleRow(i18n.KeyAlwaysOnTop, v.config.AlwaysOnTop, v.settingLabelWidth(), func(c *settings.Config, b bool) { c.AlwaysOnTop = b }),
			layout.NewSpacer(),
		),
	)
}
func (v *View) displaySettings() fyne.CanvasObject {
	languages := []string{v.text(i18n.KeyLanguageSystem)}
	languageValues := []settings.Language{settings.LanguageSystem}
	for _, supported := range i18n.Supported {
		languages = append(languages, i18n.Endonym(supported))
		languageValues = append(languageValues, settings.Language(supported))
	}
	language := widget.NewSelect(languages, func(value string) {
		cfg := v.config
		cfg.Language = settings.LanguageSystem
		for index, label := range languages {
			if value == label {
				cfg.Language = languageValues[index]
				break
			}
		}
		v.SetConfig(cfg)
	})
	selectedLanguage := settings.LanguageSystem
	for _, supported := range i18n.Supported {
		if settings.Language(supported) == v.config.Language {
			selectedLanguage = v.config.Language
			break
		}
	}
	for index, value := range languageValues {
		if value == selectedLanguage {
			language.SetSelected(languages[index])
			break
		}
	}
	dateKeys := []settings.DateTimeFormat{settings.Format12HourDate, settings.Format12HourDateDay, settings.Format24HourDate, settings.Format24HourDateDay}
	examples := make([]string, 4)
	lang := v.resolvedLanguage()
	for i, key := range dateKeys {
		examples[i], _ = qdatetime.FormatUnix(time.Now().Unix(), time.Local, lang, qdatetime.Format(key))
	}
	dateSelect := widget.NewSelect(examples, func(value string) {
		for i, example := range examples {
			if value == example {
				cfg := v.config
				cfg.DateTimeFormat = dateKeys[i]
				v.SetConfig(cfg)
			}
		}
	})
	for i, key := range dateKeys {
		if key == v.config.DateTimeFormat {
			dateSelect.SetSelected(examples[i])
		}
	}
	languageWidth := selectWidth(languages)
	dateWidth := selectWidth(examples)
	// The two drop-downs share a line when their own labels and the wider
	// of the two fit half the section; the labels then take only the room
	// they need. Otherwise they stack on the column the other sections use.
	displayLabelWidth := float32(0)
	for _, key := range []string{i18n.KeyLanguage, i18n.KeyDateTime} {
		displayLabelWidth = max(displayLabelWidth, fyne.MeasureText(v.text(key), SettingsTextSize, fyne.TextStyle{Bold: true}).Width)
	}
	displayLabelWidth = float32(math.Ceil(float64(displayLabelWidth))) + 2
	if 2*(displayLabelWidth+halfSettingGap+max(languageWidth, dateWidth))+theme.Padding() > settingsInnerWidth {
		displayLabelWidth = v.settingLabelWidth()
	}
	return settingsRows(
		settingsPair(
			v.settingRowSized(v.text(i18n.KeyLanguage), language, displayLabelWidth, halfSettingGap, languageWidth),
			v.settingRowSized(v.text(i18n.KeyDateTime), dateSelect, displayLabelWidth, halfSettingGap, dateWidth),
		),
	)
}

func selectWidth(options []string) float32 {
	maximum := float32(0)
	for _, option := range options {
		maximum = max(maximum, fyne.MeasureText(option, SettingsTextSize, fyne.TextStyle{}).Width)
	}
	// The arrow, and the box's tightened padding around the text and it.
	chrome := theme.IconInlineSize() + settingsSelectPadding*4
	return float32(math.Ceil(float64(maximum + chrome)))
}
func (v *View) connectionSettings() fyne.CanvasObject {
	v.connectionsBody = container.NewVBox()
	v.connectionCache = nil
	v.renderConnectionSettings()
	return v.connectionsBody
}

func (v *View) renderConnectionSettings() { v.syncConnections() }
func (v *View) MinimumSize(screen Screen) fyne.Size {
	switch screen {
	case CompactScreen:
		if v.Compact != nil {
			return fyne.NewSize(CompactWidth, v.Compact.MinSize().Height)
		}
		return fyne.NewSize(CompactWidth, 1)
	case NanoScreen:
		if v.config.NanoVertical {
			size := v.nanoVerticalMinimumSize()
			if v.Nano != nil {
				return fyne.NewSize(size.Width, max(v.Nano.MinSize().Height, size.Height))
			}
			return size
		}
		width := NanoWidth
		if cells := len(v.nanoCellStates()); cells > 0 {
			width = max(width, float32(cells)*NanoCellMinimumWidth)
		}
		if v.Nano != nil {
			return fyne.NewSize(width, max(v.Nano.MinSize().Height, TitleBarHeight+NanoBodyHeight))
		}
		return fyne.NewSize(width, TitleBarHeight+NanoBodyHeight)
	case SettingsScreen:
		// As tall as its content, or the cap once the body scrolls.
		height := SettingsHeight
		switch {
		case v.settingsScroll != nil:
			height = SettingsMaxHeight
		case v.Settings != nil:
			height = v.Settings.MinSize().Height
		}
		return fyne.NewSize(SettingsWidth, height)
	default:
		if v.Normal != nil {
			return fyne.NewSize(NormalWidth, v.Normal.MinSize().Height)
		}
		return fyne.NewSize(NormalWidth, 1)
	}
}
func approxEqual(a, b float64) bool { return math.Abs(a-b) < 0.001 }
