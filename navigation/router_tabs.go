package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RouterTabs are tabs over r's pages, which slide.
func RouterTabs(label string, r *ui.Router, pages []Page, page func(rt *ui.Route)) ui.Element {
	c := ui.Current()
	// 起手这一页只是种子：真正跟着路由走的是下面那条 Watch（它调 routed 读 r.Path）。
	at := ui.Untrack(func() int { return routed("RouterTabs", label, r, pages) })
	if page == nil {
		panic(fmt.Sprintf("navigation: RouterTabs %q needs a page builder", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// The shown index lives in a signal so TabsBase drives it and reads it back.
	// last only exists to decide the slide direction; slide is a keyframe value
	// the body follows through LivePose, replayed whenever the route moves.
	sel := ui.NewSignal(at)
	last := ui.NewSignal(at)
	slide := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: 0}})
	// r.Path() reads the router's signal, so this watch re-runs on every
	// navigation — whether it started here or elsewhere — and that is what makes
	// the underline and the slide follow the route in a view that runs once.
	ui.Watch(func() int { return routed("RouterTabs", label, r, pages) }, func(now, _ int) {
		if now < 0 || now == last.Peek() {
			return
		}
		d := float32(1)
		if (now < last.Peek()) != (c.Direction() == ui.RightToLeft) {
			d = -1
		}
		sel.Set(now)
		last.Set(now)
		space := t.Space(8)
		slide.Play([]ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: d * space},
			{At: 250 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}, ui.KeyframeOptions{})
	})
	return root.Children(func() {
		parts := ui.TabsBase(sel)
		list := parts.List.Label(label).Style(s.Gap(t.Space(1)))
		id := list.ID()
		list.Children(func() {
			// Rebuild the underline marks when the index moves: underlined reads a
			// plain on flag, so the whole row follows sel through Dynamic.
			ui.Dynamic(func() {
				cur := sel.Get()
				for i, p := range pages {
					underlined(parts.Tab(), p.Name, i == cur, id, nil).Key(i)
				}
			})
		})
		kit.Change(list, sound.Select, func() {
			i := sel.Peek()
			r.Push(pages[i].Path)
			kit.Log("RouterTabs", "pushed", "index", i)
		})
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill))
			body.Style(ui.LivePose(ui.AnimatedPose{X: slide})).Children(func() { r.View(page) })
		})
	})
}
