package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FolderCardOptions word the item count, "%d" taking it.
type FolderCardOptions struct{ Item, Items string }

// FolderCard opens a folder showing its item count; cue Open.
func FolderCard(name string, count int, opened *bool, o FolderCardOptions) ui.Element {
	c := ui.Current()
	if name == "" || count < 0 || opened == nil {
		panic(fmt.Sprintf("files: FolderCard %q needs a name, count and state", name))
	}
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	format := o.Items
	if count == 1 {
		format = o.Item
	}
	// 展开状态是宿主的布尔指针，镜像成信号：视图只跑一轮，Checked、边框和图标
	// 都要靠它自己去追。
	openedSig := ptrBool(opened)
	t := ui.Untrack(c.Theme)
	root := kit.Lift(kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(openedSig)))
	rootHot := kit.Hover(root)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(rootHot.Get())) }, ui.Snappy).Get))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Warning, unit(openedSig.Get())) }, ui.Snappy).Get))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// 换图标是内容变化，交给 Dynamic：它在信号变化时重画这一小块。
			ui.Dynamic(func() {
				glyph := "folder"
				if openedSig.Get() {
					glyph = "folder-open"
				}
				ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Warning.Alpha(0.14)), s.TextColor(s.Palette.Warning)).
					Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(22), s.Height(22)).ContentTransition(ui.ContentTransition{})
					})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				kit.Muted(fmt.Sprintf(format, count)).Style(s.FontSize(t.Rem(0.8)))
			})
			ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// s.Translate 只吃定值，悬停推移只能整条属性按帧重算，用 s.Dynamic 包一层。
			nudge := ui.AnimateTo(func() float32 { return t.Space(1) * unit(rootHot.Get()) }, ui.Snappy)
			ch.Style(s.Dynamic(func() s.Attr { return s.Translate(nudge.Get(), 0) }))
		})
	})
	root.OnClick(func() {
		if !openedSig.Peek() {
			openedSig.Set(true)
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log("FolderCard", "opened", "items", count)
		}
	})
	return root
}
