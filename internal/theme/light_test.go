package theme

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestLightPalettesRemainReadable(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	os.Unsetenv("NO_COLOR")
	dark := lipgloss.HasDarkBackground()
	t.Cleanup(func() { lipgloss.SetHasDarkBackground(dark) })
	for _, name := range Names() {
		lipgloss.SetHasDarkBackground(true)
		original := New(name)
		lipgloss.SetHasDarkBackground(false)
		light := New(name)
		styles := []lipgloss.Style{light.Primary, light.Muted, light.Correct, light.Error, light.Bonus, light.Secondary, light.LogoI}
		styles = append(styles, light.Spectrum...)
		styles = append(styles, light.LogoShades...)
		for _, style := range styles {
			color, ok := style.GetForeground().(lipgloss.Color)
			if !ok {
				t.Fatalf("%s missing foreground", name)
			}
			value, err := strconv.ParseUint(strings.TrimPrefix(string(color), "#"), 16, 24)
			if err != nil {
				t.Fatal(err)
			}
			foreground := luminance(int(value>>16), int(value>>8&255), int(value&255))
			contrast := (luminance(238, 238, 238) + 0.05) / (foreground + 0.05)
			if contrast < 4.5 {
				t.Fatalf("%s %s has only %.2f contrast on near-white", name, color, contrast)
			}
		}
		if light.Primary.GetForeground() == original.Primary.GetForeground() || light.Muted.GetForeground() == light.Correct.GetForeground() {
			t.Fatal("light palette did not distinguish text states", name)
		}
		lipgloss.SetHasDarkBackground(true)
		if New(name).Primary.GetForeground() != original.Primary.GetForeground() || New(name).LogoShades[0].GetForeground() != original.LogoShades[0].GetForeground() {
			t.Fatal("light adaptation changed the dark palette", name)
		}
	}
}
