package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConverterOptions word errors; Rate takes from, rate and to.
type ConverterOptions struct{ Invalid, Rate string }

// Converter turns an amount into another currency; cue Tick.
func Converter(amount *string, rate float64, from, to string, o ConverterOptions) ui.Element {
	c := ui.Current()
	if amount == nil || rate <= 0 || !finite(rate) || from == "" || to == "" {
		panic(fmt.Sprintf("finance: Converter %s to %s needs a positive rate and bound text, got %v", from, to, rate))
	}
	def(&o.Invalid, "Enter a number")
	def(&o.Rate, "1 %s = %s %s")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	field := func() ui.Element {
		return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
	}
	root.Children(func() {
		field().Children(func() {
			in := ui.TextInputBase(amount).Label(from).Style(s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("Converter", "edited")
			})
			ui.Text(from).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.TextColor(s.Palette.TextMuted)).
				Children(func() {
					ui.Icon(icon.Must("arrow-down")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				})
		})
		value, err := strconv.ParseFloat(strings.TrimSpace(*amount), 64)
		converted := value * rate
		field().Children(func() {
			if err != nil || value < 0 || !finite(value) || !finite(converted) {
				ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.Danger))
				ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
				return
			}
			money(converted, to).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.Grow(1), s.MinWidth(0)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		kit.Muted(fmt.Sprintf(o.Rate, from, strconv.FormatFloat(rate, 'f', 4, 64), to)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
	})
	return root
}
