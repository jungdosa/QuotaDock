# Changelog

Notable changes to QuotaDock. Every released version also has a
[GitHub release](https://github.com/jungdosa/QuotaDock/releases) carrying the same notes
plus checksums for its binaries.

Versions follow [Semantic Versioning](https://semver.org/). The project reaches 1.0.0 once
Windows feature verification is finished.

## [0.7.93] — 2026-12-18

### Added

- Grok can sign in through the same in-app window as Claude, for up to five accounts.
  The password stays with xAI. Cookies remain in that account's window profile and are
  not copied into QuotaDock.
- Antigravity and Grok show a plan chip when the source actually reports one. Antigravity
  uses the IDE account tier, and only while the IDE is running. The first Grok account
  uses the official CLI settings endpoint. An unrecognized tier stays hidden, and a Grok
  Auth account does not inherit another account's plan.
- When a provider has two or more accounts, the name typed in Settings appears beside the
  provider name. The provider name itself stays Claude, Codex, Antigravity, or Grok.
- A refresh in progress shows a loading line instead of the previous timestamp.
- A new installation opens in compact mode. A display mode already saved in settings is kept.

### Fixed

- Removing a Claude account stops QuotaDock from refreshing that account.
- A timed-out refresh that arrives as a bare cancellation keeps the last reading, within
  the existing five-minute limit.
- An Antigravity CLI sign-in failure is retried on the normal interval instead of turning
  the CLI path off until restart.
- Antigravity reset times reported as `MM/DD/YYYY HH:MM:SS` are read as UTC.

## [0.7.79] — 2026-10-30

This release includes the local installation and diagnostics improvements from 0.7.78.

### Fixed

- Antigravity quota checks disable the CLI's automatic updater for that child process,
  preventing its updater from briefly opening Windows Terminal during background refreshes.
- Temporary connection failures and empty usage responses keep the last successful reading
  for up to five minutes from its measurement time. Repeated refreshes do not shorten or
  extend that grace period; sign-in failures still appear immediately.
- Unavailable-provider errors display a translated message in all twelve languages instead
  of the raw `error.unavailable` key.
- Local installations verify installer and executable checksums, confirm the installed
  version, and restart QuotaDock if it was running.

### Changed

- Release diagnostics omit routine successful refresh and layout events and bound log size
  unless full local diagnostics are explicitly enabled.

## [0.7.77] — 2026-10-16

This release accumulates the work since 0.7.59.

### Added

- The first Claude account gets its own browser profile when Auth is selected explicitly, so
  signing in to another Claude account does not replace its session. Existing profile data is
  migrated when applicable.
- Each Codex account can select the shared CLI login or an isolated browser sign-in. Only one
  account uses the shared CLI login at a time.
- First-run and connection cards explain missing installations, sign-in and reconnection, with
  copy and rescan actions.
- Runtime diagnostics record CPU time, heap size and goroutine count every ten minutes.

### Fixed

- Antigravity recognizes the current IDE language-server installation path and can use its
  local quota endpoint again.
- The Antigravity connection detail shows when the quota was actually measured, including
  while a cached CLI reading is being displayed.
- The widget schedules redraws after a monitor reconnect or display change to recover a blank
  window.
- Windows release builds reject a version that differs from `FyneApp.toml` and fail if the
  installer compiler or Setup artifact is missing.

### Changed

- Connection settings use a wider, responsive layout, with more compact controls and guides.

## [0.7.59] — 2026-10-06

### Fixed

- A Claude account upgraded after signing in no longer shows its old plan, such as MAX 5X
  for a MAX 20X subscription. The plan tier now comes from Anthropic's profile endpoint every
  six hours, falling back to the value saved at sign-in.
- Crossing onto a monitor with different display scaling hides the widget for the instant it
  resizes, instead of showing it grow, shrink and draw several outlines along the way. It always
  reappears within 0.6 seconds.
- The Antigravity CLI report runs in the background, so a slow run no longer stalls the refresh;
  the language server fills in until the report arrives. When the CLI path is stopped, the log
  records why.
- Reset times in the normal window start at the same distance from every meter, instead of
  shifting with the length of each time.
- Credit balances show at most two decimal places (62498.83 rather than 62498.833005), in a
  slightly larger font.

## [0.7.56] — 2026-10-06

### Added

- Antigravity usage now comes first from the signed-in Antigravity CLI's read-only usage
  report (`agy` 1.1.11 or later), so it shows without the IDE open. When the CLI is missing or
  signed out, usage comes from the IDE's language server as before, and the CLI is tried
  again five minutes later. The report starts no agent turn and spends no quota; a report
  that cannot be verified as read-only stops the CLI path for the rest of the session.

### Fixed

- Dragging the widget onto a monitor with different display scaling resizes it the moment
  it crosses, keeping the spot you grabbed under the cursor, instead of showing a stretched,
  cut-off frame until you let go. On release it settles at once rather than about a second later.
- An Antigravity limit that does not currently apply — the Claude/GPT five-hour limit while
  the weekly one is used up — no longer shows as a usage reading. Quota reads ask
  Antigravity for fresh values.
- Claude waits at least five minutes after a rate limit, doubling up to an hour, instead of
  asking again on the next refresh. A token-service outage no longer reads as "sign in
  again", and a rejected token refresh keeps reading usage while the current token is valid.
- Additional Claude accounts signed in through the built-in browser no longer show an empty
  connected lane on a rate limit or server error, or "sign in again" on a Cloudflare check.
- A Grok week with no usage yet shows 0% instead of "–".

### Known issues

- While Antigravity usage comes from the CLI, the plan badge is not shown; the CLI report
  does not include the plan.

## [0.7.55] — 2026-10-03

### Added

- Monitor up to five Codex accounts side by side. Add an account with `+` in
  Settings → Connections, then sign in through the browser. The first account uses
  the existing Codex CLI login; additional accounts keep separate sign-in data.
- Give each Codex account its own display name and colour in normal, compact and
  nano modes and the tray tooltip. General and Spark limits remain separate for
  each account. Connection settings scroll when additional Codex accounts are shown.
- Cancel a pending Codex sign-in. Conflicting account actions are disabled during
  sign-in, and delayed refresh results cannot restore usage from the previous login.

### Changed

- Share account display and settings helpers between providers and separate Codex
  rate-limit parsing from connection management. Existing settings migrate automatically.

## [0.7.54] — 2026-10-01

### Fixed

- Moving the widget between monitors with different display scaling (for example a 4K
  screen at 125% and a 1080p screen at 100%) no longer leaves it misshapen, with a blank band
  across the top, the bottom cut off and the windows behind showing through. The window now
  settles to the right size and outline about a second after it lands.
- The widget no longer drops behind a window that already filled the monitor it was moved
  to, and a maximized window without a title bar, such as a virtual machine console, no longer
  counts as fullscreen. Video or a game that goes fullscreen over the widget still pushes it
  aside, as before.

## [0.7.53] — 2026-09-22

### Added

- Up to five Claude accounts side by side. The last Claude card in Settings → Connections
  carries `+` to add an account and `−` to remove the last one; each account has its own
  display name and colour, and a third account onward gets its own browser profile.
- A display name per Claude account, shown in every mode and above each group in compact.
- Drag a provider group up or down in the normal or compact window to reorder it; the order
  is shared by every mode, the tray tooltip and the connection cards.
- Nano can stand upright: a title-bar toggle stacks the cards down the window with the
  actions in a strip on the right, for parking the widget against the side of a screen.
- The provider name in the normal window now leads with its brand mark.

### Changed

- The normal window is tighter: rows sit closer, and the reset column is measured from the
  widest reset time the format can produce instead of a fixed width, which gives the meters
  the room back.
- A lane rides out a failed refresh on its last good reading for up to three refreshes
  before showing the failure, so a single missed minute no longer blanks it; failures that
  need the user, such as an expired sign-in, show at once.
- The second Claude account defaults to slate.
- The first-run section of every README explains the three Claude connection methods,
  including how to use the `CLAUDE_CODE_OAUTH_TOKEN` variable.

### Fixed

- Codex reported the wrong numbers when an account carries a model-specific limit. The
  account-wide allowance and the model's own allowance both cover a week, and rows sharing a
  duration were being collapsed into one, so the model's heavier figure replaced the
  account's and the account's own weekly disappeared. Each limit now keeps its own row: the
  account-wide one first, the model-scoped ones beneath it named after the model.
- The browser-backed Claude account timed out on roughly one refresh in three. Its two
  requests opened two browsers on one profile, and the second attached to the host the first
  was still shutting down; both now ride one browser.
- The window shrinks at once when nano changes shape, instead of keeping the old frame for a
  moment; a widget saved in nano no longer opens at the normal size first.

## [0.7.38] — 2026-08-29

### Fixed

- The widget no longer disappears without trace after a long run. Reading the desktop work
  area registered a fresh system callback on every call, and those registrations are
  permanent and capped per process. With the refresh cycle calling it once a minute, the cap
  was reached after roughly 33 hours of awake time and the process died on the spot — no
  dialog, no crash log, nothing. Sleep pauses that clock, which is why it looked like a
  wake-up crash rather than an uptime one. The callback is now registered once for the life
  of the process.

## [0.7.37] — 2026-08-28

### Added

- Silent shutdowns now leave evidence behind. A windowed program discards its standard error
  output, so a crash on a thread outside the app's own recovery took the process down with
  nothing written anywhere. Those stacks now land in `fatal.log` in the local app data
  folder and are folded into `crash.log` on the next launch. Nothing is uploaded — the files
  stay on your machine. This is what identified the fault fixed in 0.7.38.

## [0.7.36] — 2026-08-24

### Fixed

- The Claude session meter could show a stale figure just after its five-hour window reset.
  The older field in the usage response sometimes keeps reporting the previous window for a
  moment, so claude.ai showed the fresh, lower number while the widget still showed the old
  one. The session lane now reads the same per-limit entry the weekly lane has always
  preferred, and falls back to the older field only when that entry is absent.

## [0.7.35] — 2026-08-19

### Added

- Grok joins as the fourth provider, with the same meter-and-reset grammar as the others.
  The weekly percentage comes from the account's own billing endpoint, using the credential
  the Grok CLI already stored. Off by default: turn on **Show Grok** in Settings › Provider
  display.
- Claude can now be connected without the CLI. The **Auth** method opens Anthropic's own
  sign-in page in a window inside the app; the password goes straight to Anthropic and the
  app has no hook into the form. The session is stored only in QuotaDock's own browser
  profile — your browser's cookies are never read. An installed CLI always keeps priority;
  the in-app session serves the lane only when the CLI cannot.
- Each provider now remembers which sign-in route you picked. Existing settings are
  unaffected: without a stored choice, everything behaves exactly as before.

### Changed

- The credits line now appears only when it carries information. An account that never
  bought credits reports a zero balance, and the old surface still wrote "Credits 0".

## [0.7.34] — 2026-08-11

### Added

- QuotaDock steps aside for full-screen windows. When another program covers the whole
  monitor QuotaDock sits on, the widget drops below it and returns when the cover goes away.
  It does not wait for that window to have focus, so a paused video keeps its cover.
- The Codex lane counts reset credits alongside the balance.

### Fixed

- Switching a monitor off no longer takes the app down with it. The panic was in
  Fyne: a display that has just been freed still shows up in the monitor list, so
  reading its video mode returns nil and the dereference happens inside the event
  loop, where the app cannot catch it. Four crashes in three days here. Pinned to a
  Fyne fork carrying the missing nil checks until the fix is upstream.
- Crash logs no longer mangle Go module paths. The redactor treated
  "fyne.io/fyne/v2@v2.8.0" as an email address, so every stack frame came out as
  "[REDACTED_EMAIL]/internal/..." and traces were unreadable. Real addresses are
  still redacted.

## [0.7.32] — 2026-08-05

### Changed

- Moved "Start minimized" directly under "Start with Windows" in Settings › General. It only
  does anything when that option is on, and an unrelated row sat between them. "Always on
  top" shifts down a line.

## [0.7.31] — 2026-08-05

### Added

- A "Start minimized" toggle in Settings › General, off by default. Previously, enabling
  launch at Windows startup always sent the widget straight to the tray, so after a reboot
  there was no sign it had started at all. Now it opens visible unless you ask otherwise.
  Existing autostart entries get reconciled on first run; there is nothing to do by hand.

### Fixed

- Autostart is now detected by executable path instead of an exact match on the whole command
  string. Installations carrying an older Run entry used to look as though autostart had been
  turned off.

## [0.7.30] — 2026-08-05

### Fixed

- Opening the window from the tray could produce an empty frame. If QuotaDock was set to
  launch at startup it began hidden, and clicking the desktop or taskbar icon from that state
  sometimes gave you borders with nothing inside. Restarting the app was the only way out.
  The path that revived the window skipped the drawing engine. QuotaDock now watches for the
  moment the window actually becomes visible, reconciles its state then, and repaints if the
  surface is still blank.

## [0.7.26] — 2026-08-04

Ten internal builds since 0.7.15, released together.

### Added

- Claude credit balance in the lane header, with a per-provider toggle in Settings. No extra
  sign-in: the figure was already in the response the app receives.
- Japanese, Simplified Chinese and Traditional Chinese, bringing the total to twelve
  languages. Display language follows Windows, or you can pick one in Settings.
- A usage summary in the tray icon tooltip, so you can read current usage on hover without
  opening the window.

### Fixed

- Codex now recovers a dropped connection by itself rather than waiting for you to press
  Reconnect. A single transient failure gets one grace attempt, and states a reconnect cannot
  fix (CLI missing, outdated, or signed out) are left alone.
- The window comes back onto a visible work area when the monitor layout changes, such as
  after a display is switched off or a resolution changes.
- A blank window repaints itself. Rarely, usually after an unclean shutdown, the window would
  come up with nothing drawn. QuotaDock now checks three times after startup that painting
  really happened, and repaints if it did not.

### Changed

- Resized the display-mode icons so the normal / compact / nano hierarchy reads at a glance.
- Added a local diagnostic log at `%LOCALAPPDATA%\QuotaDock\quotadock.log`. It records
  start and exit, refresh outcomes, and connection-state changes. It never records usage
  figures, accounts, or tokens. Capped at 1 MB, and nothing is sent anywhere.

## [0.7.15] — 2026-07-30

The first release after the repository went public. Earlier versions are listed under
[releases](https://github.com/jungdosa/QuotaDock/releases).

[0.7.55]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.55
[0.7.54]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.54
[0.7.53]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.53
[0.7.38]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.38
[0.7.37]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.37
[0.7.36]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.36
[0.7.35]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.35
[0.7.34]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.34
[0.7.32]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.32
[0.7.31]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.31
[0.7.30]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.30
[0.7.26]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.26
[0.7.15]: https://github.com/jungdosa/QuotaDock/releases/tag/v0.7.15
