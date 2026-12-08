package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CategorizeOptions word the card; Icons holds one per category.
type CategorizeOptions struct {
	Title string
	Icons []string
}

// Categorize picks a transaction's category from chips; cue Select.
func Categorize(transaction Transaction, categories []string, selected *int, currency string, o CategorizeOptions) ui.Element {
	c := ui.Current()
	if transaction.Merchant == "" || len(categories) == 0 || selected == nil || *selected < -1 || *selected >= len(categories) || currency == "" {
		panic("finance: Categorize needs a merchant, categories, a selection and a currency")
	}
	if len(o.Icons) != 0 && len(o.Icons) != len(categories) {
		panic(fmt.Sprintf("finance: Categorize %q needs one icon per category", transaction.Merchant))
	}
	for i, name := range categories {
		if name == "" || slices.Index(categories, name) != i {
			panic(fmt.Sprintf("finance: Categorize %q category %q must be unique and not empty", transaction.Merchant, name))
		}
	}
	def(&o.Title, "Category")
	t := ui.Untrack(c.Theme)
	// 选中哪一类归宿主：镜成信号后，卡头那一行与每个 chip 的勾选都读它，
	// 点一下就地换，不必整张卡重装配。
	sel := ptrInt(selected)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// 卡头显示「分好之后的类」：没选时沿用交易自带的，选了跟着信号换。
			ui.Dynamic(func() {
				row := transaction
				if i := sel.Get(); i >= 0 {
					row.Category = categories[i]
				}
				txRow(row, currency)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
			chips := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)))
			chips.Children(func() {
				for i, name := range categories {
					on := func() bool { return sel.Get() == i }
					b := kit.Press(ui.ButtonBase().Label(name).Style(s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(on)).Key(name)
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
					kit.Stagger(chips, b, i).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3))).Children(func() {
							// 勾选的 chip 换成对勾：图标由选择决定，读信号重挑。
							ui.Icon(func() *ui.SVG {
								glyph := "tag"
								if len(o.Icons) > 0 {
									glyph = o.Icons[i]
								}
								if on() {
									glyph = "check"
								}
								return icon.Must(glyph)
							}).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
							ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(44)))
						})
					})
					b.OnClick(func() {
						if sel.Peek() == i {
							return
						}
						sel.Set(i)
						sound.Play(sound.Select)
						kit.Log("Categorize", "selected", "index", i)
					})
				}
			})
		})
	})
	return root
}
