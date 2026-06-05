package theme

// BannerArt is the static XLAB CLEANER wordmark rendered inside the TUI's
// alt-screen (the pterm BigText banner cannot be used there, as the alt-screen
// clears it). Style it with the Banner style at render time.
const BannerArt = "" +
	"██╗  ██╗██╗      █████╗ ██████╗\n" +
	"╚██╗██╔╝██║     ██╔══██╗██╔══██╗\n" +
	" ╚███╔╝ ██║     ███████║██████╔╝\n" +
	" ██╔██╗ ██║     ██╔══██║██╔══██╗\n" +
	"██╔╝ ██╗███████╗██║  ██║██████╔╝\n" +
	"╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═════╝\n" +
	"        C  L  E  A  N  E  R"

// CompactBar renders the slim one-line branded header pinned to the top of
// every non-hub TUI screen. stats is an optional right-hand status fragment
// (e.g. "loaded: 312  ·  DRY-RUN").
func CompactBar(stats string) string {
	brand := Highlight.Render("▒▓█ XLAB CLEANER █▓▒")
	if stats == "" {
		return brand
	}
	return brand + Dim.Render("  ·  "+stats)
}
