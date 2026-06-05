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

## Prerequisites

- **Go 1.22+**
- A Telegram **API ID** and **API Hash**:
  1. Go to <https://my.telegram.org> and log in with your phone number.
  2. Open **API development tools**.
  3. Create an app (any title/short-name). Copy the **`api_id`** and **`api_hash`**.
  4. Export them in your shell:

     ```bash
     export TG_API_ID=1234567
     export TG_API_HASH=0123456789abcdef0123456789abcdef
     ```

     Add these to your `~/.bashrc` / `~/.zshrc` to persist them.

---

## Install

**From source:**

```bash
git clone <this-repo> tg-cleaner && cd tg-cleaner
go build -o tg-cleaner .
./tg-cleaner --help
```

**With `go install`:**

```bash
go install tg-cleaner@latest   # or your module path
```

> **Clipboard (optional):** the TUI's "copy ID" uses your system clipboard. On
> Linux that needs `xclip`, `xsel`, or `wl-clipboard` installed; without one,
> tg-cleaner just shows the ID in the status bar instead.

---

## Instructions (step by step)

Follow these in order the first time:

1. **Get your API credentials** and export `TG_API_ID` / `TG_API_HASH`
   (see [Prerequisites](#prerequisites)). Without them every command exits with a
   reminder pointing to my.telegram.org.

2. **Build** the binary: `go build -o tg-cleaner .`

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

> Built by **XLAB.CODES** · xlab.codes
