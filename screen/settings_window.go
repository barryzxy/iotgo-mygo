package screen

import (
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsWindowOptions 是这一横上的文案与两只回调。分类搜索、分组、滚动都仍在
// form.SettingsPage 里，本件不再画第二份。
type SettingsWindowOptions struct {
	Title string
	// Message、Discard、Save 是脏条那一横的文案；宿主递 T() 就换过来。
	Message string
	Discard string
	Save    string
	// Apply 是按下 Save 时叫的那只手，Revert 是 Discard 那只（递进 DirtyBar 的 Options，
	// 那一横的提示音与日志仍归 form）。页自己不改数据，也不在绘制轮次里等谁——落盘归宿主。
	Apply  func()
	Revert func()
	// Hint 是顶横左端那句说明（可空）。标题不在这里重复：form.SettingsPage 已经把
	// 它画在分类栏顶上，上面再来一遍就是两条标题摞着一条。
	Hint string
	// Actions 是顶横末端的插槽，宿主想再摆一颗按钮就递一只手进来（可空）。
	// Hint 与 Actions 都空着时这一横整个不画，不给脏条上面垫一段空白。
	Actions func()
}

// SettingsWindow 是一扇设置窗里的那一整页：顶上保存与放弃那一横（必要时再加一横
// 说明与宿主自己的按钮），下面是 form.SettingsPage（分类侧栏、搜索、分组、标题都在
// 它里面）。开窗、装主题、落盘仍是宿主的活。
//
// 返回两件：root 是整页（顶横 + 设置页），panel 是设置页的正文区——想把它单独塞进
// 别的容器（例如自己的 SplitPane）就接这一个，它已经画在 root 里。
func SettingsWindow(cat *string, cats []form.SettingsCategory, dirty func() bool, o SettingsWindowOptions) (root, panel ui.Element) {
	if cat == nil || len(cats) == 0 || dirty == nil {
		panic("screen: SettingsWindow needs a category, categories and a dirty flag")
	}
	def(&o.Title, "Settings")
	def(&o.Message, "You have unsaved changes")
	def(&o.Discard, "Discard")
	def(&o.Save, "Save")
	t := ui.Untrack(ui.Current().Theme)
	bar, discard, save := form.DirtyBar(dirty, form.DirtyBarOptions{
		Message: o.Message, Discard: o.Discard, Save: o.Save,
		OnSave: o.Apply, OnDiscard: o.Revert,
	})
	// 那两颗按钮的落点交给宿主：页只把点击转成两只回调，不猜谁去写盘。回调一路递到
	// DirtyBar 的 Options 里——在它返回的按钮上再挂一次 OnClick 会把那一横自己的
	// 提示音与日志顶掉（OnClick 是覆盖不是叠加）。没递手的那颗直接按住：脏条还在，
	// 但没人会让它假成一个已经成了的动作。
	if o.Apply == nil {
		save.Disabled(true)
	}
	if o.Revert == nil {
		discard.Disabled(true)
	}
	page, body := form.SettingsPage(cat, cats, form.SettingsPageOptions{Title: o.Title})
	root = ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		if o.Hint != "" || o.Actions != nil {
			layout.Bar(func() {
				if o.Hint != "" {
					kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.78)), s.SingleLine(true))
				}
			}, nil, o.Actions).Style(s.Width(s.Fill), s.NoShrink(true))
		}
		bar.Style(s.Width(s.Fill), s.NoShrink(true))
		// 设置页自带内衬与滚动，外面只把它撑满，不再补一层 padding。
		page.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	})
	return root, body
}
