# tg-cleaner

> **Telegram Chat Manager CLI** · by **XLAB.CODES**

A hacker-green terminal tool that logs in as your **Telegram user account** (not a
bot) over MTProto and lets you list, filter, and bulk-delete / leave / mute /
block / clear / report thousands of chats — from an interactive TUI or scriptable
subcommands.

```
██╗  ██╗██╗      █████╗ ██████╗    ██████╗ ██████╗ ██████╗ ███████╗███████╗
╚██╗██╔╝██║     ██╔══██╗██╔══██╗  ██╔════╝██╔═══██╗██╔══██╗██╔════╝██╔════╝
 ╚███╔╝ ██║     ███████║██████╔╝  ██║     ██║   ██║██║  ██║█████╗  ███████╗
 ██╔██╗ ██║     ██╔══██║██╔══██╗  ██║     ██║   ██║██║  ██║██╔══╝  ╚════██║
██╔╝ ██╗███████╗██║  ██║██████╔╝  ╚██████╗╚██████╔╝██████╔╝███████╗███████║
╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝    ╚═════╝ ╚═════╝ ╚═════╝ ╚══════╝╚══════╝
        Telegram Chat Manager  •  by xlab.codes
```

---

## ⚠️ Important notice

tg-cleaner authenticates as a **user account**, not a bot. Telegram may flag
automated bulk actions and temporarily rate-limit (`FLOOD_WAIT`) or restrict your
account. **Use responsibly, and always run with `--dry-run` first** to preview
exactly what will change. Destructive actions cannot be undone.

---

## What's in this download

```
tg-cleaner/
├── bin/                            # ready-to-run binaries — no toolchain needed
│   ├── tg-cleaner-linux-amd64      #   Linux, Intel/AMD 64-bit
│   ├── tg-cleaner-linux-arm64      #   Linux, ARM 64-bit (Raspberry Pi, etc.)
│   ├── tg-cleaner-macos-arm64      #   macOS, Apple Silicon (M1/M2/M3/M4)
│   ├── tg-cleaner-macos-amd64      #   macOS, Intel
│   ├── tg-cleaner-windows-amd64.exe#   Windows 10/11, 64-bit
│   └── SHA256SUMS.txt              #   integrity checksums (see Verify below)
├── README.md             # this file
├── tg-cleaner-prompt.md  # the original build spec (also in the Appendix below)
├── main.go go.mod go.sum # full Go source — rebuild it yourself if you prefer
├── cmd/  internal/       # source packages (CLI + TUI + Telegram client)
└── docs/                 # design specs & implementation plans
```

