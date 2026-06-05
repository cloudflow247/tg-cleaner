package tg

import (
	"context"
	"fmt"
	"time"

	"github.com/gotd/td/tg"
)

// DialogType classifies a dialog for icons and filtering.
type DialogType int

const (
	DM DialogType = iota
	Group
	Channel
	Bot
	Saved
)

// Icon returns the colored-terminal glyph for the type.
func (t DialogType) Icon() string {
	switch t {
	case DM:
		return "👤"
	case Group:
		return "👥"
	case Channel:
		return "📢"
	case Bot:
		return "🤖"
	case Saved:
		return "🔖"
	default:
		return "•"
	}
}

func (t DialogType) String() string {
	switch t {
	case DM:
		return "DM"
	case Group:
		return "Group"
	case Channel:
		return "Channel"
	case Bot:
		return "Bot"
	case Saved:
		return "Saved"
	default:
		return "Unknown"
	}
}

// Short returns the compact lower-case tag used in the cockpit TYPE column and
// CLI tables: dm, grp, ch, bot, saved.
func (t DialogType) Short() string {
	switch t {
	case DM:
		return "dm"
	case Group:
		return "grp"
	case Channel:
		return "ch"
	case Bot:
		return "bot"
	case Saved:
		return "saved"
	default:
		return "?"
	}
}

// Dialog is tg-cleaner's flat, gotd-decoupled view of a Telegram dialog. The UI
// and actions consume this; only this package maps it from raw MTProto types.
type Dialog struct {
	ID          int64
	Peer        tg.InputPeerClass // retained so actions can address the dialog
	Type        DialogType
	Name        string
	Username    string
	LastMessage string
	Unread      int
	Members     int
	Muted       bool
	Deleted     bool // user account has been deleted ("Deleted Account")
	IsService   bool // last message is a service/system message
	Empty       bool // no messages exchanged
}

// Self returns the logged-in account's user ID (used to flag Saved Messages).
func Self(ctx context.Context, api *tg.Client) (int64, error) {
	res, err := api.UsersGetUsers(ctx, []tg.InputUserClass{&tg.InputUserSelf{}})
	if err != nil {
		return 0, fmt.Errorf("get self: %w", err)
	}
	for _, u := range res {
		if user, ok := u.(*tg.User); ok {
			return user.ID, nil
		}
	}
	return 0, fmt.Errorf("could not determine self user")
}

// batchSize is how many dialogs each MessagesGetDialogs call requests.
const batchSize = 50

// Pager fetches dialogs lazily, one batch of 50 at a time, tracking the
// offset_date/offset_id/offset_peer cursor between calls. It is not safe for
// concurrent use: callers must serialize Next (the TUI runs one load at a time).
type Pager struct {
	selfID     int64
	offsetDate int
	offsetID   int
	offsetPeer tg.InputPeerClass
	done       bool
}

// NewPager creates a pager positioned at the start of the dialog list.
func NewPager(selfID int64) *Pager {
	return &Pager{selfID: selfID, offsetPeer: &tg.InputPeerEmpty{}}
}

// Done reports whether the pager has exhausted the dialog list.
func (p *Pager) Done() bool { return p.done }

// Next fetches the next batch of dialogs and advances the cursor. It returns an
// empty slice once exhausted; check Done to stop looping.
func (p *Pager) Next(ctx context.Context, api *tg.Client) ([]Dialog, error) {
	if p.done {
		return nil, nil
	}
	resp, err := api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		OffsetDate: p.offsetDate,
		OffsetID:   p.offsetID,
		OffsetPeer: p.offsetPeer,
		Limit:      batchSize,
	})
	if err != nil {
		return nil, fmt.Errorf("get dialogs: %w", err)
	}

	dialogs, messages, users, chats, full := unpack(resp)
	if len(dialogs) == 0 {
		p.done = true
		return nil, nil
	}

	userByID := indexUsers(users)
	chatByID := indexChats(chats)
	msgByKey := indexMessages(messages)

	now := time.Now().Unix()
	out := make([]Dialog, 0, len(dialogs))
	for _, dc := range dialogs {
		d, ok := dc.(*tg.Dialog)
		if !ok { // skip folder pseudo-dialogs
			continue
		}
		out = append(out, buildDialog(d, userByID, chatByID, msgByKey, p.selfID, now))
	}

	if full {
		// Non-sliced response means the whole list fit in one batch.
		p.done = true
		return out, nil
	}

	// Advance the offset to the oldest dialog in this batch.
	last := dialogs[len(dialogs)-1]
	ld, ok := last.(*tg.Dialog)
	if !ok {
		p.done = true
		return out, nil
	}
	prevID, prevDate := p.offsetID, p.offsetDate
	p.offsetID = ld.TopMessage
	p.offsetPeer = inputPeerFor(ld.Peer, userByID, chatByID)
	if m, ok := msgByKey[msgKey(ld.Peer, ld.TopMessage)]; ok {
		p.offsetDate = messageDate(m)
	}
	// Guard against a non-advancing cursor (e.g. pinned-dialog edge cases) that
	// would otherwise loop forever.
	if p.offsetID == prevID && p.offsetDate == prevDate {
		p.done = true
	}
	return out, nil
}

