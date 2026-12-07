package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginatedOptions tune a Paginated.
type PaginatedOptions struct {
	// Size is rows per page; zero gives 10.
	Size int
	// Of takes the page and the page count.
	Prev, Next, Of string
}

// Paginated pages a table from 0; pages cross-fade.
func Paginated(label string, cols []Column, n int, cell func(row, col int), page *int, o PaginatedOptions) ui.Element {
	c := ui.Current()
	columns("Paginated", label, cols)
	if n < 0 || cell == nil || page == nil || o.Size < 0 {
		panic(fmt.Sprintf("data: Paginated %q needs a row count, cells, a page and a size", label))
	}
	if o.Size == 0 {
		o.Size = 10
	}
	pages := max(1, (n+o.Size-1)/o.Size)
	if !valid(*page, pages) {
		panic(fmt.Sprintf("data: Paginated %q page %d is not among %d", label, *page, pages))
	}
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	def(&o.Of, "Page %d of %d")
	t := c.Theme()
	root := frame(label)
	shown := *page
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		head(root, "Paginated", cols, nil, nil)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(shown)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Column().Style(s.Width(s.Fill)).Transition(fade).Children(func() {
			for i := shown * o.Size; i < min(n, (shown+1)*o.Size); i++ {
				c.Key(i)
				line(hovered(false), cols, nil, func(col int) { cell(i, col) })
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.End), s.Padding(theme.InsetBar.Pad()), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			kit.Numeric(fmt.Sprintf(o.Of, shown+1, pages)).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, step := range []struct {
				name, glyph string
				to          int
			}{{o.Prev, "chevron-left", shown - 1}, {o.Next, "chevron-right", shown + 1}} {
				c.Key(i)
				b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).
					Disabled(!valid(step.to, pages))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					ui.Icon(icon.Must(step.glyph)).Size(theme.IconSizePx, theme.IconSizePx)
				})
				// TODO(mygo 1.0): this handler changes *page, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*page = step.to
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Paginated", "page", "index", step.to)
				})
			}
		})
	})
}
