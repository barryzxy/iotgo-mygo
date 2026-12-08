package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SyncState is a file's synchronization state.
type SyncState uint8

// Sync states.
const (
	Synced SyncState = iota
	Syncing
	SyncFailed
)

// SyncRowOptions name the sync states.
type SyncRowOptions struct{ Done, Working, Failed string }

// SyncRow shows a file's sync state, spinning while syncing.
func SyncRow(item FileItem, state SyncState, o SyncRowOptions) ui.Element {
	c := ui.Current()
	validFile("SyncRow", item)
	if state > SyncFailed {
		panic(fmt.Sprintf("files: SyncRow %q needs a known state", item.Name))
	}
	def(&o.Done, "Synced")
	def(&o.Working, "Syncing")
	def(&o.Failed, "Sync failed")
	t := ui.Untrack(c.Theme)
	name, glyph, ink := o.Done, "cloud-check", s.Palette.Success
	switch state {
	case Syncing:
		name, glyph, ink = o.Working, "refresh-cw", s.Palette.Accent
	case SyncFailed:
		name, glyph, ink = o.Failed, "cloud-alert", s.Palette.Danger
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(2.5))).Role(ui.RoleGroup).Label(item.Name)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		fileTile(item, t.Space(8))
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(item.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				sizeText(item.Size).Style(s.FontSize(t.Rem(0.75)))
				if item.Path != "" {
					kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
					kit.Muted(item.Path).Style(s.FontSize(t.Rem(0.75)), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
		pill := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999))
		pill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
		pill.Children(func() {
			mark := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
			if state == Syncing {
				// 转圈是常驻动画：Loop 自己索帧，样式里只读它算出来的角度。
				spin := ui.Loop(time.Second, ui.Linear)
				mark.Style(s.Rotate(func() float32 { return 360 * spin.Get() }))
			}
			ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
		})
	})
	return root
}
