package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CodeSample is one language's code under a tab name.
type CodeSample struct{ Name, Lang, Code string }

// DocCodeTabsOptions word the copy button.
type DocCodeTabsOptions struct{ Copy string }

// DocCodeTabs shows code per language tab; cue Select.
func DocCodeTabs(samples []CodeSample, picked *int, o DocCodeTabsOptions) (root, copy ui.Element) {
	c := ui.Current()
	def(&o.Copy, "Copy code")
	names := make([]string, len(samples))
	for i, s := range samples {
		if strings.TrimSpace(s.Code) == "" {
			panic(fmt.Sprintf("content: DocCodeTabs sample %q needs code", s.Name))
		}
		names[i] = s.Name
	}
	unique("DocCodeTabs", names)
	if len(samples) == 0 || picked == nil || *picked < 0 || *picked >= len(samples) {
		panic("content: DocCodeTabs needs samples and a picked one")
	}
	t := c.Theme()
	s := samples[*picked]
	root = card().Style(style.Overflow(style.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.MinWidth(0)).FocusGroup(ui.Horizontal).Role(ui.RoleTabList).Children(func() {
				ui.Row().Style(style.Padding(0, t.Space(2))).Children(func() {
					for i, smp := range samples {
						on := i == *picked
						b := ui.ButtonBase().Key(strconv.Quote(smp.Name)).Label(smp.Name).Role(ui.RoleTab).Checked(on).Style(style.Padding(t.Space(2.5), t.Space(3), 0, t.Space(3)))
						tabHot := wireHover(b)
						b.Children(func() {
							ui.Column().Style(style.Gap(t.Space(2)), style.Align(style.Stretch)).Children(func() {
								ink := t.TextMuted.Mix(t.Text, unit(tabHot.Get())).Mix(t.Accent, unit(on))
								ui.Text(smp.Name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get()), style.NoShrink(true))
								ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(0.5)), style.Radius(999), style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.Accent.Alpha(unit(on)) }, ui.Snappy).Get))
							})
						})
						b.OnClick(func() {
							if !on {
								*picked = i
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("DocCodeTabs", "picked", "index", i)
							}
						})
					}
				})
			})
			ui.Row().Style(style.NoShrink(true), style.Padding(0, t.Space(2))).Children(func() {
				copy = button.CopyButton(o.Copy, s.Code).Key(strconv.Quote(s.Code))
			})
		})
		body := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(3), 0)).Key(strconv.Quote(s.Name))
		kit.Arrive(body, style.Transform{Y: t.Space(1)}, 0).Children(func() {
			h := newHighlighter(s.Lang)
			state := uint64(0)
			for i, line := range strings.Split(strings.TrimRight(s.Code, "\n"), "\n") {
				var spans []ui.Span
				spans, state = h.line(state, line)
				ui.Spans(spans).Key(i).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.LineHeight(1.6), style.Width(style.Fill), style.Padding(0, t.Space(4)), style.Wrap(true))
			}
		})
	})
	return root, copy
}
