package theme

import (
	"strings"
	"testing"
)

func TestCompactBarContainsBrandAndStats(t *testing.T) {
	out := CompactBar("loaded: 312")
	if !strings.Contains(out, "XLAB CLEANER") {
		t.Errorf("CompactBar missing brand: %q", out)
	}
	if !strings.Contains(out, "loaded: 312") {
		t.Errorf("CompactBar missing stats: %q", out)
	}
}

func TestCompactBarEmptyStats(t *testing.T) {
	out := CompactBar("")
	if !strings.Contains(out, "XLAB CLEANER") {
		t.Errorf("CompactBar missing brand: %q", out)
	}
}

func TestBannerArtNotEmpty(t *testing.T) {
	if strings.TrimSpace(BannerArt) == "" {
		t.Fatal("BannerArt must not be empty")
	}
}
