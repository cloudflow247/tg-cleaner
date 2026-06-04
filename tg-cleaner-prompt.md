# tg-cleaner — Claude Code Build Prompt
> Telegram Chat Manager CLI · by **XLAB.CODES**

---

## Overview

Build a Telegram Chat Manager CLI tool in Go called **`tg-cleaner`** for the brand **XLAB.CODES**. This tool acts as a **user account** (not a bot) using the Telegram MTProto protocol to manage, filter, bulk delete, leave, block, and clean thousands of chats from the terminal.

---

## Stack

| Layer | Library |
|---|---|
| Telegram MTProto | `gotd/td` |
| TUI framework | `charmbracelet/bubbletea` |
| TUI styling | `charmbracelet/lipgloss` |
| Boot banner / spinners | `pterm` |
| CLI commands | `spf13/cobra` |
| Session storage | Encrypted local file via `go-keyring` or AES file |

---

## Boot Experience

- On every launch, render a full-width ASCII banner: **`XLAB.CODES`** using block/figlet-style characters
- Color: hacker green **`#00FF41`** on pure black **`#000000`**
- Subtitle line beneath banner: `Telegram Chat Manager  •  by xlab.codes` in dim green **`#00A32A`**
- Follow with an animated `connecting...` spinner (pterm) before the TUI loads
- The banner must feel like a hacker terminal — Matrix / Mr. Robot aesthetic throughout

---

## Auth (`tg-cleaner auth`)

- Prompt for **phone number** (with country code)
- Request OTP via Telegram
- Handle **2FA password** if enabled on the account
- Save session **encrypted locally** — reused on next run, no re-login required
- `tg-cleaner logout` clears the saved session

> **Note:** Requires a Telegram API ID + Hash from [my.telegram.org](https://my.telegram.org). The README must explain how to obtain these and set them via environment variables `TG_API_ID` and `TG_API_HASH`.

---

## Main TUI (launches after auth)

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

## Filtering (real-time, as you type)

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

## Selection & Bulk Actions

### Selection Keys

| Key | Action |
|---|---|
| `Space` | Toggle select single chat |
| `A` | Select all currently visible / filtered results |
| `Shift+A` | Select all loaded dialogs across all pages |
| `Escape` | Deselect all |

### Bulk Action Keys (on selection)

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

## Individual Chat Actions (`Enter` on a chat)

Opens a detail panel showing:
- Full name, username, Telegram ID, type, member count, last active timestamp

Actions available in detail view:
- Delete · Leave · Mute · Block · Clear History · Report · Copy ID

---

## Dry Run Mode

- `--dry-run` flag available on **all destructive commands**
- Previews exactly what would be deleted / left / blocked — **zero changes made**
- Outputs a formatted summary table: `Action | Chat Name | Type | Status`

---

## Cobra Subcommands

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

## Safety & UX

- All destructive actions require a **`y/N` confirmation prompt** unless `--yes` / `-y` flag is passed
- **Live progress bar** during bulk operations: `Deleting 47 / 200 chats...`
- **Rate limit awareness**: auto-pause and retry when Telegram returns `FLOOD_WAIT_X`
- After every bulk operation, show a **summary report**: succeeded / failed / skipped with reasons
- Never crash silently — all errors displayed inline with clear, friendly messages

---

## Aesthetics — Hacker Green on Black (throughout)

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

## Project Structure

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

## README Requirements

The `README.md` must include:

1. **Prerequisites** — Go version, how to get `TG_API_ID` and `TG_API_HASH` from [my.telegram.org](https://my.telegram.org)
2. **Install** — `go install` instructions + build from source
3. **First-time setup** — `tg-cleaner auth` walkthrough
4. **All commands** with flags and examples
5. **Full keybinds reference table** for the TUI
6. **Important notice** — this tool authenticates as a *user account*, not a bot. Use responsibly. Telegram may flag automated bulk actions; use `--dry-run` first.

---

> Built by **XLAB.CODES** · xlab.codes
