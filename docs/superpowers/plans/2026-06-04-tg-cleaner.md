# tg-cleaner Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build `tg-cleaner`, a Go CLI that logs in as a Telegram user account over MTProto and bulk-manages dialogs via a hacker-green Bubble Tea TUI plus headless Cobra subcommands.

**Architecture:** A single binary. `cmd/` (Cobra) holds entry points; `internal/tg` wraps the `gotd/td` client, auth, encrypted session, and dialog fetching; `internal/actions` implements one MTProto verb per file behind a uniform `func(ctx, api, Dialog, opts) error` signature driven by a shared `runBulk`; `internal/ui` is the Bubble Tea TUI; `internal/theme` is the single source of all colors/styles. The TUI and headless logic both run inside `gotd`'s blocking `client.Run` callback so the live API is available.

**Tech Stack:** Go 1.22, `gotd/td`, `charmbracelet/bubbletea`+`lipgloss`+`bubbles`, `pterm`, `spf13/cobra`, `zalando/go-keyring`, AES-256-GCM.

---

## File Structure

| Path | Responsibility |
|---|---|
| `go.mod` | module `tg-cleaner`, deps |
| `main.go` | calls `cmd.Execute()` |
| `internal/theme/theme.go` | color tokens + lipgloss styles + banner colors |
| `internal/theme/banner.go` | `XLAB.CODES` figlet banner + subtitle via pterm |
| `internal/tg/session.go` | `EncryptedStorage` implementing gotd `session.Storage`; AES-GCM + keyring key mgmt; `Logout()` |
| `internal/tg/client.go` | `Config` from env; `WithClient(ctx, fn)`; `IsAuthorized` |
| `internal/tg/auth.go` | phone→code→2FA `auth.UserAuthenticator`; `Login` |
| `internal/tg/dialogs.go` | `Dialog`, `DialogType`, `Fetch`/`FetchPage`, entity mapping |
| `internal/tg/filter.go` | `Filter`, `ParseFilter`, `Matches` |
| `internal/actions/actions.go` | `Action`, `Options`, `Result`, `runBulk`, FLOOD_WAIT handling |
| `internal/actions/{delete,leave,mute,block,clear,report}.go` | one verb each |
| `internal/actions/export.go` | export to json/txt |
| `cmd/root.go` | root cmd, persistent flags, banner, launches TUI when no subcommand |
| `cmd/auth.go` | `auth`, `logout` |
| `cmd/list.go` `cmd/stats.go` `cmd/export.go` `cmd/clean.go` `cmd/block.go` | headless commands |
| `internal/ui/model.go` `list.go` `detail.go` `filter.go` `confirm.go` | TUI |
| `README.md` | docs |

Note: `filter.go` lives in `internal/tg` (not `ui`) so headless commands reuse it without importing the UI; `internal/ui/filter.go` is only the filter-bar widget.

---

### Task 1: Module, theme, banner (compiles, runnable banner)

**Files:** Create `go.mod`, `main.go`, `internal/theme/theme.go`, `internal/theme/banner.go`.

- [ ] **Step 1:** `go mod init tg-cleaner`
- [ ] **Step 2:** Add deps: `go get github.com/gotd/td github.com/charmbracelet/bubbletea github.com/charmbracelet/lipgloss github.com/charmbracelet/bubbles github.com/pterm/pterm github.com/spf13/cobra github.com/zalando/go-keyring`
- [ ] **Step 3:** Write `theme.go` exporting color tokens (`Primary=#00FF41`, `Secondary=#00A32A`, `Background=#000000`, `SelectedFG=#000000`) and lipgloss styles: `Banner`, `Subtitle`, `Header`, `StatusBar`, `Row`, `RowSelected`, `RowCursor`, `Border` (RoundedBorder, primary), `FilterBar`, `Error`, `Dim`, `Badge`, `Mute`. No `lipgloss.Color` constructed anywhere else.
- [ ] **Step 4:** Write `banner.go`: `Print()` renders `XLAB.CODES` via `pterm.DefaultBigText`/figure letters in primary green on black, subtitle `Telegram Chat Manager  •  by xlab.codes` in secondary, then `Connecting(fn)` runs a pterm spinner while `fn` executes.
- [ ] **Step 5:** `main.go` → `cmd.Execute()` (stub `cmd` package returns nil for now, or temporarily print banner). Build: `go build ./...`. Commit.

### Task 2: Encrypted session storage (TDD)

**Files:** Create `internal/tg/session.go`, `internal/tg/session_test.go`.

Interface to satisfy: `gotd` `session.Storage` = `LoadSession(ctx) ([]byte, error)` + `StoreSession(ctx, []byte) error`.

