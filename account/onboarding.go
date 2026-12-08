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
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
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
				meter(func() float32 { return float32(done) / float32(len(*steps)) }, ink)
				if done == len(*steps) {
					note("party-popper", o.Finished, style.Palette.Success).Key("finished")
				}
			})
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				for i, s := range *steps {
					b := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(s.Done)).Key(s.ID)
					bHot := wireHover(b)
					b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
					kit.Stagger(list, b, i).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Start)).Children(func() {
							tick(func() bool { return s.Done }, bHot)
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
								title := ui.Text(s.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill))
								title.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(t.TextMuted, unit(s.Done)) }, ui.Snappy).Get))
								if s.Done {
									title.Style(style.Strikethrough(true))
								}
								if s.Detail != "" {
									kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.75)), style.Wrap(true), style.Width(style.Fill))
								}
							})
						})
					})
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
