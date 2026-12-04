package components

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// CopyProps 配置 CopyButton 的外观，零值使用合理默认。
type CopyProps struct {
	// Icon 是空闲状态的复制图标；nil 时显示 "⧉" 文字。
	Icon *ui.SVG
	// CopiedIcon 是成功状态的图标；nil 时显示 "✓" 文字。
	CopiedIcon *ui.SVG
	// Compact 使用 24 DIP 小尺寸，适合密集工具条。
	Compact bool
	// Label 是无障碍名称；空时使用 "Copy"。
	Label string
	// CopiedLabel 是复制成功后的无障碍名；空时使用 "Copied"。
	CopiedLabel string
}

// copiedDuration 是 AnimateTo "copied" 从 1 降到 0 的时间，控制成功状态持续时长。
var copiedDuration = ui.Animation{Duration: 2 * time.Second, Ease: ui.Linear}

// CopyButton 点击时将 content 写入剪贴板，随后两秒显示成功状态。
//
// 成功状态通过 AnimateTo 技巧实现，不需要定时器回调：
//   - 点击时 Jump("copied", 1)；
//   - 每帧 AnimateTo("copied", 0, 2s linear)；
//   - 返回值 > 0 表示仍在成功状态。
//
// 内置 Lucide 图标：Icon/CopiedIcon 为 nil 时回退为 lucide.Copy/lucide.Check。
// 调用前需 c.Key("copy-btn") 保证按钮身份稳定。
func CopyButton(c *ui.Context, content string, p CopyProps) ui.Element {
	label := orDefaultStr(p.Label, "Copy")
	copiedLabel := orDefaultStr(p.CopiedLabel, "Copied")
	size := float32(36)
	glyph := float32(20)
	if p.Compact {
		size = 24
		glyph = 14
	}
	t := c.Theme()
	b := ui.ButtonBase(c).
		Size(size, size).Padding(0).Radius(max(4, t.Radius-2)).
		Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center)
	if b.Clicked() {
		c.WriteClipboard(content)
		b.Jump("copied", 1)
	}
	copied := b.AnimateTo("copied", 0, copiedDuration) > 0
	if copied {
		b.Label(copiedLabel).Tooltip(copiedLabel).Background(t.Accent.Alpha(0.12))
	} else {
		b.Label(label).Tooltip(label)
		if b.Hovered() {
			b.Background(t.Text.Alpha(0.07))
		}
	}
	b.Children(func() {
		icon := p.Icon
		if icon == nil {
			icon = lucide.Copy()
		}
		if copied {
			icon = p.CopiedIcon
			if icon == nil {
				icon = lucide.Check()
			}
		}
		color := t.Text
		if copied {
			color = t.Accent
		}
		ui.Icon(c, icon).Size(glyph, glyph).TextColor(color)
	})
	return b
}

// ActionGroupItem 描述一个动作图标按钮。
type ActionGroupItem struct {
	// Key 是点击时 ActionIconGroup 返回的标识。
	Key string
	// Icon 是按钮图标。
	Icon *ui.SVG
	// Label 是无障碍名和 tooltip。
	Label string
	// Danger 用 Danger 色渲染图标（高危操作）。
	Danger bool
	// Disabled 禁止点击。
	Disabled bool
}

// ActionGroupProps 配置 ActionIconGroup。
type ActionGroupProps struct {
	// Items 是动作列表，按顺序显示。
	Items []ActionGroupItem
	// Compact 使用小尺寸图标（24 DIP）。
	Compact bool
	// Disabled 禁用整组，opacity 降低。
	Disabled bool
	// MoreLabel 是溢出菜单按钮的无障碍名；空时使用 "More actions"。
	MoreLabel string
	// OverflowAfter 在指定数量后折叠到溢出菜单；0 表示不溢出（全部显示）。
	OverflowAfter int
}

// ActionIconGroup 在一行（或列）中显示动作图标按钮组，返回本轮被点击的 item.Key，
// 若本轮没有点击则返回 ""。
//
// OverflowAfter > 0 时，超出数量的项目折叠进 "..." 菜单，菜单项点击同样返回对应 Key。
// 调用前需 c.Key("action-group") 保证菜单状态稳定。
func ActionIconGroup(c *ui.Context, p ActionGroupProps) string {
	t := c.Theme()
	size := float32(32)
	glyph := float32(18)
	if p.Compact {
		size = 24
		glyph = 13
	}
	root := ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).
		Padding(2).Radius(max(4, t.Radius)).Background(t.Text.Alpha(0.05))
	if p.Disabled {
		root.Opacity(0.5)
	}
	open := ui.Local(root, "more-menu", func() bool { return false })
	chosen := ""
	visible := p.Items
	overflow := []ActionGroupItem(nil)
	if p.OverflowAfter > 0 && len(p.Items) > p.OverflowAfter {
		visible = p.Items[:p.OverflowAfter]
		overflow = p.Items[p.OverflowAfter:]
	}
	root.Children(func() {
		for _, it := range visible {
			btn := groupIconButton(c, t, it, size, glyph, p.Disabled)
			if btn.Clicked() {
				chosen = it.Key
			}
		}
		if len(overflow) > 0 {
			moreLabel := orDefaultStr(p.MoreLabel, "More actions")
			m := ui.MenuBase(c.Key("group-more"), open)
			trigger := ui.ButtonBase(c.Key("trigger")).Label(moreLabel).Tooltip(moreLabel).
				Size(size, size).Padding(0).Radius(max(4, t.Radius-2)).
				Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center).
				Disabled(p.Disabled)
			if *open || trigger.Hovered() {
				trigger.Background(t.Text.Alpha(0.07))
			}
			trigger.Children(func() {
				ui.Text(c, "⋯").FontSize(glyph).SingleLine()
			})
			m.Popup(func(panel ui.Element) {
				panel.Padding(4).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
				for _, it := range overflow {
					item := m.Item().Label(it.Key + ": " + it.Label).Disabled(p.Disabled || it.Disabled)
					if it.Danger {
						item.TextColor(t.Danger)
					}
					item.Children(func() { ui.Text(c, it.Label).SingleLine() })
					if item.Clicked() {
						chosen = it.Key
						*open = false
					}
				}
			})
		}
	})
	return chosen
}

// groupIconButton 绘制 ActionIconGroup 内单个图标按钮。
func groupIconButton(c *ui.Context, t *ui.Theme, it ActionGroupItem, size, glyph float32, groupDisabled bool) ui.Element {
	btn := ui.ButtonBase(c.Key(it.Key)).Label(it.Label).Tooltip(it.Label).
		Size(size, size).Padding(0).Radius(max(4, t.Radius-2)).
		Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center).
		Disabled(groupDisabled || it.Disabled)
	color := t.TextMuted
	if it.Danger {
		color = t.Danger
	}
	if btn.Hovered() {
		color = t.Text
		btn.Background(t.Text.Alpha(0.07))
	}
	btn.TextColor(color)
	btn.Children(func() {
		if it.Icon != nil {
			ui.Icon(c, it.Icon).Size(glyph, glyph)
		} else {
			// 无图标时显示 label 首字母作为 fallback。
			r := []rune(it.Label)
			ch := "?"
			if len(r) > 0 {
				ch = string(r[0])
			}
			ui.Text(c, ch).FontSize(glyph).SingleLine()
		}
	})
	return btn
}
