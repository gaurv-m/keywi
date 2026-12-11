package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func lightPalette(p Palette) Palette {
	p.Primary = onLight(p.Primary, 5.5)
	p.Muted = p.Muted.Foreground(lipgloss.Color("#58655C"))
	p.Correct = p.Correct.Foreground(lipgloss.Color("#202A24"))
	p.Error = onLight(p.Error, 5.5)
	p.Bonus = onLight(p.Bonus, 5.5)
	p.Secondary = onLight(p.Secondary, 5.5)
	p.LogoI = onLight(p.LogoI, 5.5)
	p.Spectrum = lightShades(p.Spectrum)
	p.LogoShades = lightShades(p.LogoShades)
	return p
}

func lightShades(shades []lipgloss.Style) []lipgloss.Style {
	if len(shades) == 0 {
		return nil
	}
	result := make([]lipgloss.Style, len(shades))
	for i, shade := range shades {
		result[i] = onLight(shade, 5.5+float64(i%4)*0.5)
	}
	return result
}

// Keep each hue while giving it contrast against a light terminal.
func onLight(style lipgloss.Style, contrast float64) lipgloss.Style {
	color, ok := style.GetForeground().(lipgloss.Color)
	if !ok {
		return style
	}
	value, err := strconv.ParseUint(strings.TrimPrefix(string(color), "#"), 16, 24)
	if err != nil {
		return style
	}
	r, g, b := int(value>>16), int(value>>8&255), int(value&255)
	for 1.05/(luminance(r, g, b)+0.05) < contrast {
		r, g, b = r*94/100, g*94/100, b*94/100
	}
	return style.Foreground(lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", r, g, b)))
}

func luminance(r, g, b int) float64 {
	linear := func(v int) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
