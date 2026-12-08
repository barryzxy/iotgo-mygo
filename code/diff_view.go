package code

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DiffViewOptions tune a DiffView.
type DiffViewOptions struct {
	// Height of the viewer; zero gives the default.
	Height float32
	// Name is the file compared.
	Name           string
	Split, Unified string
}

// DiffView is MyGo's diff viewer under a file bar.
func DiffView(st *editor.DiffState, split *bool, o DiffViewOptions) ui.Element {
	c := ui.Current()
	if st == nil || split == nil {
		panic("code: DiffView needs a state and a layout flag")
	}
	t := ui.Untrack(c.Theme)
	size("DiffView", &o.Height, t.Space(80))
	def(&o.Name, "Changes")
	def(&o.Split, "Split")
	def(&o.Unified, "Unified")
	// 布局归宿主（*split），件读镜像信号；宿主自己改了标志也能被轮询搬进来。
	sh := live(func() bool { return *split })
	added, deleted := st.Stats()
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(o.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var one, two ui.Element
	root.Children(func() {
		codeHeader(o.Name, "", func() {
			kit.Numeric("+"+strconv.Itoa(added)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			kit.Numeric("−"+strconv.Itoa(deleted)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
			one, two = pair(o.Split, o.Unified, "columns-2", "rows-2", sh.Get)
		})
		// DiffState 的 Layout 只有视图这一处读，换布局时按信号重建正文即可。
		ui.DynamicOn(sh.Get, func(sp bool) {
			st.Layout = editor.DiffUnified
			if sp {
				st.Layout = editor.DiffSplit
			}
			editor.DiffView(st).Style(s.Grow(1), s.Width(s.Fill))
		})
	})
	pick := func(to bool, name string) {
		if *split == to {
			return
		}
		*split = to
		sh.Set(to)
		sound.Play(sound.Select)
		kit.Log("DiffView", "layout", name)
	}
	one.OnClick(func() {
		pick(true, "split")
	})
	two.OnClick(func() {
		pick(false, "unified")
	})
	return root
}
