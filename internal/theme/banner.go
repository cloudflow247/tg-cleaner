package theme

import (
	"fmt"

	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
)

// Green / dim-green pterm colors matching the theme tokens.
var (
	pGreen = pterm.NewRGB(0, 255, 65)  // #00FF41
	pDim   = pterm.NewRGB(0, 163, 42)  // #00A32A
)

// PrintBanner renders the full-width XLAB.CODES wordmark in hacker green on
// black, followed by the dim-green subtitle. Falls back to a plain styled
// string if the terminal can't render big text.
func PrintBanner() {
	letters := putils.LettersFromStringWithRGB("XLAB.CODES", pGreen)
	if err := pterm.DefaultBigText.WithLetters(letters).Render(); err != nil {
		pterm.Println(pGreen.Sprint("XLAB.CODES"))
	}
	pterm.Println(pDim.Sprint("Telegram Chat Manager  •  by xlab.codes"))
	pterm.Println()
}

// Connecting runs fn while showing an animated spinner. On success the spinner
// resolves green; on error it resolves red and the error is returned unchanged.
func Connecting(message string, fn func() error) error {
	spinner, _ := pterm.DefaultSpinner.
		WithStyle(pterm.NewStyle(pterm.FgGreen)).
		Start(message)
	if err := fn(); err != nil {
		spinner.Fail(fmt.Sprintf("%s — %v", message, err))
		return err
	}
	spinner.Success(message)
	return nil
}
