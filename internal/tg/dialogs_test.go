package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestDialogTypeIconAndString(t *testing.T) {
	cases := []struct {
		dt   DialogType
		icon string
		str  string
	}{
		{DM, "👤", "DM"},
		{Group, "👥", "Group"},
		{Channel, "📢", "Channel"},
		{Bot, "🤖", "Bot"},
		{Saved, "🔖", "Saved"},
	}
	for _, c := range cases {
		if got := c.dt.Icon(); got != c.icon {
			t.Errorf("%v.Icon() = %q, want %q", c.dt, got, c.icon)
		}
		if got := c.dt.String(); got != c.str {
			t.Errorf("%v.String() = %q, want %q", c.dt, got, c.str)
		}
	}
}

func TestNewPagerStartsAtBeginning(t *testing.T) {
	p := NewPager(42)
	if p.Done() {
		t.Fatal("a fresh pager must not be done")
	}
	if p.selfID != 42 {
		t.Fatalf("selfID = %d, want 42", p.selfID)
	}
	if _, ok := p.offsetPeer.(*tg.InputPeerEmpty); !ok {
		t.Fatalf("offsetPeer = %T, want *tg.InputPeerEmpty", p.offsetPeer)
	}
	if p.offsetID != 0 || p.offsetDate != 0 {
		t.Fatalf("offsets not zero: id=%d date=%d", p.offsetID, p.offsetDate)
	}
}

func TestPagerNextWhenDoneReturnsEmpty(t *testing.T) {
	p := NewPager(1)
	p.done = true
	page, err := p.Next(nil, nil) // must not touch the network when done
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page != nil {
		t.Fatalf("expected nil page, got %v", page)
	}
}