- [ ] **Step 1 (test first):** `session_test.go`: encrypt/decrypt round-trip using `newCipher(key)` helper — store bytes, load returns same bytes; wrong key fails; `LoadSession` on missing file returns `session.ErrNotFound`.
- [ ] **Step 2:** Run, expect fail.
- [ ] **Step 3:** Implement `EncryptedStorage{path string, key []byte}`. `aesgcm` encrypt with random nonce prepended. `StoreSession` writes `nonce||ciphertext` to path (0600). `LoadSession` reads, decrypts; missing file → `session.ErrNotFound`.
- [ ] **Step 4:** Key mgmt: `loadOrCreateKey()` — read 32-byte key from keyring (`keyring.Get("tg-cleaner","session-key")`); if missing, generate via `crypto/rand`, store; on keyring error fall back to `~/.config/tg-cleaner/key` (0600) and warn once. `DefaultStorage()` returns `*EncryptedStorage` at `~/.config/tg-cleaner/session.enc`.
- [ ] **Step 5:** `Logout()` deletes session file + keyring entry (ignore not-found). Run tests, build, commit.

### Task 3: Client + auth

**Files:** Create `internal/tg/client.go`, `internal/tg/auth.go`.

- [ ] **Step 1:** `client.go`: `Config{AppID int, AppHash string}` from `TG_API_ID`/`TG_API_HASH` via `LoadConfig() (Config,error)` (friendly error w/ my.telegram.org link if missing/non-int).
- [ ] **Step 2:** `WithClient(ctx, requireAuth bool, fn func(ctx, *tg.Client) error) error`: build `telegram.NewClient(appID, appHash, telegram.Options{SessionStorage: DefaultStorage()})`; `client.Run(ctx, func(ctx){ if requireAuth && !authorized → return ErrNotAuthorized; return fn(ctx, client.API()) })`. `authorized` via `client.Auth().Status`.
- [ ] **Step 3:** `auth.go`: `termAuth` implements `auth.UserAuthenticator`: `Phone` prompts (stdin), `Password` prompts 2FA (hidden via `golang.org/x/term`), `Code` prompts OTP; `SignUp`/`AcceptTermsOfService` return errors (we never sign up). `Login(ctx)` = `WithClient(ctx,false,...)` running `auth.NewFlow(termAuth{}, auth.SendCodeOptions{}).Run(ctx, client.Auth())` then prints success. Build, commit.

### Task 4: Dialog model + fetch (TDD on mapping)

**Files:** Create `internal/tg/dialogs.go`, `internal/tg/dialogs_test.go`.

Types:
```go
type DialogType int
const ( DM DialogType = iota; Group; Channel; Bot; Saved )
func (t DialogType) Icon() string // 👤👥📢🤖🔖
func (t DialogType) String() string
type Dialog struct { ID int64; Peer tg.InputPeerClass; Type DialogType; Name, Username, LastMessage string; Unread int; Muted, IsService, Empty bool; Members int }
```
- [ ] **Step 1 (test):** `classifyUser` (bot flag→Bot else DM), self→Saved; service-message detection sets `IsService`; empty `LastMessage`+no top message → `Empty`. Test pure helpers with constructed gotd types where cheap; otherwise test `DialogType.Icon/String`.
- [ ] **Step 2:** fail.
- [ ] **Step 3:** Implement `FetchAll(ctx, api, selfID int64) ([]Dialog, error)` using `query.GetDialogs(api).BatchSize(50).ForEach(...)` (from `github.com/gotd/td/telegram/query`). Map peer+entity maps to `Dialog`. Detect mute from `dialog.NotifySettings.MuteUntil`. Determine name/username/members/last message from the entities + last message text (service msg → describe action, set IsService).
- [ ] **Step 4:** `Self(ctx, api) (int64, error)` via `users.getUsers(InputUserSelf)`. Run tests, build, commit.

### Task 5: Filter (TDD)

**Files:** Create `internal/tg/filter.go`, `internal/tg/filter_test.go`.

```go
type Filter struct { Name string; Type *DialogType; Service, Muted, Unread, Empty bool }
func ParseFilter(s string) Filter
func (f Filter) Matches(d Dialog) bool
```
- [ ] **Step 1 (test):** `--type=group` sets Type=Group; `--muted` etc set flags; bare words join into Name; `Matches` honors all predicates; name match is case-insensitive substring + fuzzy subsequence; keyword also matches `LastMessage`.
- [ ] **Step 2:** fail. **Step 3:** implement. **Step 4:** pass, build, commit.

### Task 6: Actions + runBulk (TDD on runBulk)

**Files:** Create `internal/actions/actions.go`, `actions_test.go`, `{delete,leave,mute,block,clear,report}.go`, `export.go`.

