package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SharePerson is one person, their email and access role.
type SharePerson struct {
	Name, Email, Role string
}

// ShareDialogOptions word the dialog.
type ShareDialogOptions struct {
	Title, Copy, Anyone string
}

// ShareDialog shows people with their roles and a copyable link.
func ShareDialog(label string, people []SharePerson, link string, o ShareDialogOptions) (root, copy ui.Element) {
	c := ui.Current()
	if label == "" || len(people) == 0 || link == "" {
		panic(fmt.Sprintf("files: ShareDialog %q needs people and a link", label))
	}
	seen := map[string]bool{}
	for _, p := range people {
		if p.Name == "" || p.Role == "" || seen[p.Name+"\x00"+p.Email] {
			panic(fmt.Sprintf("files: ShareDialog %q people need unique names and roles", label))
		}
		seen[p.Name+"\x00"+p.Email] = true
	}
	def(&o.Title, "People with access")
	def(&o.Copy, "Copy link")
	def(&o.Anyone, "Anyone with the link can view")
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleDialog).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2), Scale: 0.98}, 0)
	root.Children(func() {
		kit.CardHead("share-2", label, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3))).Children(func() {
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(0, 0, t.Space(1), 0))
			for i, p := range people {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1), 0)).Key(fmt.Sprintf("%q %q", p.Name, p.Email))
				kit.Stagger(root, row, i).Children(func() {
					display.Avatar(p.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
						if p.Email != "" {
							kit.Muted(p.Email).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					kit.Chip(p.Role, s.Palette.TextMuted)
				})
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2.5), t.Space(3)), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success)).
					Children(func() {
						ui.Icon(icon.Must("globe")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					})
				ui.Text(o.Anyone).Style(s.FontSize(t.Rem(0.8)))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(2.5)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(t.Radius)).Children(func() {
				ui.Icon(icon.Must("link")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
				ui.Text(link).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				copy = button.CopyButton(o.Copy, link)
			})
		})
	})
	// 复制动作在 CopyButton 自己的 OnClick 里（写剪贴板、亮勾、Pop 声）。1.0 的
	// OnClick 是单槽，这里再挂一次会把那个动作整个换掉，所以只把它交出去。
	return root, copy
}