// FetchAll drains a Pager and returns every dialog. Used by the headless
// commands; the TUI uses the Pager directly for lazy loading.
func FetchAll(ctx context.Context, api *tg.Client, self int64) ([]Dialog, error) {
	p := NewPager(self)
	var all []Dialog
	for !p.Done() {
		page, err := p.Next(ctx, api)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
	}
	return all, nil
}

// unpack normalizes the three possible MessagesDialogs response shapes. The
// bool reports whether this is the final page (full, non-sliced response).
func unpack(resp tg.MessagesDialogsClass) (dialogs []tg.DialogClass, msgs []tg.MessageClass, users []tg.UserClass, chats []tg.ChatClass, done bool) {
	switch r := resp.(type) {
	case *tg.MessagesDialogs:
		return r.Dialogs, r.Messages, r.Users, r.Chats, true
	case *tg.MessagesDialogsSlice:
		return r.Dialogs, r.Messages, r.Users, r.Chats, false
	default: // MessagesDialogsNotModified or unknown
		return nil, nil, nil, nil, true
	}
}

func indexUsers(users []tg.UserClass) map[int64]*tg.User {
	m := make(map[int64]*tg.User, len(users))
	for _, u := range users {
		if user, ok := u.(*tg.User); ok {
			m[user.ID] = user
		}
	}
	return m
}

func indexChats(chats []tg.ChatClass) map[int64]tg.ChatClass {
	m := make(map[int64]tg.ChatClass, len(chats))
	for _, c := range chats {
		switch v := c.(type) {
		case *tg.Chat:
			m[v.ID] = v
		case *tg.ChatForbidden:
			m[v.ID] = v
		case *tg.Channel:
			m[v.ID] = v
		case *tg.ChannelForbidden:
			m[v.ID] = v
		}
	}
	return m
}

func indexMessages(msgs []tg.MessageClass) map[string]tg.MessageClass {
	m := make(map[string]tg.MessageClass, len(msgs))
	for _, msg := range msgs {
		peer := messagePeer(msg)
		id := messageID(msg)
		if peer != nil {
			m[msgKey(peer, id)] = msg
		}
	}
	return m
}

func buildDialog(d *tg.Dialog, users map[int64]*tg.User, chats map[int64]tg.ChatClass, msgs map[string]tg.MessageClass, selfID, now int64) Dialog {
	res := Dialog{
		Unread: d.UnreadCount,
		Muted:  isMuted(d.NotifySettings, now),
		Peer:   inputPeerFor(d.Peer, users, chats),
	}

	switch p := d.Peer.(type) {
	case *tg.PeerUser:
		res.ID = p.UserID
		if u := users[p.UserID]; u != nil {
			res.Name = userName(u)
			res.Username, _ = u.GetUsername()
			switch {
			case u.ID == selfID || u.Self:
				res.Type = Saved
				res.Name = "Saved Messages"
			case u.Bot:
				res.Type = Bot
			default:
				res.Type = DM
			}
			res.Deleted = u.Deleted
			if u.Deleted && res.Type == DM {
				res.Name = "Deleted Account"
			}
		} else {
			res.Type = DM
			res.Name = fmt.Sprintf("User %d", p.UserID)
		}
	case *tg.PeerChat:
		res.ID = p.ChatID
		res.Type = Group
		if c := chats[p.ChatID]; c != nil {
			res.Name, res.Members = chatInfo(c)
		} else {
			res.Name = fmt.Sprintf("Group %d", p.ChatID)
		}
	case *tg.PeerChannel:
		res.ID = p.ChannelID
		if ch, ok := chats[p.ChannelID].(*tg.Channel); ok {
			res.Name = ch.Title
			res.Username, _ = ch.GetUsername()
			res.Members, _ = ch.GetParticipantsCount()
			if ch.Megagroup || ch.Gigagroup {
				res.Type = Group
			} else {
				res.Type = Channel
			}
		} else {
			res.Type = Channel
			res.Name = fmt.Sprintf("Channel %d", p.ChannelID)
		}
	}

	if msg, ok := msgs[msgKey(d.Peer, d.TopMessage)]; ok {
		res.LastMessage, res.IsService = messageText(msg)
	}
	res.Empty = d.TopMessage == 0 && res.LastMessage == ""
	return res
}

