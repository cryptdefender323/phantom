package console


import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/cryptdefender3232/phantom/client/theme"
)

type TextStyle = lipgloss.Style

var (
	StyleNormal    = lipgloss.NewStyle()
	StyleBold      = lipgloss.NewStyle().Bold(true)
	StyleUnderline = lipgloss.NewStyle().Underline(true)

	StylePrimary   = lipgloss.NewStyle()
	StyleSecondary = lipgloss.NewStyle()
	StyleDefault   = lipgloss.NewStyle()
	StyleSuccess   = lipgloss.NewStyle()
	StyleWarning   = lipgloss.NewStyle()
	StyleDanger    = lipgloss.NewStyle()

	StyleBoldPrimary   = lipgloss.NewStyle()
	StyleBoldSecondary = lipgloss.NewStyle()
	StyleBoldDefault   = lipgloss.NewStyle()
	StyleBoldSuccess   = lipgloss.NewStyle()
	StyleBoldWarning   = lipgloss.NewStyle()
	StyleBoldDanger    = lipgloss.NewStyle()

	StyleBlack  = lipgloss.NewStyle()
	StyleRed    = lipgloss.NewStyle()
	StyleGreen  = lipgloss.NewStyle()
	StyleOrange = lipgloss.NewStyle()
	StyleBlue   = lipgloss.NewStyle()
	StylePurple = lipgloss.NewStyle()
	StyleCyan   = lipgloss.NewStyle()
	StyleGray   = lipgloss.NewStyle()

	StyleBoldBlack  = lipgloss.NewStyle()
	StyleBoldRed    = lipgloss.NewStyle()
	StyleBoldGreen  = lipgloss.NewStyle()
	StyleBoldOrange = lipgloss.NewStyle()
	StyleBoldBlue   = lipgloss.NewStyle()
	StyleBoldPurple = lipgloss.NewStyle()
	StyleBoldCyan   = lipgloss.NewStyle()
	StyleBoldGray   = lipgloss.NewStyle()
)

var (
	Info    string
	Warn    string
	Debug   string
	Woot    string
	Success string
)

func init() {
	ApplyTheme(theme.Current())
}

func ApplyTheme(t theme.Theme) {
	palette := func(p theme.Palette) color.Color {
		if p.Default != "" {
			return lipgloss.Color(p.Default)
		}
		return lipgloss.Color("#ffffff")
	}
	paletteMod := func(p theme.Palette, mod int) color.Color {
		if mod != 0 {
			if v, ok := p.Mods[mod]; ok && v != "" {
				return lipgloss.Color(v)
			}
		}
		return palette(p)
	}

	StylePrimary = lipgloss.NewStyle().Foreground(palette(t.Primary))
	StyleSecondary = lipgloss.NewStyle().Foreground(palette(t.Secondary))
	StyleDefault = lipgloss.NewStyle().Foreground(palette(t.Default))
	StyleSuccess = lipgloss.NewStyle().Foreground(palette(t.Success))
	StyleWarning = lipgloss.NewStyle().Foreground(palette(t.Warning))
	StyleDanger = lipgloss.NewStyle().Foreground(palette(t.Danger))

	StyleBoldPrimary = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Primary))
	StyleBoldSecondary = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Secondary))
	StyleBoldDefault = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Default))
	StyleBoldSuccess = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Success))
	StyleBoldWarning = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Warning))
	StyleBoldDanger = lipgloss.NewStyle().Bold(true).Foreground(palette(t.Danger))

	StyleBlack = lipgloss.NewStyle().Foreground(paletteMod(t.Default, 50))
	StyleGray = lipgloss.NewStyle().Foreground(paletteMod(t.Default, 900))

	StyleBlue = StylePrimary
	StyleCyan = lipgloss.NewStyle().Foreground(paletteMod(t.Primary, 500))
	StylePurple = StyleSecondary

	StyleGreen = StyleSuccess
	StyleOrange = StyleWarning
	StyleRed = StyleDanger

	StyleBoldBlack = lipgloss.NewStyle().Bold(true).Foreground(paletteMod(t.Default, 50))
	StyleBoldGray = lipgloss.NewStyle().Bold(true).Foreground(paletteMod(t.Default, 900))

	StyleBoldBlue = StyleBoldPrimary
	StyleBoldCyan = lipgloss.NewStyle().Bold(true).Foreground(paletteMod(t.Primary, 500))
	StyleBoldPurple = StyleBoldSecondary

	StyleBoldGreen = StyleBoldSuccess
	StyleBoldOrange = StyleBoldWarning
	StyleBoldRed = StyleBoldDanger

	Info = StyleBoldCyan.Render("[*] ")
	Warn = StyleBoldDanger.Render("[!] ")
	Debug = StyleBoldSecondary.Render("[-] ")
	Woot = StyleBoldSuccess.Render("[$] ")
	Success = StyleBoldSuccess.Render("[+] ")
}
