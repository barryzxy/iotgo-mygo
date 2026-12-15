package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// RichEditor 是带样式工具条的富文本编辑器。
func RichEditor(doc *richtext.Document) ui.Element {
	c := ui.Current()
	if doc == nil {
		panic("input: RichEditor needs a document")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1))).Children(func() {
			// doc.Formatting 是绑定要读的，所以它一动工具条就重建。
			ui.Dynamic(func() {
				format := doc.Formatting()
				for _, action := range []struct {
					label, icon string
					on          bool
					run         func()
				}{
					{"Bold", "bold", format.Bold == richtext.FormatOn, doc.ToggleBold},
					{"Italic", "italic", format.Italic == richtext.FormatOn, doc.ToggleItalic},
					{"Underline", "underline", format.Underline == richtext.FormatOn, doc.ToggleUnderline},
				} {
					on := action.on
					button := ui.ButtonBase()
					button.Label(action.label)
					button.Style(s.Padding(t.Space(1)), s.Radius(t.Radius))
					button.Checked(on)
					// 底色不做补间：这座岛随文档重建，按钮每一轮都是新建的，AnimateColorTo
					// 的目标在创建那一轮就抄成了定值：探针实测点完一颗既不索要帧，巡检也把它
					// 报成 never run again。留着只是个壳，改成直接上色。
					wash := s.Palette.Background.Alpha(0)
					if on {
						wash = s.Palette.Accent.Alpha(0.14)
					}
					kit.Press(button).Style(s.Background(wash)).Children(func() {
						ui.Icon(icon.Must(action.icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					})
					kit.Click(button, sound.Toggle, func() {
						action.run()
						root.SetChanged()
						kit.Log("RichEditor", "toggled", "action", action.label)
					})
				}
			})
		})
		editor := richtext.Editor(doc)
		editor.Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(t.Rem(12)))
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
	})
}
