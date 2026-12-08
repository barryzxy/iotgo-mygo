package devtools

import (
	"fmt"
	"maps"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Secret is one stored secret; Updated is optional.
type Secret struct{ Name, Value, Updated string }

// SecretsOptions word the panel; Reveal and Hide take the name.
type SecretsOptions struct{ Title, Reveal, Hide, Empty string }

// mask hides a secret without telling its length.
const mask = "••••••••••••"

// Secrets lists masked secrets; reveal reports a change; cue Toggle.
func Secrets(secrets []Secret, o SecretsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Secrets")
	names := make([]string, len(secrets))
	for i, s := range secrets {
		if s.Value == "" {
			panic(fmt.Sprintf("devtools: Secrets %q needs a value", s.Name))
		}
		names[i] = s.Name
	}
	if len(secrets) > 0 {
		unique("Secrets", names)
	}
	def(&o.Reveal, "Reveal %s")
	def(&o.Hide, "Hide %s")
	def(&o.Empty, "No secrets")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	// 揭开哪些按名字记着：map 不是 comparable，配 maps.Equal 才「相等就不唤醒」。
	shown := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	root.Children(func() {
		kit.CardHead("lock", o.Title, func() { kit.Chip(fmt.Sprint(len(secrets)), style.Palette.Accent) })
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(secrets) == 0 {
				empty("lock", o.Empty)
			}
			for i, s := range secrets {
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius)).Key(s.Name)
				rowHot := kit.
					Hover(row)

				row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					// 揭开与否是信号：这一支跟着它重建，遮罩、标签和眼睛一起走。
					ui.Dynamic(func() {
						open := shown.Get()[s.Name]
						ink, mark := style.Palette.TextMuted, "lock"
						if open {
							ink, mark = style.Palette.Warning, "lock-open"
						}
						kit.Arrive(tile(mark, ink, t.Space(8)), style.Transform{Scale: 0.8}, 0).Key(open)
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.75))).Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
								ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(40)), style.SingleLine(true))
								if s.Updated != "" {
									dot()
									kit.Muted(s.Updated).Style(style.FontSize(t.Rem(0.68)), style.MinWidth(0), style.SingleLine(true))
								}
							})
							value := mask
							if open {
								value = s.Value
							}
							v := ui.Text(value).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true)).Key(open)
							kit.Arrive(v, style.Transform{X: -t.Space(1)}, 0)
							if !open {
								v.Style(style.TextColor(style.Palette.TextMuted))
							}
						})
						label := fmt.Sprintf(o.Reveal, s.Name)
						if open {
							label = fmt.Sprintf(o.Hide, s.Name)
						}
						b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true)).Checked(open))
						bHot := kit.Hover(
							b)

						b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(style.Palette.Warning.Alpha(0.15), unit(shown.Get()[s.Name]))
						}, ui.Snappy).Get))
						b.Children(func() {
							eye := "eye"
							if open {
								eye = "eye-off"
							}
							glyph(eye, 16).Style(style.TextColor(style.Palette.TextMuted))
						})
						b.OnClick(func() {
							// 按下的是这一帧看到的行：照着它翻，别照着新读到的算。
							next := maps.Clone(shown.Peek())
							if next == nil {
								next = map[string]bool{}
							}
							next[s.Name] = !open
							shown.Set(next)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Secrets", "revealed", "index", i, "shown", !open)
						})
					})
				})
			}
		})
	})
	return root
}
