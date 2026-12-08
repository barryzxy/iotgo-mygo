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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	which := ptrInt(copied)
	root.Children(func() {
		head("key-square", o.Title, o.Subtitle)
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
				codeKey := fmt.Sprintf("%x.%d", digest, occurrence)
				idx := i
				b := kit.Press(ui.ButtonBase().Label(code).Style(s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.MinWidth(0)).Checked(func() bool { return which.Get() == idx })).Key(codeKey)
				bHot := wireHover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Surface.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Success.Alpha(0.12), unit(which.Get() == idx))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Success, unit(which.Get() == idx)) }, ui.Snappy).Get))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						kit.Muted(fmt.Sprintf("%02d", i+1)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
						ui.Text(code).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						ui.Show(func() bool { return which.Get() == idx }, func() {
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0)
						}, func() {
							glyph("copy", 14).Style(s.TextColor(s.Palette.TextMuted))
						})
					})
				})
				// 点一下就换成这枚的“已复制”，指针由 ptrInt 的 Watch 回写。
				b.OnClick(func() {
					c.WriteClipboard(code)
					which.Set(idx)
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("BackupCodes", "copied", "index", i)
				})
			}
		})
		ui.Show(func() bool { return which.Get() >= 0 }, func() {
			// 文案跟着“第几枚”走：绑定成函数，连点第二枚也能换字。
			kit.Arrive(kit.Muted(func() string { return fmt.Sprintf(o.Copied, which.Get()+1) }).Style(s.FontSize(t.Rem(0.75))), s.Transform{}, 0).Key("copied")
		})
	})
	return root
}
