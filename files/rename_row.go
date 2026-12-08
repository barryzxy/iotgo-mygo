package files

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// flash is how long a rename glows.
const flash = 900 * time.Millisecond

// RenameRow edits a name in place and glows; cue Success.
func RenameRow(name *string) ui.Element {
	c := ui.Current()
	if name == nil || strings.TrimSpace(*name) == "" {
		panic("files: RenameRow needs a bound nonempty name")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	rootHot := kit.Hover(root)

	// 名字与草稿都由信号交付：输入框绑的是信号，1.0 的视图体只跑一轮，直接读 *name
	// 只会被读一次，之后敲进去的字都不会再回到界面。
	nameSig := ptrString(name)
	last := ui.NewSignal(nameSig.Peek())
	// 高亮是一段有时限的补间，不是一个读数：改完名把它点亮，到点再灭，中间不必每帧
	// 重算「还剩多久」。旧代码用 c.Now() 比时间戳，视图只跑一轮后那个比较没有第二次。
	glow := ui.NewSignal(false)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Success.Alpha(0.14), unit(glow.Get())) }, ui.Smooth).Get))
	root.Children(func() {
		// 图标跟着扩展名走：改名换了后缀，方块也要换，所以在绑定里重画它。
		ui.Dynamic(func() { fileTile(FileItem{Name: nameSig.Get()}, t.Space(8)) })
		edit := ui.EditableText(nameSig).Style(s.Grow(1), s.MinWidth(0))
		edit.OnChange(func() {
			if strings.TrimSpace(nameSig.Peek()) == "" {
				nameSig.Set(last.Peek())
				kit.Log("RenameRow", "empty rejected")
				return
			}
			last.Set(nameSig.Peek())
			glow.Set(true)
			c.After(flash, func() { glow.Set(false) })
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("RenameRow", "renamed", "runes", utf8.RuneCountInString(nameSig.Peek()))
		})
		mark := ui.Icon(icon.Must("pencil")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		mark.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.4 + 0.6*unit(rootHot.Get()) }, ui.Snappy)))
	})
	return root
}