Every binary is a self-contained **static** build with no runtime dependencies.
Pick the one for your OS/CPU in [Run tg-cleaner](#run-tg-cleaner) — or
[build from source](#building-from-source) on any other platform.

---

## Prerequisites

A Telegram **API ID** and **API Hash** (free, takes a minute) — required no
matter how you run tg-cleaner:

1. Go to <https://my.telegram.org> and log in with your phone number.
2. Open **API development tools**.
3. Create an app (any title/short-name). Copy the **`api_id`** and **`api_hash`**.
4. Set them as environment variables for your shell:

   **Linux / macOS** (bash/zsh):
   ```bash
   export TG_API_ID=1234567
   export TG_API_HASH=0123456789abcdef0123456789abcdef
   ```
   Add these lines to `~/.bashrc` / `~/.zshrc` to persist them across sessions.

   **Windows — PowerShell:**
   ```powershell
   $env:TG_API_ID="1234567"
   $env:TG_API_HASH="0123456789abcdef0123456789abcdef"
   ```
   To persist across reboots: `setx TG_API_ID 1234567` and
   `setx TG_API_HASH 0123456789abcdef0123456789abcdef` (then reopen the terminal).

   **Windows — Command Prompt (cmd):**
   ```bat
   set TG_API_ID=1234567
   set TG_API_HASH=0123456789abcdef0123456789abcdef
   ```

> Building from source additionally requires **Go 1.25+**. The prebuilt binary
> needs no toolchain.

> **Clipboard (optional):** the TUI's "copy ID" uses your system clipboard. On
> Linux that needs `xclip`, `xsel`, or `wl-clipboard` installed; without one,
> tg-cleaner just shows the ID in the status bar instead.

---

## Run tg-cleaner

First make sure your `TG_API_ID` / `TG_API_HASH` are set (see
[Prerequisites](#prerequisites)). Then run the binary for your OS/CPU from the
`bin/` folder — no build step, no toolchain.

> tg-cleaner is a **terminal** app. Run it from a real terminal — not by
> double-clicking — so the interactive TUI and color rendering work.

### 🐧 Linux

Pick `tg-cleaner-linux-amd64` (Intel/AMD) or `tg-cleaner-linux-arm64` (ARM,
e.g. Raspberry Pi). From the unzipped folder:

```bash
chmod +x ./bin/tg-cleaner-linux-amd64       # first time only
./bin/tg-cleaner-linux-amd64 --help
./bin/tg-cleaner-linux-amd64 auth           # log in once
./bin/tg-cleaner-linux-amd64                # launch the interactive TUI
```

> Tip: copy it onto your `PATH` to type just `tg-cleaner`:
> `sudo cp ./bin/tg-cleaner-linux-amd64 /usr/local/bin/tg-cleaner`.
> Clipboard "copy ID" needs `xclip`, `xsel`, or `wl-clipboard`; without one the
> ID is shown in the status bar instead.

### 🍎 macOS

Pick `tg-cleaner-macos-arm64` (**Apple Silicon** — M1/M2/M3/M4) or
`tg-cleaner-macos-amd64` (**Intel**). In **Terminal**, from the unzipped folder:

```bash
chmod +x ./bin/tg-cleaner-macos-arm64                 # first time only
xattr -d com.apple.quarantine ./bin/tg-cleaner-macos-arm64   # clear Gatekeeper flag
./bin/tg-cleaner-macos-arm64 auth                     # log in once
./bin/tg-cleaner-macos-arm64                          # launch the interactive TUI
```

> The `xattr` step is needed because the binary is downloaded and unsigned —
> without it macOS shows *"cannot be opened because the developer cannot be
> verified."* Clipboard "copy ID" works out of the box via the built-in
> `pbcopy`. Not sure which chip you have?  → menu → **About This Mac**.

### 🪟 Windows 10 / 11

Use `tg-cleaner-windows-amd64.exe`. Open **PowerShell** (or **Windows
Terminal**) in the unzipped folder:

```powershell
cd path\to\tg-cleaner
.\bin\tg-cleaner-windows-amd64.exe --help
.\bin\tg-cleaner-windows-amd64.exe auth      # log in once
.\bin\tg-cleaner-windows-amd64.exe           # launch the interactive TUI
```

> Use **Windows Terminal** or **PowerShell** for proper colors and Unicode
> (the legacy `conhost` console renders the banner poorly). SmartScreen may warn
> on first run — choose **More info → Run anyway**. Throughout this README,
> replace `./tg-cleaner …` with `.\bin\tg-cleaner-windows-amd64.exe …`.

---

## Verify your download (optional)

`bin/SHA256SUMS.txt` holds the SHA-256 hash of every binary so you can confirm
your copy wasn't corrupted or tampered with in transit.

```bash
cd bin
sha256sum -c SHA256SUMS.txt        # Linux
shasum -a 256 -c SHA256SUMS.txt    # macOS
```

```powershell
# Windows PowerShell — compare against the matching line in SHA256SUMS.txt
Get-FileHash .\bin\tg-cleaner-windows-amd64.exe -Algorithm SHA256
```

Each line should report `OK` (or the hashes should match). These binaries are
**not** code-signed, so macOS Gatekeeper and Windows SmartScreen will still warn
on first run — see the per-platform notes above.

---

## Building from source

Any platform with [Go 1.25+](https://go.dev/dl/) installed. From the unzipped
package directory:

```bash
go build -o tg-cleaner .          # Linux / macOS  →  ./tg-cleaner
go build -o tg-cleaner.exe .      # Windows        →  .\tg-cleaner.exe
```

Or **cross-compile** one binary for another OS from a single machine:

```bash
GOOS=linux   GOARCH=amd64 go build -o tg-cleaner-linux       .
GOOS=darwin  GOARCH=arm64 go build -o tg-cleaner-macos-arm64 .   # Apple Silicon
GOOS=darwin  GOARCH=amd64 go build -o tg-cleaner-macos-intel .
GOOS=windows GOARCH=amd64 go build -o tg-cleaner.exe         .
```

---

## Instructions (step by step)

> The steps below write `tg-cleaner` for brevity. Substitute your platform's
> binary from `bin/` (see [Run tg-cleaner](#run-tg-cleaner)) — or copy/rename it
> to `tg-cleaner` (`tg-cleaner.exe` on Windows) so these commands work verbatim.

Follow these in order the first time:

1. **Get your API credentials** and set `TG_API_ID` / `TG_API_HASH`
   (see [Prerequisites](#prerequisites)). Without them every command exits with a
   reminder pointing to my.telegram.org.

2. **Pick your binary** from `bin/` for your OS/CPU and make it runnable
   (`chmod +x` on Linux/macOS; clear quarantine on macOS). No build needed — see
   [Run tg-cleaner](#run-tg-cleaner). Prefer to compile it yourself? See
   [Building from source](#building-from-source).

3. **Log in once:**

   ```bash
   ./tg-cleaner auth
   ```

   Enter your phone (with country code), then the login code Telegram sends you,
   then your 2FA password if you have one. The session is saved encrypted, so you
   won't log in again until you `logout`.

4. **Look before you leap** — list and count your chats first:

   ```bash
   ./tg-cleaner stats
   ./tg-cleaner list --type=channel
   ```

5. **Always preview destructive actions with `--dry-run`:**

   ```bash
   ./tg-cleaner clean --type=channel --action=leave --dry-run
   ```

   Inspect the printed `Action | Chat Name | Type | Status` table. Nothing has
   changed yet.

6. **Run it for real** once the preview looks right (add `-y` to skip the prompt):

   ```bash
   ./tg-cleaner clean --type=channel --action=leave
   ```

7. **Or use the interactive TUI** for hands-on cleanup:

   ```bash
   ./tg-cleaner            # opens the menu hub; add --dry-run to preview every action
   ```

   The hub lists **Clean Deleted Accounts**, **Browse / Filter Chats**,
   **Stats**, **Export all**, **Settings**, and **Quit**. Move with `↑/↓`,
   `Enter` to select, `Esc` to go back (and to quit from the hub). The XLAB
   banner stays pinned on every screen.

   In **Browse**, press `Space` to select chats (or `v` for a range, `/` to
   filter then `a` to select all matches, `i` to invert), sort with `s`, review
   with `o` (selected-only), then press `D` / `L` / `M` / `B` / `C` / `R` and
   confirm with `y`. Press `?` any time for the full keybinding overlay.
   **Settings** toggles dry-run and delete-for-everyone in-session. See the
   [TUI keybinds](#tui-keybinds) below.

8. **When you're done**, optionally clear the saved session:

   ```bash
   ./tg-cleaner logout
   ```

### Typical workflows

```bash
# Leave every channel you've joined (preview, then commit):
./tg-cleaner clean --type=channel --action=leave --dry-run
./tg-cleaner clean --type=channel --action=leave -y

# Delete every "Deleted Account" DM (preview, then commit):
./tg-cleaner clean --deleted --action=delete --dry-run
./tg-cleaner clean --deleted --action=delete -y

# Delete chats whose last message is the "X joined Telegram" system notice:
./tg-cleaner clean --filter="--service joined Telegram" --action=delete --dry-run

# Mute every group:
./tg-cleaner clean --type=group --action=mute -y

# Mass-clear history of muted DMs:
./tg-cleaner clean "--type=dm --muted" --action=clear --dry-run

# Back up the full dialog list before cleaning:
./tg-cleaner export --format=json > dialogs-backup.json

# Block a known spammer:
./tg-cleaner block --user=@spammer
```

> `--filter` takes a single quoted string of filter tokens (see
> [Filtering](#filtering)); `--type` is a shortcut for `--type=…` inside it.

---

## First-time setup

```bash
tg-cleaner auth
```

You'll be prompted for:

1. **Phone number** (with country code, e.g. `+15551234567`)
2. **Login code** — sent to you inside Telegram
3. **2FA password** — only if you have two-step verification enabled

The session is then saved **encrypted** (AES-256-GCM; key stored in your OS
keyring, falling back to `~/.config/tg-cleaner/key`). You won't need to log in
again until you run `tg-cleaner logout`.

---

## Commands

| Command | Description |
|---|---|
| `tg-cleaner` | Launch the interactive TUI |
| `tg-cleaner auth` | Log in / re-authenticate |
| `tg-cleaner logout` | Clear the saved session |
| `tg-cleaner list` | Print dialogs to stdout (pipeable) |
| `tg-cleaner stats` | Show counts by type, plus muted/unread |
| `tg-cleaner export` | Export the full dialog list |
| `tg-cleaner clean` | Headless bulk action over a filter |
| `tg-cleaner block` | Block a specific user by username |

### Global flags

| Flag | Description |
|---|---|
| `--dry-run` | Preview destructive actions; make **zero** changes |
| `-y`, `--yes` | Skip confirmation prompts |

### `list`

```bash
tg-cleaner list                          # everything
tg-cleaner list --type=group             # groups only
tg-cleaner list --filter="--muted joined Telegram"
tg-cleaner list --json | jq .            # machine-readable
```
On a terminal `list` prints a colored, accent-styled table (`TYPE  ID  NAME  UNRD
PREVIEW`); when piped it falls back to plain tab-separated rows with no ANSI, so
it stays grep/cut-friendly.

| Flag | Description |
|---|---|
| `--type` | `dm` \| `group` \| `channel` \| `bot` |
| `--filter` | Filter expression (see **Filtering**) |
| `--deleted` | Shortcut for `--filter="--deleted"` (deleted-account DMs only) |
| `--plain` | Force plain tab-separated output even on a terminal |
| `--json` | Emit a JSON array |

### `stats`

```bash
tg-cleaner stats
tg-cleaner stats --json          # JSON object of counts
```
On a terminal `stats` renders a bordered panel with accent-colored type chips;
`--plain` forces aligned `key : value` lines and `--json` emits a counts object.

### `export`

```bash
tg-cleaner export --format=json > dialogs.json
tg-cleaner export --format=txt  > dialogs.txt
```

### `clean`

```bash
# Preview first — always.
tg-cleaner clean --type=channel --dry-run

# Leave every channel, no prompt:
tg-cleaner clean --type=channel --action=leave --yes

# Delete every chat whose last message says "joined Telegram":
tg-cleaner clean --filter="joined Telegram" --action=delete --dry-run
```

| Flag | Description |
|---|---|
| `--type` | `dm` \| `group` \| `channel` \| `bot` |
| `--filter` | Filter expression (see **Filtering**) |
| `--deleted` | Shortcut for `--filter="--deleted"` (deleted-account DMs only) |
| `--action` | `delete` \| `leave` \| `mute` \| `block` \| `clear` \| `report` (default `delete`) |
| `--dry-run` | Preview only (shows a prominent `DRY-RUN` badge) |
| `--yes` / `-y` | Skip the confirmation prompt |
| `--plain` | Force plain summary output even on a terminal |

After running, a summary table prints: `Action | Chat Name | Type | Status` —
colored on a terminal, tab-separated when piped.

### `block`

```bash
tg-cleaner block --user=@spammer
tg-cleaner block --user=@spammer --dry-run
```

---

## Filtering

The TUI filter bar (open with `/`) and the `--filter` flag share one syntax.
Combine any of these tokens; bare words fuzzy-match the chat name **and** the last
message text:

| Token | Matches |
|---|---|
| `--type=dm\|group\|channel\|bot` | Dialogs of that type |
| `--service` | Service/system messages (e.g. "X joined Telegram") |
| `--muted` | Muted chats |
| `--unread` | Chats with unread messages |
| `--empty` | Chats with no messages exchanged |
| `--deleted` | DMs whose user deleted their account ("Deleted Account") |
| `any words` | Fuzzy match on name / last-message text |

Example: `--type=group --muted standup`

---

## TUI keybinds

| Key | Action |
|---|---|
| `↑` / `k`, `↓` / `j` | Move cursor |
| `PgUp` / `PgDn` | Page up / down |
| `g` / `Home`, `G` / `End` | Jump to top / bottom |
| `Space` | Toggle select chat under cursor |
| `v` | Visual range select: anchor here, then move to extend (`Space`/`v` commit, `Esc` cancel) |
| `Shift+↑` / `Shift+↓` | Extend the range selection (where the terminal sends it) |
| `i` | Invert selection across the current view |
| `a` | Select all currently filtered |
| `A` / `Ctrl+A` | Select all loaded dialogs |
| `s` | Cycle sort: default → name → unread → type → muted |
| `S` | Toggle sort direction (asc/desc); the active column header shows a `▲`/`▼` arrow |
| `o` | Toggle selected-only view (show just the chats you've selected) |
| `Esc` | Cancel range / deselect all / exit selected-only / return to the menu hub (in that order) |
| `/` | Open filter bar (live — shows a running match/total count while you type) |
| `:` / `Ctrl+K` | Open the fuzzy command palette (actions, sorts, filter presets) |
| `F1`–`F5` | Filter presets: unread, muted, groups, channels, deleted |
| `Enter` | Open chat detail panel |
| `?` | Toggle the keybinding help overlay |
| `D` | **Delete** selected |
| `L` | **Leave** selected groups/channels |
| `M` | **Mute** selected |
| `B` | **Block** selected users (DMs) |
| `C` | **Clear history** of selected |
| `R` | **Report** selected as spam |
| `E` | **Export** selected to `tg-cleaner-export.json` |
| `q` / `Ctrl+C` | Quit |

On wide terminals **Browse** shows a two-pane layout — the dialog list (with a
scrollbar gutter and `row X/Y` position) on the left and a live detail preview of
the highlighted chat on the right; it collapses to a single pane on narrow
terminals. A two-line status/help footer is pinned to the bottom of every screen,
and `?` opens a full keybinding cheat-sheet.

In the **detail** panel: `D L M B C R` act on that one chat (ignoring any
multi-selection), `y` / `c` copy its Telegram ID to the clipboard, `?` opens the
help overlay, `Esc` returns to the list. In a **confirmation** prompt: `y` to
proceed, `n` / `Esc` to cancel.

---

## How it works

| Layer | Library |
|---|---|
| Telegram MTProto | [`gotd/td`](https://github.com/gotd/td) |
| TUI | [`charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) + [`lipgloss`](https://github.com/charmbracelet/lipgloss) |
| Banner / spinners | [`pterm`](https://github.com/pterm/pterm) |
| CLI | [`spf13/cobra`](https://github.com/spf13/cobra) |
| Session encryption | AES-256-GCM + [`go-keyring`](https://github.com/zalando/go-keyring) |

Dialogs are fetched **lazily** in **batches of 50** via `messages.getDialogs`
with `offset` pagination. The TUI opens as soon as you connect and pulls more
pages as you scroll (and while a narrow filter still needs matches), so startup
is instant even with thousands of chats. The header shows `loaded: N+…` while
fetching and `loaded: N (all)` once complete. Headless commands
(`list`/`stats`/`export`/`clean`) drain all pages before producing output. Bulk
operations auto-pause and retry on `FLOOD_WAIT_X`.

---

## Appendix — original build prompt

tg-cleaner was specced and generated from the prompt below (also shipped as
`tg-cleaner-prompt.md` in this package). It records the intended design, stack,
and full feature set — handy if you want to fork, extend, or regenerate the tool.

<details>
<summary><b>Click to expand the full build prompt</b></summary>

### tg-cleaner — Claude Code Build Prompt
> Telegram Chat Manager CLI · by **XLAB.CODES**

---

#### Overview

Build a Telegram Chat Manager CLI tool in Go called **`tg-cleaner`** for the brand **XLAB.CODES**. This tool acts as a **user account** (not a bot) using the Telegram MTProto protocol to manage, filter, bulk delete, leave, block, and clean thousands of chats from the terminal.

---

#### Stack

| Layer | Library |
|---|---|
| Telegram MTProto | `gotd/td` |
| TUI framework | `charmbracelet/bubbletea` |
| TUI styling | `charmbracelet/lipgloss` |
| Boot banner / spinners | `pterm` |
| CLI commands | `spf13/cobra` |
| Session storage | Encrypted local file via `go-keyring` or AES file |

---

#### Boot Experience

- On every launch, render a full-width ASCII banner: **`XLAB.CODES`** using block/figlet-style characters
- Color: hacker green **`#00FF41`** on pure black **`#000000`**
- Subtitle line beneath banner: `Telegram Chat Manager  •  by xlab.codes` in dim green **`#00A32A`**
- Follow with an animated `connecting...` spinner (pterm) before the TUI loads
- The banner must feel like a hacker terminal — Matrix / Mr. Robot aesthetic throughout

---

#### Auth (`tg-cleaner auth`)

- Prompt for **phone number** (with country code)
- Request OTP via Telegram
- Handle **2FA password** if enabled on the account
- Save session **encrypted locally** — reused on next run, no re-login required
- `tg-cleaner logout` clears the saved session

> **Note:** Requires a Telegram API ID + Hash from [my.telegram.org](https://my.telegram.org). The README must explain how to obtain these and set them via environment variables `TG_API_ID` and `TG_API_HASH`.

---

#### Main TUI (launches after auth)

- Full-screen **paginated scrollable list** of all dialogs (DMs, groups, channels, bots, Saved Messages)
- Fetch in **batches of 50** via `messages.getDialogs` with `offset_id` pagination — never loads everything at once
- Each row displays:
  - **Type icon**: 👤 DM · 👥 Group · 📢 Channel · 🤖 Bot · 🔖 Saved Messages
  - **Chat name**
  - **Last message preview** (truncated to fit terminal width)
  - **Unread count** badge
  - **Mute indicator** 🔇
- **Sticky header**: current filter active + count of selected items + total dialogs loaded
- **Status bar** at the bottom with all keybind hints

---

#### Filtering (real-time, as you type)

Press `/` to open the filter bar. Supported filters:

| Filter | Description |
|---|---|
| Name | Fuzzy match on chat/user name |
| `--type=dm` | Direct messages only |
| `--type=group` | Groups only |
| `--type=channel` | Channels only |
| `--type=bot` | Bots only |
| Keyword | Match against last message text (e.g. `joined Telegram`, `left the group`) |
| `--service` | Service/system messages only (e.g. "X joined Telegram") |
| `--muted` | Muted chats only |
| `--unread` | Unread chats only |
| `--empty` | Chats with no messages exchanged |

---

#### Selection & Bulk Actions

##### Selection Keys

| Key | Action |
|---|---|
| `Space` | Toggle select single chat |
| `A` | Select all currently visible / filtered results |
| `Shift+A` | Select all loaded dialogs across all pages |
| `Escape` | Deselect all |

##### Bulk Action Keys (on selection)

| Key | Action |
|---|---|
| `D` | **Delete** selected chats (with confirmation prompt) |
| `L` | **Leave** selected groups / channels |
| `M` | **Mute** selected chats |
| `B` | **Block** selected users (DMs only) + optionally delete chat |
| `C` | **Clear history** only — wipe messages but keep the chat |
| `R` | **Report** selected chats / users as spam |
| `E` | **Export** selected chat names + IDs to `.txt` or `.json` |

---

#### Individual Chat Actions (`Enter` on a chat)

Opens a detail panel showing:
- Full name, username, Telegram ID, type, member count, last active timestamp

Actions available in detail view:
- Delete · Leave · Mute · Block · Clear History · Report · Copy ID

---

#### Dry Run Mode

- `--dry-run` flag available on **all destructive commands**
- Previews exactly what would be deleted / left / blocked — **zero changes made**
- Outputs a formatted summary table: `Action | Chat Name | Type | Status`

---

#### Cobra Subcommands

| Command | Description |
|---|---|
| `tg-cleaner auth` | Login / re-authenticate |
| `tg-cleaner logout` | Clear saved session |
| `tg-cleaner list` | Non-interactive list to stdout (pipeable). Flags: `--type`, `--filter` |
| `tg-cleaner clean` | Headless bulk clean. Flags: `--filter`, `--type`, `--dry-run`, `--yes` |
| `tg-cleaner stats` | Show counts: total, DMs, groups, channels, bots, muted, unread |
| `tg-cleaner export` | Export full dialog list. Flag: `--format=json\|txt` |
| `tg-cleaner block` | Block a specific user. Flag: `--user=@username` |

---

#### Safety & UX

- All destructive actions require a **`y/N` confirmation prompt** unless `--yes` / `-y` flag is passed
- **Live progress bar** during bulk operations: `Deleting 47 / 200 chats...`
- **Rate limit awareness**: auto-pause and retry when Telegram returns `FLOOD_WAIT_X`
- After every bulk operation, show a **summary report**: succeeded / failed / skipped with reasons
- Never crash silently — all errors displayed inline with clear, friendly messages

---

#### Aesthetics — Hacker Green on Black (throughout)

All colors defined in a central `internal/theme/theme.go` file:

| Token | Hex | Usage |
|---|---|---|
| Primary | `#00FF41` | Banner, selected items, borders, highlights |
| Secondary | `#00A32A` | Dim text, subtitles, inactive rows |
| Background | `#000000` | Pure black everywhere |
| Selected BG | `#00FF41` | Row background when selected |
| Selected FG | `#000000` | Black text on selected green row |
| Border | `#00FF41` | All box-drawing chars `─│┌┐└┘` |

- All **Lip Gloss** styles must be defined in `theme.go` — no hardcoded colors elsewhere
- Icons rendered in color where the terminal supports true color
- Matrix / Mr. Robot / hacker terminal aesthetic — intentional, consistent, unmistakable

---

#### Project Structure

```
tg-cleaner/
├── cmd/
│   ├── root.go          # Cobra root, persistent flags
│   ├── auth.go          # tg-cleaner auth + logout
│   ├── clean.go         # tg-cleaner clean (headless bulk)
│   ├── list.go          # tg-cleaner list (stdout/pipe)
│   ├── stats.go         # tg-cleaner stats
│   ├── export.go        # tg-cleaner export
│   └── block.go         # tg-cleaner block
├── internal/
│   ├── tg/
│   │   ├── client.go    # gotd/td client init, connect
│   │   ├── auth.go      # Phone + OTP + 2FA flow
│   │   ├── session.go   # Encrypted session persistence
│   │   └── dialogs.go   # Paginated dialog fetching
│   ├── actions/
│   │   ├── delete.go    # Delete chat logic
│   │   ├── leave.go     # Leave group/channel logic
│   │   ├── block.go     # Block user logic
│   │   ├── mute.go      # Mute chat logic
│   │   ├── clear.go     # Clear history logic
│   │   └── report.go    # Report spam logic
│   ├── ui/
│   │   ├── model.go     # Root Bubble Tea model
│   │   ├── list.go      # Paginated dialog list view
│   │   ├── detail.go    # Individual chat detail view
│   │   ├── filter.go    # Filter bar component
│   │   └── confirm.go   # Confirmation prompt component
│   └── theme/
│       └── theme.go     # All Lip Gloss styles + color tokens
├── main.go
├── go.mod
└── README.md
```

---

#### README Requirements

The `README.md` must include:

1. **Prerequisites** — Go version, how to get `TG_API_ID` and `TG_API_HASH` from [my.telegram.org](https://my.telegram.org)
2. **Install** — `go install` instructions + build from source
3. **First-time setup** — `tg-cleaner auth` walkthrough
4. **All commands** with flags and examples
5. **Full keybinds reference table** for the TUI
6. **Important notice** — this tool authenticates as a *user account*, not a bot. Use responsibly. Telegram may flag automated bulk actions; use `--dry-run` first.

---

> Built by **XLAB.CODES** · xlab.codes

</details>

---

> Built by **XLAB.CODES** · xlab.codes
