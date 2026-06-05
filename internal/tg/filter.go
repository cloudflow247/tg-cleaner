package tg

import "strings"

// Filter is a parsed query that powers both the TUI filter bar and the
// --filter/--type flags on headless commands. The zero value matches everything.
type Filter struct {
	Name    string      // fuzzy match on name / last-message text
	Type    *DialogType // nil = any type
	Service bool        // only service/system-message dialogs
	Muted   bool        // only muted
	Unread  bool        // only unread
	Empty   bool        // only chats with no messages exchanged
	Deleted bool        // only deleted-account DMs
}

// ParseFilter parses a filter string. Recognized tokens:
//
//	--type=dm|group|channel|bot   --service   --muted   --unread   --empty   --deleted
//
// Any remaining bare words are joined into a fuzzy name/keyword query.
func ParseFilter(s string) Filter {
	var f Filter
	var words []string
	for _, tok := range strings.Fields(s) {
		switch {
		case strings.HasPrefix(tok, "--type="):
			if t, ok := parseType(strings.TrimPrefix(tok, "--type=")); ok {
				f.Type = &t
			}
		case tok == "--service":
			f.Service = true
		case tok == "--muted":
			f.Muted = true
		case tok == "--unread":
			f.Unread = true
		case tok == "--empty":
			f.Empty = true
		case tok == "--deleted":
			f.Deleted = true
		default:
			words = append(words, tok)
		}
	}
	f.Name = strings.Join(words, " ")
	return f
}

func parseType(s string) (DialogType, bool) {
	switch strings.ToLower(s) {
	case "dm", "user", "private":
		return DM, true
	case "group":
		return Group, true
	case "channel":
		return Channel, true
	case "bot":
		return Bot, true
	case "saved":
		return Saved, true
	}
	return 0, false
}

// Matches reports whether d satisfies every active predicate in f.
func (f Filter) Matches(d Dialog) bool {
	if f.Type != nil && d.Type != *f.Type {
		return false
	}
	if f.Service && !d.IsService {
		return false
	}
	if f.Muted && !d.Muted {
		return false
	}
	if f.Unread && d.Unread == 0 {
		return false
	}
	if f.Empty && !d.Empty {
		return false
	}
	if f.Deleted && !d.Deleted {
		return false
	}
	if f.Name != "" {
		q := strings.ToLower(f.Name)
		name := strings.ToLower(d.Name)
		msg := strings.ToLower(d.LastMessage)
		user := strings.ToLower(d.Username)
		if !strings.Contains(name, q) &&
			!strings.Contains(msg, q) &&
			!strings.Contains(user, q) &&
			!fuzzySubsequence(q, name) {
			return false
		}
	}
	return true
}

// fuzzySubsequence reports whether every rune of needle appears in haystack in
// order (the classic fuzzy-finder match), allowing "jt" to match "john travis".
func fuzzySubsequence(needle, haystack string) bool {
	if needle == "" {
		return true
	}
	nr := []rune(needle)
	i := 0
	for _, hc := range haystack {
		if hc == nr[i] {
			i++
			if i == len(nr) {
				return true
			}
		}
	}
	return false
}
