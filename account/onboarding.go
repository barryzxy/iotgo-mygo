package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one getting-started task; Detail is optional.
type Step struct {
	ID, Title, Detail string
	Done              bool
}

// OnboardingOptions word the card; Count takes done and total.
type OnboardingOptions struct{ Title, Count, Finished string }

// Onboarding is a getting-started checklist; cue Toggle.
func Onboarding(steps *[]Step, o OnboardingOptions) ui.Element {
	c := ui.Current()
	if steps == nil || len(*steps) == 0 {
		panic("account: Onboarding needs steps")
	}
	ids := make([]string, len(*steps))
	done := 0
	for i, s := range *steps {
		if s.Title == "" {
			panic(fmt.Sprintf("account: Onboarding %q needs a title", s.ID))
		}
		ids[i] = s.ID
		if s.Done {
			done++
		}
	}
	unique("Onboarding", ids)
	def(&o.Title, "Get started")
	def(&o.Count, "%d of %d done")
	def(&o.Finished, "You're all set")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Padding(t.Space(4), t.Space(4), t.Space(2), t.Space(4))).Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				done := 0
				for _, st := range *steps {
					if st.Done {
						done++
					}
				}
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
					tile("rocket", style.Palette.Accent, t.Space(10))
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
						ui.Text(o.Title).Style(style.FontSize(t.Rem(1.02)), style.FontWeight(style.Bold), style.Width(style.Fill))
						kit.Numeric(fmt.Sprintf(o.Count, done, len(*steps))).Style(style.FontSize(t.Rem(0.78)), style.TextColor(style.Palette.TextMuted))
					})
				})
				ink := style.Palette.Accent
				if done == len(*steps) {
					ink = style.Palette.Success
				}
				meter(float32(done)/float32(len(*steps)), ink)
				if done == len(*steps) {
					note("party-popper", o.Finished, style.Palette.Success).Key("finished")
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				for i, s := range *steps {
					b := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(s.Done)).Key(s.ID)
					bHot := wireHover(b)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
					kit.Stagger(list, b, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Start)).Children(func() {
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							tick(s.Done, bHot.Get())
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								title := ui.Text(s.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill))
								// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
								title.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.TextMuted, unit(s.Done)) }, ui.Snappy).Get))
								if s.Done {
									title.Style(style.Strikethrough(true))
								}
								if s.Detail != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.75)), style.Wrap(true), style.Width(style.Fill))
								}
							})
						})
					})
					// TODO(mygo 1.0): this handler changes (*steps)[i].Done, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						id := s.ID
						for j := range *steps {
							if (*steps)[j].ID == id {
								(*steps)[j].Done = !(*steps)[j].Done
								break
							}
						}
						bumpList(gen)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Onboarding", "toggled", "id", id)
					})
				}
			})
		})
	})
	return root
}
