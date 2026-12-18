// Command quotadock is the QuotaDock Windows desktop widget.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
	appmetadata "github.com/jungdosa/QuotaDock"
	"github.com/jungdosa/QuotaDock/internal/diagnostics"
	"github.com/jungdosa/QuotaDock/internal/i18n"
	"github.com/jungdosa/QuotaDock/internal/model"
	platform "github.com/jungdosa/QuotaDock/internal/platform/windows"
	"github.com/jungdosa/QuotaDock/internal/provider"
	agprovider "github.com/jungdosa/QuotaDock/internal/provider/antigravity"
	claudeprovider "github.com/jungdosa/QuotaDock/internal/provider/claude"
	codexprovider "github.com/jungdosa/QuotaDock/internal/provider/codex"
	grokprovider "github.com/jungdosa/QuotaDock/internal/provider/grok"
	"github.com/jungdosa/QuotaDock/internal/settings"
	"github.com/jungdosa/QuotaDock/internal/ui"
	updater "github.com/jungdosa/QuotaDock/internal/update"
	"github.com/jungdosa/QuotaDock/internal/webview"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync/atomic"
	"time"
)

var version string

func init() {
	if version == "" {
		version = appmetadata.Version()
	}
}

func main() {
	diagnosticRuntime, err := diagnostics.NewDefault(version)
	if err != nil {
		os.Exit(1)
	}
	restoreDiagnostics := diagnosticRuntime.Install()
	defer diagnosticRuntime.Close()
	defer restoreDiagnostics()
	defer diagnostics.Recover("main")
	if err := run(os.Args[1:], diagnosticRuntime); err != nil {
		_ = diagnosticRuntime.RecordFailure("main", err)
		os.Exit(1)
	}
}
func run(args []string, diagnosticRuntime *diagnostics.Runtime) error {
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(192 << 20)
	instance, alreadyRunning, err := platform.AcquireSingleInstance()
	if err != nil {
		return err
	}
	if alreadyRunning {
		platform.ActivateExistingWindow()
		return nil
	}
	defer instance.Close()
	if err := diagnosticRuntime.BeginSession(); err != nil {
		return err
	}
	if err := diagnosticRuntime.CaptureRuntimeFatal(); err != nil {
		return err
	}
	hidden, portable, demo := false, false, false
	for _, arg := range args {
		switch arg {
		case "--hidden":
			hidden = true
		case "--portable":
			portable = true
		case "--demo":
			demo = true
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	auto := platform.NewAutoStartManager("QuotaDock", executable, portable)
	// Existing installs carry a Run entry that always said --hidden, written
	// before the choice existed. Rewrite it once so the registry matches the
	// setting instead of waiting for the user to toggle something.
	reconcileAutoStart := func(cfg settings.Config) {
		if portable || !cfg.AutoStart {
			return
		}
		if enabled, err := auto.Enabled(); err != nil || !enabled {
			return
		}
		if minimized, err := auto.StartsMinimized(); err == nil && minimized == cfg.StartMinimized {
			return
		}
		if err := auto.Enable(cfg.StartMinimized); err != nil {
			slog.Warn("automatic start entry was not reconciled", "error", err)
		}
	}
	trayPromotionSupported := platform.SupportsTrayIconPromotion()
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("locate user config: %w", err)
	}
	settingsPath := filepath.Join(configDir, "QuotaDock", "settings.json")
	_, settingsStatErr := os.Stat(settingsPath)
	firstRun := errors.Is(settingsStatErr, os.ErrNotExist)
	cfg := loadSettings(settingsPath, !demo)
	if demo {
		cfg = ui.DemoConfig(cfg)
	} else {
		reconcileAutoStart(cfg)
	}
	catalog, err := i18n.Load()
	if err != nil {
		return err
	}
	systemLanguage := i18n.MatchSystemLanguage(lang.SystemLocale().String())
	a := app.NewWithID("com.jungdosa.quotadock")
	app.SetMetadata(withFyneDoMigration(a.Metadata()))
	a.SetIcon(appIcon())
	a.Settings().SetTheme(ui.NewBrandTheme(cfg.Theme))
	desktopDriver, ok := a.Driver().(desktop.Driver)
	if !ok {
		return fmt.Errorf("Fyne desktop driver is unavailable")
	}
	w := desktopDriver.CreateSplashWindow()
	w.SetTitle("QuotaDock")
	configureMainWindow(w)
	// Provider stdout/stderr can contain response bodies, account data, and
	// absolute CLI paths. Structured provider events below are the safe record.
	processLog := func(string) {}
	claudeProvider := claudeprovider.New(claudeprovider.NewCLIClient(processLog), claudeprovider.MinimumCLIVersion)
	// The shared browser profile serves the second Claude account and the
	// first account's Auto fallback when the CLI path is unavailable.
	var claudeWebAuth *claudeprovider.WebAuthFetcher
	var grokWebAuth *grokprovider.WebAuth
	grokProvider := grokprovider.New(nil, "")
	// Explicit Auth for the first account and all accounts from the third
	// onward use separate profiles, since each profile holds one sign-in.
	accountWebAuth := make(map[model.ProviderID]*claudeprovider.WebAuthFetcher)
	if dataDir, dirErr := diagnostics.LocalDataDirectory(); dirErr == nil {
		moved, migrateErr := migrateFirstClaudeProfile(dataDir, cfg)
		slog.Info("webauth.profile_migrate", "moved", moved, "ok", migrateErr == nil)
		claudeWebAuth = claudeprovider.NewWebAuthFetcher(filepath.Join(dataDir, webview.DefaultUserDataDir))
		claudeProvider.SetWebAuth(claudeWebAuth)
		first := claudeprovider.NewWebAuthFetcher(filepath.Join(dataDir, fmt.Sprintf("%s-%d", webview.DefaultUserDataDir, 1)))
		accountWebAuth[model.ProviderClaude] = first
		claudeProvider.SetAccountWebAuth(model.ProviderClaude, first)
		for _, id := range model.ClaudeAccountIDs() {
			if index := model.ClaudeAccountIndex(id); index >= 3 {
				fetcher := claudeprovider.NewWebAuthFetcher(filepath.Join(dataDir, fmt.Sprintf("%s-%d", webview.DefaultUserDataDir, index)))
				accountWebAuth[id] = fetcher
				claudeProvider.SetAccountWebAuth(id, fetcher)
			}
		}
		grokWebAuth = grokprovider.NewWebAuth(filepath.Join(dataDir, grokprovider.ProfileFolder()))
		grokProvider.SetWebAuth(grokWebAuth)
		for _, id := range model.GrokAccountIDs() {
			index := model.GrokAccountIndex(id)
			if index < 2 {
				continue
			}
			grokProvider.SetAccountWebAuth(id, grokprovider.NewWebAuth(filepath.Join(dataDir, fmt.Sprintf("%s-%d", grokprovider.ProfileFolder(), index))))
		}
	}
	grokProvider.SetAccountCount(cfg.GrokAccounts)
	claudeProvider.SetSourceMode(cfg.ConnectionMethods[string(model.ProviderClaude)])
	grokProvider.SetSourceMode(cfg.ConnectionMethods[string(model.ProviderGrok)])
	codexRoot := ""
	if dataDir, dirErr := diagnostics.LocalDataDirectory(); dirErr == nil {
		codexRoot = filepath.Join(dataDir, "codex-accounts")
	}
	codexAccounts := codexprovider.NewAccounts(codexRoot, processLog)
	for _, id := range model.CodexAccountIDs() {
		codexAccounts.SetSourceMode(id, cfg.ConnectionMethods[string(id)])
	}
	coordinator := provider.Coordinator{Providers: map[model.ProviderID]model.Provider{
		model.ProviderClaude:      claudeProvider,
		model.ProviderCodex:       codexAccounts,
		model.ProviderAntigravity: agprovider.New(agprovider.NewLocalClient()),
		model.ProviderGrok:        grokProvider,
	}}
	controller := ui.NewController(coordinator, cfg)
	native := platform.NewWindowController(w)
	workAreas := platform.MonitorWorkAreas()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	idleTrimmer := platform.NewIdleTrimmer(time.Now(), platform.DefaultIdleTrimDelay, platform.DefaultBackgroundTrimDelay)
	markActivity := func() { idleTrimmer.Activity(time.Now()) }
	shell := &windowShell{
		window:       w,
		native:       native,
		idleTrimmer:  idleTrimmer,
		cfg:          &cfg,
		settingsPath: settingsPath,
		demo:         demo,
		workAreas:    workAreas,
	}
	var refreshing atomic.Bool
	var rendering atomic.Bool
	var alwaysOnTop atomic.Bool
	var lastDragMove atomic.Int64
	var dragging atomic.Bool
	var dragStartScale float32
	var monitorState monitorWatchState
	var cloakState monitorCloakState
	requestMonitorRepaint := func() {
		fyne.Do(func() {
			if ctx.Err() == nil && w.Content() != nil {
				w.Canvas().Refresh(w.Content())
			}
		})
	}
	repaintAfterDisplayChange := func() {
		scheduleMonitorRepaint(requestMonitorRepaint, func(delay time.Duration, refresh func()) {
			diagnostics.AfterFunc(delay, "monitor_repaint", refresh)
		})
	}
	var releaseCloak func(bool)
	releaseCloak = func(forced bool) {
		if !cloakState.active {
			return
		}
		if err := native.SetCloaked(false); err != nil {
			slog.Warn("window could not be uncloaked", "error", err)
			// A transient DWM failure must not leave the window hidden forever.
			diagnostics.AfterFunc(50*time.Millisecond, "window_uncloak_retry", func() {
				fyne.Do(func() { releaseCloak(true) })
			})
			return
		}
		elapsed, generations, _ := cloakState.finish(time.Now())
		slog.Info("window.uncloak", "ms", elapsed.Milliseconds(), "forced", forced,
			"generations", generations)
		repaintAfterDisplayChange()
	}
	scheduleUncloak := func(generation, reservation uint64) {
		diagnostics.AfterFunc(monitorUncloakDelay, "window_uncloak", func() {
			fyne.Do(func() {
				if cloakState.ready(time.Now(), generation, reservation) {
					releaseCloak(false)
				}
			})
		})
	}
	markCloakedResize := func(generation uint64) {
		if generation == 0 {
			return
		}
		if reservation, ok := cloakState.resized(time.Now(), generation); ok {
			scheduleUncloak(generation, reservation)
		}
	}
	hideWindow := func() {
		releaseCloak(true)
		shell.hide()
	}
	var scheduler provider.Scheduler
	var view *ui.View
	var tray *platform.Tray
	setTrayTooltip := func(state ui.ViewState) {
		if tray == nil {
			return
		}
		tray.SetTooltip(ui.BuildTrayTooltip(state, cfg, systemLanguage, time.Now()))
	}
	var lifecycle *platform.Lifecycle
	var exitReason atomic.Value
	exitReason.Store("exit_requested")
	var trayPromotionRetryTimer *time.Timer
	stopTrayPromotionRetries := func() {
		if trayPromotionRetryTimer != nil {
			trayPromotionRetryTimer.Stop()
			trayPromotionRetryTimer = nil
		}
	}
	defer stopTrayPromotionRetries()
	updates := &updateController{
		rootContext: ctx,
		window:      w,
		catalog:     catalog,
		language: func() (i18n.Language, i18n.Language) {
			return i18n.Language(cfg.Language), systemLanguage
		},
		checker: updater.Checker{
			Fetcher:        updater.NewHTTPReleaseFetcher(version, nil),
			CurrentVersion: version,
		},
		flow: updater.Flow{
			Portable: auto.Portable,
			Installer: &updater.Installer{
				Version:  version,
				Launcher: updater.ProcessLauncher{},
			},
			OpenRelease: func(raw string) error { return platform.OpenAllowedURL(a, raw) },
		},
		quit: func() {
			if lifecycle != nil {
				exitReason.Store("update_install")
				lifecycle.ExitRequested()
			}
		},
	}
	var rememberedWidgetPosition platform.Rect
	var widgetPositionRemembered bool
	var restoreWidgetPosition platform.Rect
	var restoreWidgetPositionOnResize bool
	resizeWindowWithPosition := func(size fyne.Size, inPlace bool, cloakGeneration uint64) {
		// A fixed-size window has its OS size limits pinned to its current
		// size, and Fyne's Resize asks GLFW for the new size without lifting
		// them first — so a request to shrink is clamped to the old frame until
		// the next layout pass re-pins the limits. For that interval the window
		// kept its old outline with nothing drawn inside it. Unpinning around
		// the resize lets the new size take at once; the calls queue on the
		// main thread in order, so the window is never resizable in between.
		w.SetFixedSize(false)
		w.Resize(size)
		w.SetFixedSize(true)
		shell.refreshCorners()
		positionToRestore := restoreWidgetPosition
		shouldRestorePosition := restoreWidgetPositionOnResize
		restoreWidgetPositionOnResize = false
		applyPosition := func() {
			// A crossing resize must stay in place even if its delayed pass
			// runs after release. Older ordinary resizes must also leave an
			// active drag alone; fitting would pull the grab point away.
			if inPlace || monitorDragActive(dragging.Load(), time.Now(), lastDragMove.Load()) {
				return
			}
			if shouldRestorePosition {
				if moveErr := native.MoveTo(positionToRestore.X, positionToRestore.Y); moveErr != nil {
					slog.Debug("widget position could not be restored", "error", moveErr)
				}
			}
			shell.fitToScreen()
		}
		applyPosition()
		markCloakedResize(cloakGeneration)
		// The window is fixed-size, so Fyne pins the OS size limits to the
		// content's minimum — and it moves those limits on its next layout pass,
		// not at the moment the content changes. A resize that shrinks the window
		// right after a rebuild is clamped by the limits the old content left
		// behind: standing nano back up flat kept the upright height, and standing
		// it up kept most of the flat width. Asking again once the pass has run
		// lets the smaller size take.
		diagnostics.AfterFunc(100*time.Millisecond, "window_position", func() {
			fyne.Do(func() {
				w.Resize(size)
				applyPosition()
				markCloakedResize(cloakGeneration)
				// What the window actually settled at, against what was asked
				// for and what the content needs. A gap between the three is the
				// OS frame disagreeing with the layout, which no unit test can
				// see: the test driver has no frame.
				canvas := w.Canvas().Size()
				minimum := w.Content().MinSize()
				slog.Info("window.resize",
					"requested_w", size.Width, "requested_h", size.Height,
					"canvas_w", canvas.Width, "canvas_h", canvas.Height,
					"min_w", minimum.Width, "min_h", minimum.Height,
				)
			})
		})
	}
	resizeWindow := func(size fyne.Size) { resizeWindowWithPosition(size, false, 0) }
	// All paths reconcile on the UI thread, so a queued watch cannot apply
	// an old observation after a drag has already corrected the window.
	reconcileMonitor := func(trigger string) bool {
		current, monitorErr := native.Monitor()
		if monitorErr != nil {
			return false
		}
		next := monitorSignature{monitor: current, scale: native.DPIScale(), canvasScale: w.Canvas().Scale()}
		previous, changed := monitorState.update(next)
		if !changed {
			return false
		}
		wasCloaked := cloakState.active
		cloaked := wasCloaked
		if monitorScaleChanged(previous, next) && !wasCloaked {
			if cloakErr := native.SetCloaked(true); cloakErr != nil {
				slog.Debug("window could not be cloaked", "error", cloakErr)
			} else {
				cloaked = true
			}
		}
		generation, _ := cloakState.begin(time.Now(), cloaked)
		if cloaked && !wasCloaked {
			// This timer is independent of generations and later reservations.
			diagnostics.AfterFunc(monitorCloakLimit, "window_uncloak_limit", func() {
				fyne.Do(func() {
					if cloakState.forceReady(time.Now()) {
						releaseCloak(true)
					}
				})
			})
		}
		slog.Info("window.monitor", "scale_from", previous.scale, "scale_to", next.scale,
			"canvas_from", previous.canvasScale, "canvas_to", next.canvasScale,
			"monitor_changed", next.monitor != previous.monitor, "trigger", trigger, "cloaked", cloaked)
		if trigger == "drag_cross" {
			resizeWindowWithPosition(view.MinimumSize(view.Screen()), true, generation)
		} else {
			resizeWindowWithPosition(view.MinimumSize(view.Screen()), false, generation)
		}
		if next.monitor != previous.monitor {
			repaintAfterDisplayChange()
		}
		return true
	}
	applyScreen := func(screen ui.Screen) {
		current := view.Screen()
		if current != ui.SettingsScreen && screen == ui.SettingsScreen {
			if position, positionErr := native.Position(); positionErr == nil {
				rememberedWidgetPosition = position
				widgetPositionRemembered = true
			}
		}
		if current == ui.SettingsScreen && screen != ui.SettingsScreen && widgetPositionRemembered {
			restoreWidgetPosition = rememberedWidgetPosition
			restoreWidgetPositionOnResize = true
			widgetPositionRemembered = false
		}
		view.Show(screen)
		resizeWindow(view.MinimumSize(screen))
	}
	refresh := func() {
		if !refreshing.CompareAndSwap(false, true) {
			return
		}
		markActivity()
		fyne.Do(func() { view.SetRefreshing(true) })
		if demo {
			state := ui.DemoViewState()
			view.SetState(state)
			setTrayTooltip(state)
			diagnostics.AfterFunc(350*time.Millisecond, "demo_refresh", func() {
				fyne.Do(func() {
					view.SetRefreshing(false)
					refreshing.Store(false)
				})
			})
			return
		}
		diagnostics.Go("provider_refresh", func() {
			refreshCtx, stop := context.WithTimeout(ctx, 12*time.Second)
			defer stop()
			_ = controller.Refresh(refreshCtx)
			rendering.Store(true)
			fyne.DoAndWait(func() {
				state := controller.State()
				view.SetState(state)
				setTrayTooltip(state)
				view.SetRefreshing(false)
			})
			rendering.Store(false)
			refreshing.Store(false)
			debug.FreeOSMemory()
		})
	}
	scheduledRefresh := func(context.Context) {
		previousAreas := shell.workAreas
		shell.checkDisplayChange()
		if !platform.WorkAreasEqual(previousAreas, shell.workAreas) {
			repaintAfterDisplayChange()
		}
		refresh()
	}
	applyConfig := func(next settings.Config) {
		previous := cfg
		cfg = next.Validated()
		claudeSourceChanged := cfg.ConnectionMethods[string(model.ProviderClaude)] != previous.ConnectionMethods[string(model.ProviderClaude)]
		claudeProvider.SetSourceMode(cfg.ConnectionMethods[string(model.ProviderClaude)])
		grokSourceChanged := cfg.ConnectionMethods[string(model.ProviderGrok)] != previous.ConnectionMethods[string(model.ProviderGrok)]
		grokProvider.SetSourceMode(cfg.ConnectionMethods[string(model.ProviderGrok)])
		codexSourceChanged := false
		for _, id := range model.CodexAccountIDs() {
			if codexAccounts.SetSourceMode(id, cfg.ConnectionMethods[string(id)]) {
				codexSourceChanged = true
				controller.ResetAccount(id)
			}
		}
		controller.SetConfig(cfg)
		if codexSourceChanged {
			view.SetState(controller.State())
		}
		if cfg.Theme != previous.Theme {
			a.Settings().SetTheme(ui.NewBrandTheme(cfg.Theme))
		}
		if cfg.AlwaysOnTop != previous.AlwaysOnTop {
			_ = native.SetAlwaysOnTop(cfg.AlwaysOnTop)
			alwaysOnTop.Store(cfg.AlwaysOnTop)
		}
		if cfg.ShowInTaskbar != previous.ShowInTaskbar {
			_ = native.SetTaskbarVisible(cfg.ShowInTaskbar)
		}
		if !demo && trayPromotionSupported && tray != nil {
			if !cfg.PromoteTrayIcon {
				stopTrayPromotionRetries()
			}
			if promotionErr := platform.UpdateTrayIconPromotion(executable, previous.PromoteTrayIcon, cfg.PromoteTrayIcon); promotionErr != nil {
				slog.Warn("tray icon promotion was not updated", "error", promotionErr)
			}
		}
		shell.refreshCorners()
		// The minimized choice is part of the registered command, so a change to
		// either setting has to rewrite the Run entry.
		if !demo && (cfg.AutoStart != previous.AutoStart || cfg.StartMinimized != previous.StartMinimized) {
			if cfg.AutoStart {
				if autoErr := auto.Enable(cfg.StartMinimized); autoErr != nil {
					slog.Warn("automatic start was not enabled", "error", autoErr)
				}
			} else if autoErr := auto.Disable(); autoErr != nil {
				slog.Warn("automatic start was not disabled", "error", autoErr)
			}
		}
		if saveErr := saveSettings(settingsPath, cfg, !demo); saveErr != nil {
			slog.Warn("settings save failed", "error", saveErr)
		}
		if tray != nil {
			tray.Update(i18n.Language(cfg.Language), systemLanguage, cfg.DisplayMode)
		}
		if cfg.RefreshSeconds != previous.RefreshSeconds {
			scheduler.Stop()
			if !demo {
				scheduler.Start(ctx, time.Duration(cfg.RefreshSeconds)*time.Second, scheduledRefresh)
			}
		}
		if (claudeSourceChanged || codexSourceChanged || grokSourceChanged) && !demo {
			refresh()
		}
	}
	setDisplayMode := func(mode settings.DisplayMode) {
		cfg.DisplayMode = mode
		applyConfig(cfg)
		applyScreen(ui.ScreenForDisplayMode(mode))
	}
	var codexSigningIn atomic.Bool
	var codexSignInCancel context.CancelFunc
	runSignIn := func(id model.ProviderID) {
		if model.IsCodexAccount(id) && !demo {
			if !codexSigningIn.CompareAndSwap(false, true) {
				return
			}
			signInCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
			codexSignInCancel = stop
			controller.ForgetAccount(id)
			view.SetState(controller.State())
			setTrayTooltip(controller.State())
			view.SetSigningIn(id, true)
			diagnostics.Go("codex_signin", func() {
				defer stop()
				err := codexAccounts.SignIn(signInCtx, id, func(raw string) error { return platform.OpenAllowedURL(a, raw) })
				userCanceled := errors.Is(signInCtx.Err(), context.Canceled)
				slog.Info("web.signin", "provider", string(id), "ok", err == nil)
				controller.ForgetAccount(id)
				if ctx.Err() != nil {
					codexSigningIn.Store(false)
					return
				}
				fyne.Do(func() {
					codexSigningIn.Store(false)
					codexSignInCancel = nil
					view.SetSigningIn(id, false)
					view.SetState(controller.State())
					if err != nil && !userCanceled {
						view.ShowSignInError(err)
					}
				})
				// An older refresh may still be finishing. Refresh once it releases its guard.
				for refreshing.Load() {
					select {
					case <-ctx.Done():
						return
					case <-time.After(100 * time.Millisecond):
					}
				}
				refresh()
			})
			return
		}

		if model.IsGrokAccount(id) && !demo {
			webAuth := grokProvider.WebAuthFor(id)
			if webAuth == nil {
				return
			}
			diagnostics.Go("web_signin", func() {
				signInCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
				defer stop()
				err := webAuth.SignIn(signInCtx)
				slog.Info("web.signin", "provider", string(id), "ok", err == nil, "reason", signInOutcome(err))
				if ctx.Err() == nil {
					refresh()
				}
			})
			return
		}

		if demo || !model.IsClaudeAccount(id) {
			return
		}
		// Explicit Auth for the first account uses its own profile. Auto and
		// the second account keep signing in to the shared profile.
		fetcher := claudeWebAuth
		if own, ok := accountWebAuth[id]; ok && (id != model.ProviderClaude || cfg.ConnectionMethods[string(id)] == settings.ConnectionMethodAuth) {
			fetcher = own
		}
		if fetcher == nil {
			return
		}
		diagnostics.Go("web_signin", func() {
			// A sign-in can wait on the user typing credentials, so it gets a
			// generous ceiling well beyond a normal request.
			signInCtx, stop := context.WithTimeout(ctx, 5*time.Minute)
			defer stop()
			err := fetcher.SignIn(signInCtx)
			slog.Info("web.signin", "provider", string(id), "ok", err == nil, "reason", signInOutcome(err))
			// The window can end without reporting a signed-in page although
			// the session was established: the site may land on a page the
			// detector does not know, or the user may close the window once
			// signed in. Reading usage right away settles it either way.
			if ctx.Err() == nil {
				refresh()
			}
		})
	}
	runConnectionAction := func(id model.ProviderID, reconnect bool) {
		implementation := coordinator.Provider(id)
		if implementation == nil {
			return
		}
		if demo {
			refresh()
			return
		}
		diagnostics.Go("connection_action", func() {
			connectCtx, stop := context.WithTimeout(ctx, 30*time.Second)
			defer stop()
			started := time.Now()
			if reconnect {
				_, reconnectErr := implementation.Reconnect(connectCtx)
				code := model.ErrNone
				var safe model.SafeError
				if errors.As(reconnectErr, &safe) {
					code = safe.Code
				} else if errors.Is(reconnectErr, context.DeadlineExceeded) {
					code = model.ErrTimeout
				} else if reconnectErr != nil {
					code = model.ErrUnavailable
				}
				slog.Info("session.reconnect", "provider", string(id), "ok", reconnectErr == nil, "err", string(code), "ms", time.Since(started).Milliseconds())
			} else {
				_ = implementation.Inspect(connectCtx)
			}
			refresh()
		})
	}
	actions := ui.Actions{AppVersion: version, FirstRun: firstRun, TrayPromotionSupported: trayPromotionSupported, BeginWindowDrag: func() (int, int, error) {
		cursorX, cursorY, cursorErr := native.CursorPos()
		if cursorErr != nil {
			return 0, 0, cursorErr
		}
		position, positionErr := native.Position()
		if positionErr != nil {
			return 0, 0, positionErr
		}
		dragStartScale = w.Canvas().Scale()
		dragging.Store(true)
		return cursorX - position.X, cursorY - position.Y, nil
	}, MoveWindow: func(grabOffsetX, grabOffsetY int) error {
		markActivity()
		lastDragMove.Store(time.Now().UnixNano())
		cursorX, cursorY, cursorErr := native.CursorPos()
		if cursorErr != nil {
			return cursorErr
		}
		moveAtScale := func(scale float32) error {
			offsetX := scaledDragOffset(grabOffsetX, dragStartScale, scale)
			offsetY := scaledDragOffset(grabOffsetY, dragStartScale, scale)
			return native.MoveTo(cursorX-offsetX, cursorY-offsetY)
		}
		if moveErr := moveAtScale(w.Canvas().Scale()); moveErr != nil {
			return moveErr
		}
		if reconcileMonitor("drag_cross") {
			// Moving can change Fyne's scale before Windows reports a new
			// DPI. Re-anchor using the canvas scale after resizing the frame.
			return moveAtScale(w.Canvas().Scale())
		}
		return nil
	}, EndWindowDrag: func() {
		dragging.Store(false)
		position, positionErr := native.Position()
		if positionErr != nil {
			slog.Warn("window position could not be read after dragging", "error", positionErr)
			return
		}
		if restoreErr := native.Restore(position); restoreErr != nil {
			slog.Warn("window position could not be corrected after dragging", "error", restoreErr)
		}
		reconcileMonitor("drag_end")
	}, ToggleCompact: func() {
		setDisplayMode(settings.NextDisplayMode(cfg.DisplayMode))
	}, SetDisplayMode: setDisplayMode, OpenContextMenu: func(position fyne.Position) {
		if tray == nil {
			return
		}
		position.Y += ui.TitleBarHeight
		widget.NewPopUpMenu(tray.Menu(), w.Canvas()).ShowAtPosition(position)
	}, Refresh: refresh, ResizeWindow: resizeWindow, OpenSettings: func() { applyScreen(ui.SettingsScreen) }, Minimize: func() {
		releaseCloak(true)
		native.Minimize()
		idleTrimmer.MarkTrimmed()
	}, Close: hideWindow, CloseSettings: func() {
		applyScreen(ui.ScreenForDisplayMode(cfg.DisplayMode))
	}, ConfigChanged: applyConfig, Activity: markActivity,
		Inspect:   func(id model.ProviderID) { runConnectionAction(id, false) },
		Reconnect: func(id model.ProviderID) { runConnectionAction(id, true) },
		SignIn:    runSignIn,
		CancelSignIn: func(id model.ProviderID) {
			if codexSignInCancel != nil {
				codexSignInCancel()
			}
			codexAccounts.CancelSignIn(id)
		},
		CheckUpdate: func() { updates.Check(true) },
		OpenURL:     func(raw string) error { return platform.OpenAllowedURL(a, raw) },
	}
	actions.DemoMode = demo
	// The Auth method only offers itself where the embedded browser can run.
	actions.WebAuthAvailable = !demo && claudeWebAuth != nil && webview.DetectRuntime().Present
	view = ui.NewView(w.Canvas(), catalog, systemLanguage, cfg, actions)
	updates.preparePrompt = func() {
		shell.show()
		applyScreen(ui.SettingsScreen)
	}
	a.Settings().AddListener(func(fyne.Settings) {
		diagnostics.Go("theme_refresh", func() {
			fyne.Do(func() { view.RefreshTheme() })
		})
	})
	if demo {
		state := ui.DemoViewState()
		view.SetState(state)
		setTrayTooltip(state)
	}
	w.SetContent(view.Root)
	applyScreen(ui.ScreenForDisplayMode(cfg.DisplayMode))
	lifecycle = &platform.Lifecycle{Hide: func() { shell.savePosition(); hideWindow() }, Quit: func() {
		shell.savePosition()
		releaseCloak(true)
		cancel()
		stopTrayPromotionRetries()
		scheduler.Stop()
		_ = controller.Close()
		_ = diagnosticRuntime.EndSession(exitReason.Load().(string))
		a.Quit()
	}}
	w.SetCloseIntercept(lifecycle.CloseRequested)
	tray, err = platform.NewTray(a, w, catalog, i18n.Language(cfg.Language), systemLanguage,
		func() {
			markActivity()
			fyne.Do(shell.show)
		},
		func() {
			markActivity()
			fyne.Do(func() {
				shell.show()
				applyScreen(ui.SettingsScreen)
			})
		},
		func(mode settings.DisplayMode) { fyne.Do(func() { setDisplayMode(mode) }) },
		func() {
			exitReason.Store("tray_quit")
			fyne.Do(lifecycle.ExitRequested)
		},
	)
	if err != nil {
		return err
	}
	if demo {
		setTrayTooltip(ui.DemoViewState())
	} else {
		setTrayTooltip(controller.State())
	}
	a.Lifecycle().SetOnStarted(tray.Ready)
	if !demo && trayPromotionSupported && cfg.PromoteTrayIcon {
		var applyTrayIconPromotion func(int)
		applyTrayIconPromotion = func(attempt int) {
			if ctx.Err() != nil || !cfg.PromoteTrayIcon {
				return
			}
			result, promotionErr := platform.SetTrayIconPromoted(executable, true)
			if promotionErr != nil {
				slog.Warn("tray icon promotion was not applied after tray registration", "error", promotionErr)
				return
			}
			delay, retry := platform.NextTrayIconPromotionRetry(result, attempt)
			if !retry {
				return
			}
			trayPromotionRetryTimer = diagnostics.AfterFunc(delay, "tray_promotion_retry", func() {
				if ctx.Err() != nil {
					return
				}
				fyne.Do(func() {
					trayPromotionRetryTimer = nil
					applyTrayIconPromotion(attempt + 1)
				})
			})
		}
		applyTrayIconPromotion(1)
	}
	// Fyne installs its tray toggle intercept in SetSystemTrayWindow. Restore
	// QuotaDock's lifecycle intercept so close still saves position and trims.
	w.SetCloseIntercept(lifecycle.CloseRequested)
	tray.Update(i18n.Language(cfg.Language), systemLanguage, cfg.DisplayMode)
	shell.show()
	if err := native.Bind(); err != nil {
		return err
	}
	if monitor, monitorErr := native.Monitor(); monitorErr == nil {
		monitorState.update(monitorSignature{monitor: monitor, scale: native.DPIScale(), canvasScale: w.Canvas().Scale()})
	}
	shell.workAreas = platform.MonitorWorkAreas()
	effectiveLanguage := i18n.Language(cfg.Language)
	if cfg.Language == settings.LanguageSystem {
		effectiveLanguage = systemLanguage
	}
	windowsBuild, _ := platform.CurrentWindowsBuild()
	diagnosticRuntime.LogStart(
		"windows_build", windowsBuild,
		"monitors", len(shell.workAreas),
		"dpi_scale", native.DPIScale(),
		"mode", string(cfg.DisplayMode),
		"language", string(effectiveLanguage),
	)
	startRuntimeStats(ctx, time.Now())
	diagnostics.Go("idle_trimmer", func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		wasForeground := native.IsForeground()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				foreground := native.IsForeground()
				if foreground && !wasForeground {
					idleTrimmer.Activity(now)
				}
				wasForeground = foreground
				if !idleTrimmer.ShouldTrim(now, foreground, refreshing.Load() || rendering.Load()) {
					continue
				}
				debug.FreeOSMemory()
				if trimErr := native.TrimWorkingSet(); trimErr != nil {
					slog.Debug("idle working set was not trimmed", "error", trimErr)
				}
			}
		}
	})
	alwaysOnTop.Store(cfg.AlwaysOnTop)
	if !demo {
		// Always-on-top yields to fullscreen surfaces: while a borderless
		// window covers the widget's monitor (a video or a game — foreground
		// or not), drop directly beneath it, and rejoin the topmost band once
		// it is gone. Z-order only; hiding the window is off-limits since the
		// blank-window bug taught Fyne must not be bypassed with ShowWindow.
		//
		// Only a cover that appears while the widget is already on the monitor
		// counts. Dragging the widget onto a display that a fullscreen VM or
		// game already fills is a deliberate choice to see it there; yielding
		// then made the widget vanish behind that window two seconds after
		// it was dropped.
		diagnostics.Go("fullscreen_yield", func() {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			var yieldedTo, coverOnArrival, monitor uintptr
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if !alwaysOnTop.Load() {
						yieldedTo = 0
						continue
					}
					current, monitorErr := native.Monitor()
					if monitorErr != nil {
						continue
					}
					cover, coverErr := native.FullscreenCover()
					if coverErr != nil {
						continue
					}
					if monitor != 0 && current != monitor {
						coverOnArrival = cover
						if yieldedTo != 0 {
							if raiseErr := native.RaiseTopmost(); raiseErr == nil {
								yieldedTo = 0
								slog.Info("window.yield", "reason", "monitor_changed")
							}
						}
					}
					monitor = current
					if cover != 0 {
						if cover == yieldedTo || cover == coverOnArrival {
							continue
						}
						if lowerErr := native.LowerBelow(cover); lowerErr == nil {
							yieldedTo = cover
							slog.Info("window.yield", "reason", "fullscreen_cover")
						}
					} else if yieldedTo != 0 {
						if raiseErr := native.RaiseTopmost(); raiseErr == nil {
							yieldedTo = 0
							slog.Info("window.yield", "reason", "cover_gone")
						}
					}
				}
			}
		})
	}
	// Moving onto a monitor with a different scale makes Fyne rescale the
	// canvas, but the OS size limits of the fixed-size window stay pinned to
	// the old pixel size, so the frame, the drawn content and the rounded
	// window region stop agreeing: content shifted down with the top left
	// blank, the bottom clipped, windows behind showing through on the right.
	// Re-running the resize at a crossing re-pins the limits at the new scale
	// and redraws the corners for the new frame. Drag callbacks preserve the
	// grab point and skip fitting so the window does not jump under the cursor.
	// Drag end corrects position; polling also catches keyboard moves and
	// display changes that do not pass through the drag callback.
	diagnostics.Go("monitor_watch", func() {
		ticker := time.NewTicker(monitorWatchInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if monitorDragActive(dragging.Load(), time.Now(), lastDragMove.Load()) || !monitorDragQuiet(time.Now(), lastDragMove.Load()) {
					continue
				}
				current, monitorErr := native.Monitor()
				if monitorErr != nil {
					continue
				}
				if !nativeMonitorChanged(monitorState.snapshot(), monitorSignature{monitor: current, scale: native.DPIScale()}) {
					continue
				}
				fyne.Do(func() {
					// A new drag may have started while this callback was queued.
					// Read canvas scale here too: it is owned by the UI thread,
					// and can change independently of the native monitor/DPI.
					if ctx.Err() == nil && !monitorDragActive(dragging.Load(), time.Now(), lastDragMove.Load()) && monitorDragQuiet(time.Now(), lastDragMove.Load()) {
						reconcileMonitor("watch")
					}
				})
			}
		}
	})
	_ = native.SetAlwaysOnTop(cfg.AlwaysOnTop)
	_ = native.SetTaskbarVisible(cfg.ShowInTaskbar)
	if cfg.WindowPositioned {
		size := view.MinimumSize(view.Screen())
		_ = native.Restore(platform.Rect{X: cfg.WindowX, Y: cfg.WindowY, Width: int(size.Width), Height: int(size.Height)})
	}
	shell.refreshCorners()
	if hidden {
		hideWindow()
	}
	if !demo {
		scheduler.Start(ctx, time.Duration(cfg.RefreshSeconds)*time.Second, scheduledRefresh)
		refresh()
		diagnostics.Go("startup_update_check", func() { fyne.Do(func() { updates.Check(false) }) })
	}
	startPaintWatch(ctx, native.IsVisible, w, func() { view.Show(view.Screen()) })
	a.Run()
	return diagnosticRuntime.EndSession("run_return")
}
func configureMainWindow(window fyne.Window) {
	window.SetFixedSize(true)
	window.SetPadded(false)
}

func withFyneDoMigration(metadata fyne.AppMetadata) fyne.AppMetadata {
	migrations := make(map[string]bool, len(metadata.Migrations)+1)
	for name, enabled := range metadata.Migrations {
		migrations[name] = enabled
	}
	migrations["fyneDo"] = true
	metadata.Migrations = migrations
	return metadata
}

func loadSettings(path string, persist bool) settings.Config {
	cfg, err := settings.Load(path)
	if err == nil {
		if _, statErr := os.Stat(path); statErr == nil {
			return cfg
		}
	}
	cfg = settings.Default()
	if saveErr := saveSettings(path, cfg, persist); saveErr != nil {
		slog.Warn("default settings could not be saved", "error", saveErr)
	}
	return cfg
}
func saveSettings(path string, cfg settings.Config, persist bool) error {
	if !persist {
		return nil
	}
	return settings.Save(path, cfg)
}

//go:embed icon.svg
var iconSVG []byte

func appIcon() fyne.Resource {
	return fyne.NewStaticResource("quotadock.svg", iconSVG)
}
