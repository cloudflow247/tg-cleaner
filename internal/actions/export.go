package actions

import (
	"encoding/json"
	"fmt"
	"strings"

	tgc "tg-cleaner/internal/tg"
)

// exportRow is the serialized shape of a dialog in JSON exports.
type exportRow struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
	Unread   int    `json:"unread"`
	Muted    bool   `json:"muted"`
	Members  int    `json:"members,omitempty"`
}

// ExportDialogs renders dialogs as JSON or tab-separated text.
func ExportDialogs(ds []tgc.Dialog, format string) (string, error) {
	switch strings.ToLower(format) {
	case "", "txt", "text":
		var b strings.Builder
		for _, d := range ds {
			user := d.Username
			if user != "" {
				user = "@" + user
			}
			fmt.Fprintf(&b, "%d\t%s\t%s\t%s\n", d.ID, d.Type, d.Name, user)
		}
		return b.String(), nil
	case "json":
		rows := make([]exportRow, 0, len(ds))
		for _, d := range ds {
			rows = append(rows, exportRow{
				ID:       d.ID,
				Type:     d.Type.String(),
				Name:     d.Name,
				Username: d.Username,
				Unread:   d.Unread,
				Muted:    d.Muted,
				Members:  d.Members,
			})
		}
		out, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return "", err
		}
		return string(out), nil
	default:
		return "", fmt.Errorf("unknown export format %q (use json or txt)", format)
	}
}