func isMuted(s tg.PeerNotifySettings, now int64) bool {
	until, ok := s.GetMuteUntil()
	return ok && int64(until) > now
}

func userName(u *tg.User) string {
	name := u.FirstName
	if u.LastName != "" {
		name += " " + u.LastName
	}
	if name == "" {
		if un, ok := u.GetUsername(); ok {
			return "@" + un
		}
		return fmt.Sprintf("User %d", u.ID)
	}
	return name
}

func chatInfo(c tg.ChatClass) (name string, members int) {
	switch v := c.(type) {
	case *tg.Chat:
		return v.Title, v.ParticipantsCount
	case *tg.ChatForbidden:
		return v.Title, 0
	case *tg.Channel:
		n, _ := v.GetParticipantsCount()
		return v.Title, n
	case *tg.ChannelForbidden:
		return v.Title, 0
	}
	return "", 0
}

// messageText returns a display string and whether the message is a service
// (system) event such as "X joined Telegram".
func messageText(m tg.MessageClass) (string, bool) {
	switch v := m.(type) {
	case *tg.Message:
		if v.Message != "" {
			return v.Message, false
		}
		if _, ok := v.GetMedia(); ok {
			return "[media]", false
		}
		return "", false
	case *tg.MessageService:
		return serviceText(v.Action), true
	}
	return "", false
}

// serviceText maps common service actions to friendly labels, falling back to
// the raw schema type name for anything unmapped.
func serviceText(a tg.MessageActionClass) string {
	switch a.(type) {
	case *tg.MessageActionContactSignUp:
		return "joined Telegram"
	case *tg.MessageActionChatAddUser:
		return "joined the group"
	case *tg.MessageActionChatDeleteUser:
		return "left the group"
	case *tg.MessageActionChatJoinedByLink:
		return "joined via invite link"
	case *tg.MessageActionChatCreate:
		return "created the group"
	case *tg.MessageActionChannelCreate:
		return "created the channel"
	case *tg.MessageActionPinMessage:
		return "pinned a message"
	case *tg.MessageActionHistoryClear:
		return "cleared the history"
	case *tg.MessageActionChatEditTitle:
		return "changed the title"
	case *tg.MessageActionChatEditPhoto:
		return "changed the photo"
	case *tg.MessageActionPhoneCall:
		return "phone call"
	default:
		return a.TypeName()
	}
}

// --- peer / message helpers --------------------------------------------------

func inputPeerFor(p tg.PeerClass, users map[int64]*tg.User, chats map[int64]tg.ChatClass) tg.InputPeerClass {
	switch v := p.(type) {
	case *tg.PeerUser:
		if u := users[v.UserID]; u != nil {
			ah, _ := u.GetAccessHash()
			return &tg.InputPeerUser{UserID: u.ID, AccessHash: ah}
		}
		return &tg.InputPeerUser{UserID: v.UserID}
	case *tg.PeerChat:
		return &tg.InputPeerChat{ChatID: v.ChatID}
	case *tg.PeerChannel:
		if ch, ok := chats[v.ChannelID].(*tg.Channel); ok {
			ah, _ := ch.GetAccessHash()
			return &tg.InputPeerChannel{ChannelID: ch.ID, AccessHash: ah}
		}
		return &tg.InputPeerChannel{ChannelID: v.ChannelID}
	}
	return &tg.InputPeerEmpty{}
}

func msgKey(p tg.PeerClass, id int) string {
	return fmt.Sprintf("%d:%d", peerID(p), id)
}

func peerID(p tg.PeerClass) int64 {
	switch v := p.(type) {
	case *tg.PeerUser:
		return v.UserID
	case *tg.PeerChat:
		return v.ChatID
	case *tg.PeerChannel:
		return v.ChannelID
	}
	return 0
}

func messagePeer(m tg.MessageClass) tg.PeerClass {
	switch v := m.(type) {
	case *tg.Message:
		return v.PeerID
	case *tg.MessageService:
		return v.PeerID
	}
	return nil
}

func messageID(m tg.MessageClass) int {
	switch v := m.(type) {
	case *tg.Message:
		return v.ID
	case *tg.MessageService:
		return v.ID
	}
	return 0
}

func messageDate(m tg.MessageClass) int {
	switch v := m.(type) {
	case *tg.Message:
		return v.Date
	case *tg.MessageService:
		return v.Date
	}
	return 0
}
