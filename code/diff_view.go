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
	return diffFrame(st, split, "DiffView", diffShell{Name: o.Name, Height: o.Height, Split: o.Split, Unified: o.Unified})
}

// diffShell 是一份 diff 骨架的输入：栏上的文件名、这一块的高、切换开关的两段文案，
// 以及栏尾还要不要多摆一颗按钮（DiffText 摆的是复制补丁）。
type diffShell struct {
	Name           string
	Height         float32
	Split, Unified string
	Extra          func()
}

// diffFrame 画 diff 公共的那一段：一条文件栏（名字、增删统计、分栏/并排开关）加正文
// 那片 editor.DiffView。DiffView 与 DiffText 都从这里走。
//
// 为什么抽这一刀而不是让 DiffText 直接调 DiffView：DiffView 的布局标志必须住在宿主
// 的一个 *bool 里，而 DiffText 的口径正是「宿主没有状态」，那份指针得件自己造；栏尾
// 多出来的那颗按钮也要插在文件栏里面。骨架本身原样搬来，画法与统计没有改。
func diffFrame(st *editor.DiffState, split *bool, who string, sh diffShell) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 增删统计必须读在绑定里，不能像以前那样在装配轮取一次快照：beta.20 的 #4845
	// 把未跟踪读数归因到调用点，而后台比对算完之后这两个数本来就会变。
	sp := live(func() bool { return *split })
	root := ui.Column().Style(s.Width(s.Fill), s.Height(sh.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(sh.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var one, two ui.Element
	root.Children(func() {
		codeHeader(sh.Name, "", func() {
			kit.Numeric(func() string {
				added, _ := st.Stats()
				return "+" + strconv.Itoa(added)
			}).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			kit.Numeric(func() string {
				_, deleted := st.Stats()
				return "−" + strconv.Itoa(deleted)
			}).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
			one, two = pair(sh.Split, sh.Unified, "columns-2", "rows-2", sp.Get)
			if sh.Extra != nil {
				sh.Extra()
			}
		})
		// DiffState 的 Layout 只有视图这一处读，换布局时按信号重建正文即可。
		ui.DynamicOn(sp.Get, func(bySide bool) {
			st.Layout = editor.DiffUnified
			if bySide {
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
		sp.Set(to)
		sound.Play(sound.Select)
		kit.Log(who, "layout", name)
	}
	one.OnClick(func() {
		pick(true, "split")
	})
	two.OnClick(func() {
		pick(false, "unified")
	})
	return root
}
