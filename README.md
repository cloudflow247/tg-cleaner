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
```
Output columns: `TYPE  ID  NAME  LAST-MESSAGE-PREVIEW` (tab-separated).

### `stats`

```bash
tg-cleaner stats
```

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
| `--action` | `delete` \| `leave` \| `mute` \| `block` \| `clear` \| `report` (default `delete`) |
| `--dry-run` | Preview only |
| `--yes` / `-y` | Skip the confirmation prompt |

After running, a summary table prints: `Action | Chat Name | Type | Status`.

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
| `a` | Select all currently filtered |
| `A` / `Ctrl+A` | Select all loaded dialogs |
| `Esc` | Deselect all |
| `/` | Open filter bar (live) |
| `Enter` | Open chat detail panel |
| `D` | **Delete** selected |
| `L` | **Leave** selected groups/channels |
| `M` | **Mute** selected |
| `B` | **Block** selected users (DMs) |
| `C` | **Clear history** of selected |
| `R` | **Report** selected as spam |
| `E` | **Export** selected to `tg-cleaner-export.json` |
| `q` / `Ctrl+C` | Quit |

In the **detail** panel: `D L M B C R` act on that one chat, `y` shows its ID,
`Esc` returns to the list. In a **confirmation** prompt: `y` to proceed, `n` /
`Esc` to cancel.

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
