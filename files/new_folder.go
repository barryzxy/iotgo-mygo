package files

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewFolderOptions word the new folder row.
type NewFolderOptions struct {
	Label, Placeholder, Create, Invalid string
}

// NewFolder names and submits a new folder; cue Pop.
func NewFolder(name *string, o NewFolderOptions) (root, create ui.Element) {
	c := ui.Current()
	if name == nil {
		panic("files: NewFolder needs a bound name")
	}
	def(&o.Label, "New folder")
	def(&o.Placeholder, "Folder name")
	def(&o.Create, "Create")
	def(&o.Invalid, `Names cannot contain / or \`)
	// 名字走信号：输入框绑信号，Create 的可用态与校验提示都读它。1.0 的视图
	// 只跑一轮，旧的「建完再回头 peek 一次 pending/create.Clicked()」没有第二轮。
	nameSig := ptrString(name)
	validName := func(v string) bool {
		s := strings.TrimSpace(v)
		return s != "" && !strings.ContainsAny(s, `/\`)
	}
	submit := func(why string) {
		if !validName(nameSig.Peek()) {
			return
		}
		create.SetChanged()
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("NewFolder", why, "runes", utf8.RuneCountInString(nameSig.Peek()))
	}
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2.5), t.Space(2.5), t.Space(2.5), t.Space(3))).Role(ui.RoleGroup).Label(o.Label)
	kit.Arrive(root, style.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Warning.Alpha(0.14)), style.TextColor(style.Palette.Warning)).
				Children(func() {
					ui.Icon(icon.Must("folder-plus")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
				})
			in := ui.TextInput(nameSig).Placeholder(o.Placeholder).Label(o.Placeholder).Style(style.Grow(1))
			// OnKey 与输入框自己的按键处理是组合起来的（beforeKey），回车不会丢给别处。
			in.OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				submit("created")
				return true
			})
			in.OnChange(func() {
				root.SetChanged()
			})
			create = kit.Press(ui.ButtonBase().Label(o.Create).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))).Disabled(func() bool { return !validName(nameSig.Get()) })
			createHot := kit.Hover(create)
			create.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(createHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText)).
				Children(func() { ui.Text(o.Create).Style(style.FontWeight(style.Bold), style.NoShrink(true)) })
			create.OnClick(func() { submit("created") })
		})
		// 提示条跟着名字里的非法字符出现和消失，只能在绑定里画。
		ui.Dynamic(func() {
			if !strings.ContainsAny(nameSig.Get(), `/\`) {
				return
			}
			ui.Row().Key("invalid").Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(0, 0, 0, t.Space(10.5))).Style(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-x")).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.Danger))
				ui.Text(o.Invalid).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Danger))
			})
		})
	})
	return root, create
}
