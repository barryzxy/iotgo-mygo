package account

import (
	"crypto/sha256"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BackupCodesOptions word the card; Copied takes the code number.
type BackupCodesOptions struct{ Title, Subtitle, Copied string }

// BackupCodes copies recovery codes; cue Pop.
func BackupCodes(codes []string, copied *int, o BackupCodesOptions) ui.Element {
	c := ui.Current()
	if len(codes) == 0 || copied == nil || *copied < -1 || *copied >= len(codes) {
		panic("account: BackupCodes needs codes and state")
	}
	def(&o.Title, "Backup codes")
	def(&o.Subtitle, "Each code works once. Keep them somewhere safe.")
	def(&o.Copied, "Code %02d copied")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("key-square", o.Title, o.Subtitle)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
		seen := map[[sha256.Size]byte]int{}
		grid.Children(func() {
			for i, code := range codes {
				if code == "" {
					panic("account: BackupCodes code must not be empty")
				}
				digest := sha256.Sum256([]byte(code))
				occurrence := seen[digest]
				seen[digest] = occurrence + 1
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprintf("%x.%d", digest, occurrence))
				on := *copied == i
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(code).Style(s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.MinWidth(0)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Surface.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Success.Alpha(0.12), unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Success, unit(on)), ui.Snappy))
				kit.Stagger(grid, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf("%02d", i+1)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(code).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						c.Key(on)
						if on {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0)
						} else {
							glyph("copy", 14).Style(s.TextColor(s.Palette.TextMuted))
						}
					})
				})
				// TODO(mygo 1.0): this handler changes *copied, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					c.WriteClipboard(code)
					*copied = i
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("BackupCodes", "copied", "index", i)
				})
			}
		})
		if *copied >= 0 {
			c.Key("copied")
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Arrive(kit.Muted(fmt.Sprintf(o.Copied, *copied+1)).Style(s.FontSize(t.Rem(0.75))), s.Transform{}, 0)
		}
	})
	return root
}