```go
type Options struct { DryRun, Revoke, AlsoDelete bool }
type Action struct { Name string; Verb string; Run func(ctx, api, tg.Dialog, Options) error }
type Outcome struct { Dialog tg.Dialog; Status string; Err error } // ok|failed|skipped|would-…
type Result struct { OK, Failed, Skipped int; Outcomes []Outcome }
func RunBulk(ctx, api, act Action, ds []tg.Dialog, opts Options, progress func(done,total int, d tg.Dialog)) Result
```
- [ ] **Step 1 (test):** RunBulk with a fake action: counts ok/failed; dry-run records `would-<verb>` and never calls Run; a returned `FLOOD_WAIT_3`-style error (use gotd `tgerr` or a sentinel) triggers a backoff hook (inject `sleep func(time.Duration)`) then retry once.
- [ ] **Step 2:** fail. **Step 3:** implement `RunBulk`: loop, progress callback, dry-run short-circuit, `tgerr.Is(err,"FLOOD_WAIT")`→sleep `tgerr.AsFloodWait` duration & retry. Tally Result.
- [ ] **Step 4:** Implement each verb file calling its MTProto method (delete=`MessagesDeleteHistory` revoke / channel delete; leave=`ChannelsLeaveChannel` or `MessagesDeleteChatUser`; mute=`AccountUpdateNotifySettings`; block=`ContactsBlock`(+delete); clear=`MessagesDeleteHistory` JustClear; report=`MessagesReport`/`AccountReportPeer` spam). Export: `ExportDialogs(ds, format) (string,error)` json/txt. Tests pass, build, commit.

### Task 7: Cobra commands

**Files:** Create `cmd/root.go`, `cmd/auth.go`, `cmd/list.go`, `cmd/stats.go`, `cmd/export.go`, `cmd/clean.go`, `cmd/block.go`; update `main.go`.

- [ ] **Step 1:** `root.go`: rootCmd (`tg-cleaner`), persistent `--dry-run`, `-y/--yes`; `RunE` = print banner, `tg.Connecting`, then launch TUI (`ui.Run(ctx, api, dialogs)`). `Execute()`.
- [ ] **Step 2:** `auth.go`: `auth` → `tg.Login`; `logout` → `tg.Logout` + message.
- [ ] **Step 3:** `list.go`: flags `--type --filter`; `WithClient` true → FetchAll → apply `ParseFilter` → print rows to stdout (icon, name, preview). `stats.go`: counts by type + muted/unread total. `export.go`: `--format json|txt` → `ExportDialogs` to stdout.
- [ ] **Step 4:** `clean.go`: flags `--filter --type --dry-run --yes`; select dialogs, confirm unless `--yes`, choose action (default delete; `--action=leave|mute|...` flag), `RunBulk`, print summary table. `block.go`: `--user=@username` → resolve via `contacts.resolveUsername` → `ContactsBlock`.
- [ ] **Step 5:** Build, commit.

### Task 8: TUI

**Files:** Create `internal/ui/model.go`, `list.go`, `detail.go`, `filter.go`, `confirm.go`.

- [ ] **Step 1:** `model.go`: `Model{ dialogs []tg.Dialog; filtered []int; selected map[int64]bool; cursor, offset int; mode (list|filter|detail|confirm); filterInput textinput; api; width,height; status string; result *actions.Result }`. `Run(ctx, api, ds)` runs `tea.NewProgram(model, tea.WithAltScreen())`.
- [ ] **Step 2:** `list.go` view: sticky header (active filter + selected count + total), paginated rows (icon, name, truncated preview, unread badge, mute 🔇), cursor + selected styling from theme, status bar with keybinds. Key handling: ↑/↓/pgup/pgdn nav, `space` toggle, `A` select visible, `shift+A`/`ctrl+a` select all, `esc` deselect, `/` → filter mode, `enter` → detail, `D/L/M/B/C/R/E` → confirm mode for that action, `q` quit.
- [ ] **Step 3:** `filter.go`: textinput; live `ParseFilter`+`Matches` recompute `filtered` on each keystroke; `enter`/`esc` exits filter mode keeping filter applied.
- [ ] **Step 4:** `confirm.go`: shows action + count + (if dry-run) preview table; `y` runs action via `actions.RunBulk` in a `tea.Cmd` with progress messages (`Deleting 47/200…`); on done shows summary; `n/esc` cancels.
- [ ] **Step 5:** `detail.go`: panel with full name, username, ID, type, members, and action buttons (D/L/M/B/C/R, copy ID). Build, commit.

### Task 9: README + final verification

**Files:** Create `README.md`.

- [ ] **Step 1:** README per spec §README Requirements: prerequisites (Go, my.telegram.org → `TG_API_ID`/`TG_API_HASH`), install (`go install`/build), `auth` walkthrough, all commands+flags+examples, full keybind table, responsible-use notice + `--dry-run` advice.
- [ ] **Step 2:** `go vet ./...`, `go build ./...`, `go test ./...`. Fix issues. Commit.

---

## Self-Review

- **Spec coverage:** banner✓(T1) auth/2FA✓(T3) session enc✓(T2) TUI list+header+statusbar✓(T8) filters✓(T5/T8) selection+bulk keys✓(T8) detail✓(T8) dry-run✓(T6) all cobra subcommands✓(T7) safety/confirm/progress/FLOOD_WAIT/summary✓(T6/T8) theme central✓(T1) structure✓ README✓(T9). Note: spec listed `internal/ui/filter.go` only; plan adds `internal/tg/filter.go` for shared logic — documented above.
- **Type consistency:** `Dialog`/`DialogType` defined T4 and reused T5–T8; `Action/Options/Result/RunBulk` defined T6 reused T7/T8; `Filter/ParseFilter/Matches` T5 reused T7/T8. Signatures consistent.
- **Placeholders:** none.
