package files

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSort selects the file list ordering.
type FileSort uint8

// File list orders.
const (
	SortName FileSort = iota
	SortSize
	SortDate
)

// FileListOptions name the columns and word dates.
type FileListOptions struct {
	Name, Size, Date string
	FormatDate       func(t time.Time) string
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
var rowSlide = ui.ElementTransition{Animation: &ui.Snappy, Position: true}

// FileList shows file rows that sort by column; cue Select.
func FileList(label string, list []FileItem, selected *int, sort *FileSort, o FileListOptions) ui.Element {
	c := ui.Current()
	validFiles("FileList", label, list)
	unique("FileList", label, list)
	if selected == nil || sort == nil || *selected < -1 || *selected >= len(list) || *sort > SortDate {
		panic(fmt.Sprintf("files: FileList %q needs a selection or -1 and a known sort", label))
	}
	def(&o.Name, "Name")
	def(&o.Size, "Size")
	def(&o.Date, "Modified")
	if o.FormatDate == nil {
		o.FormatDate = shortDate
	}
	t := c.Theme()
	ordered := make([]int, len(list))
	for i := range ordered {
		ordered[i] = i
	}
	slices.SortStableFunc(ordered, func(a, b int) int {
		fa, fb := list[a], list[b]
		if fa.Dir != fb.Dir {
			return cmp.Compare(unit(fb.Dir), unit(fa.Dir))
		}
		switch *sort {
		case SortSize:
			return cmp.Compare(fa.Size, fb.Size)
		case SortDate:
			return fa.Modified.Compare(fb.Modified)
		}
		return cmp.Compare(fa.Name, fb.Name)
	})
	sizeW, dateW := t.Space(18), t.Space(26)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, h := range []struct {
				name  string
				sort  FileSort
				width float32
			}{{o.Name, SortName, 0}, {o.Size, SortSize, sizeW}, {o.Date, SortDate, dateW}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(h.sort)
				on := *sort == h.sort
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(h.name).Style(s.Padding(t.Space(0.5), t.Space(1)), s.Radius(t.Radius)).Checked(on))
				if h.width > 0 {
					// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					b.Style(s.Width(h.width)).Style(s.Shrink(0))
				} else {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
					b.Style(s.Grow(1)).Style(s.MinWidth(0)).Style(s.Padding(t.Space(0.5), t.Space(1), t.Space(0.5), t.Space(10)))
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on || b.Hovered())) }, ui.Snappy).Get))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(h.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
						arrow := ui.Icon(icon.Must("arrow-down")).Style(s.Width(12), s.Height(12))
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						arrow.Style(ui.LiveOpacity(arrow.AnimateTo("on", unit(on), ui.Snappy)))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*sort = h.sort
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileList", "sorted", "sort", int(*sort))
					}
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for k, i := range ordered {
				f := list[i]
				c.Key(fileKey(f))
				on := i == *selected
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Transition(rowSlide)
				kit.Stagger(root, row, k)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on))
				}, ui.Snappy).Get))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						name := ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if on {
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							name.Style(s.FontWeight(s.Bold))
						}
						// TODO(mygo 1.0): .Width(sizeW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						size := ui.Box().Style(s.Width(sizeW), s.NoShrink(true))
						size.Children(func() {
							if f.Dir {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted("—").Style(s.FontSize(t.Rem(0.8)))
							} else {
								sizeText(f.Size)
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(dateW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.8)), s.Width(dateW), s.NoShrink(true), s.SingleLine(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				row.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileList", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
