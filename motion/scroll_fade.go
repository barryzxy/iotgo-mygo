package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollFadeOptions tune a ScrollFade.
type ScrollFadeOptions struct {
	// Distance is how far the scroll goes until gone; t.Space(20).
	Distance float32
}

// ScrollFade fades content as state scrolls past it.
func ScrollFade(state *ui.ScrollState, o ScrollFadeOptions, content func()) ui.Element {
	if state == nil || content == nil {
		panic("motion: ScrollFade needs a scroll state and content")
	}
	d := positive("ScrollFade", "Distance", o.Distance, ui.Untrack(ui.Current().Theme).Space(20))
	k := func() float32 { return min(max(state.Y()/d, 0), 1) }
	root := ui.Box().Style(s.Opacity(func() float32 { return 1 - k() }), s.Y(func() float32 { return -k() * d / 4 }))
	// ScrollState 的读本身是反应式的：绑定会跟着滚，旧那套补帧不用再要。
	return root.Children(content)
}
