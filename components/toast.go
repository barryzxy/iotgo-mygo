package components

// toast.go 给窗口右下角的提示上本库的样子。
//
// 队列、计时、上限（最新三条）、悬停与聚焦时冻结时间、关闭后的 OnClose、
// 读屏播报，全部是 MyGo 的（c.AddToast / ui.ToastViewportBase / ToastParts），
// 这里不重做一遍：自管的提示层要么漏了「窗口切到后台时间照走」这类细节，
// 要么在每帧自己数秒。原生那份默认的提示是反色胶囊，既不按 Type 上色，
// 也没有鼠标可点的关闭按钮（只有 Escape），所以外壳要补的正是这两点。
//
// 用法是在根视图里画一次 ToastViewport，之后任何地方 c.AddToast 都能出来；
// 投递走 Toast，它把 Tone 翻译成原生约定的 Type 字符串。

import (
	"cmp"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// toastFade 是收尾淡出的时长，与原生默认那套一致。
const toastFade = 200 * time.Millisecond

// ToastCorner 是提示堆在窗口的哪一角。零值是右下角（最新的一条最顺手）。
type ToastCorner uint8

const (
	ToastBottomEnd ToastCorner = iota
	ToastBottomStart
	ToastTopEnd
	ToastTopStart
)

// ToastProps 描述一条要投递的提示。Title 必须有：它是读屏念出来的那句，
// 也是提示卡片的主文字。
type ToastProps struct {
	// ID 让同一条提示「改」而不是「再叠一条」：上传进度、重试失败这类
	// 复用同一个 ID 即可。空时原生编一个。
	ID string
	// Title 与 Description 是提示说的话。
	Title       string
	Description string
	// Tone 决定图标与颜色；中性档用 Info 图标（中性与提示是同一件事，
	// 不该为了区分而多造一个符号）。
	Tone Tone
	// Icon 覆盖默认图标。
	Icon *ui.SVG
	// Timeout 是停留时长：0 用原生的 4 秒，负数直到被关闭（长任务进度）。
	Timeout time.Duration
	// Action 是一个按钮的文字（「撤销」「重试」），OnAction 是它做的事。
	Action   string
	OnAction func()
	// OnClose 在提示消失时跑，无论到点、被关还是被动作关掉。
	OnClose func()
}

// ToastData 随 ui.Toast.Data 传给外观：外观只拿得到 Toast 本身，图标这类
// 「怎么画」的信息得搭这条路过去。
type ToastData struct {
	Icon *ui.SVG
}

// Toast 投递一条提示，返回它的 ID（可交给 c.CloseToast 提前关掉）。
func Toast(c *ui.Context, p ToastProps) string {
	ts := ui.Toast{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Type:        ToastType(p.Tone),
		Timeout:     p.Timeout,
		Action:      p.Action,
		OnAction:    p.OnAction,
		OnClose:     p.OnClose,
	}
	if p.Icon != nil {
		ts.Data = ToastData{Icon: p.Icon}
	}
	return c.AddToast(ts)
}

// ToastType 把语义档翻译成原生约定的 Type 字符串（"error"、"success"……）。
// 投递处与外观处隔着 ui.Toast，这两个函数是它们之间唯一的词表。
func ToastType(tone Tone) string {
	switch tone {
	case ToneSuccess:
		return "success"
	case ToneWarning:
		return "warning"
	case ToneDanger:
		return "error"
	case ToneInfo:
		return "info"
	default:
		return "neutral"
	}
}

// ToastTone 是 ToastType 的反向：认不出的 Type 落到中性档，
// 别的库或宿主自己写的 Type 不会画出一块没色的面板。
func ToastTone(kind string) Tone {
	switch kind {
	case "success":
		return ToneSuccess
	case "warning":
		return ToneWarning
	case "error", "danger":
		return ToneDanger
	case "info":
		return ToneInfo
	default:
		return ToneNeutral
	}
}

// ToastIcon 返回某档默认的图标，与 statusPill、Alert 用的是同一批符号：
// 成功 CircleCheck、告警 TriangleAlert、危险 CircleAlert、其余 Info。
func ToastIcon(tone Tone) *ui.SVG {
	switch tone {
	case ToneSuccess:
		return lucide.CircleCheck()
	case ToneWarning:
		return lucide.TriangleAlert()
	case ToneDanger:
		return lucide.CircleAlert()
	default:
		return lucide.Info()
	}
}

// ToastViewportProps 配置提示的外观与位置，零值即右下角、原生时长。
type ToastViewportProps struct {
	// Corner 是堆叠的角。
	Corner ToastCorner
	// MaxWidth 是单条提示最宽的 DIP（随系统字号缩放）；0 用 340。
	MaxWidth float32
	// CloseLabel 是关闭按钮的无障碍名，空时用 "Close"。
	CloseLabel string
	// Size 是图标与关闭按钮的尺寸档。
	Size theme.Size
}

// ToastViewport 在视图里画正在显示的提示，每帧调用一次、调一次就够
// （原生把重复调用当作同一轮绘制）。返回值是那个覆盖整窗、指针穿透的容器。
func ToastViewport(c *ui.Context, p ToastViewportProps) ui.Element {
	justify, align := ui.End, ui.End
	switch p.Corner {
	case ToastBottomStart:
		justify, align = ui.End, ui.Start
	case ToastTopEnd:
		justify, align = ui.Start, ui.End
	case ToastTopStart:
		justify, align = ui.Start, ui.Start
	}
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(theme.Space(c, 4)).Gap(theme.Space(c, 2)).
			Justify(justify).AlignItems(align)
		for _, ts := range toasts {
			drawToast(c, ts, p)
		}
	})
}

// drawToast 画一条提示：图标 + 文字 + 动作 + 关闭。
//
// 收尾的淡出按 Left() 算，与原生默认一致；只在淡出的那段里要帧，
// 其余时间交一记 c.After 到点再画，不空转。唯一的近似是：指针停在上面时
// 原生会冻结时间，而 ToastParts 没把「是否冻结」露出来，所以恰好在那
// 200ms 里被悬停的提示可能停在半透明——不影响关闭。
func drawToast(c *ui.Context, ts ui.Toast, p ToastViewportProps) {
	t := c.Theme()
	pal := theme.Palette(c)
	tone := ToastTone(ts.Type)
	color := toneColor(t, tone)
	parts := ui.ToastBase(c, ts)

	card := parts.Root.Row().AlignItems(ui.Start).Gap(theme.Space(c, 2.5)).
		Shrink(0).MaxWidth(cmp.Or(p.MaxWidth, theme.Scale(c, 340))).
		Radius(theme.Radius(c, theme.RadiusLg)).
		Background(pal.Surface).TextColor(pal.SurfaceFg).
		Border(theme.Edge(c), pal.Border).
		Padding(theme.Space(c, 2.5), theme.Space(c, 3))
	theme.Paint(card, c, theme.LayerOverlay)

	if left := parts.Left(); left > 0 {
		if left < toastFade {
			card.Opacity(float32(left) / float32(toastFade))
			c.AnimationFrame()
		} else {
			c.After(left - toastFade)
		}
	}

	icon := ToastIcon(tone)
	if d, ok := ts.Data.(ToastData); ok && d.Icon != nil {
		icon = d.Icon
	}
	glyph := theme.Icon(c, p.Size)
	card.Children(func() {
		// 图标垫在一层同色淡底上：一排提示里「哪条是报错」要能在余光里分出来。
		bg, fg := pal.Tint(color)
		ui.Box(c).Size(glyph+theme.Space(c, 1.5), glyph+theme.Space(c, 1.5)).
			Radius(theme.Radius(c, theme.RadiusFull)).Background(bg).
			AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
			Children(func() {
				ui.Icon(c, icon).Size(glyph, glyph).TextColor(fg)
			})
		text := ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(theme.Space(c, .5))
		text.Children(func() {
			ui.Text(c, ts.Title).FontWeight(600).Shrink(1).
				MaxWidthPercent(100).TextColor(pal.SurfaceFg)
			if ts.Description != "" {
				ui.Text(c, ts.Description).TextColor(pal.MutedForeground).
					MaxWidthPercent(100).Shrink(1)
			}
		})
		if ts.Action != "" {
			// ActionButton 自己会跑 OnAction 并关掉这条，外壳只负责长得像本库的按钮。
			btn := parts.ActionButton().Label(ts.Action).Tooltip(ts.Action).
				Shrink(0).Padding(theme.Space(c, 1), theme.Space(c, 2)).
				Radius(theme.Radius(c, theme.RadiusSm)).
				Cursor(ui.CursorPointer).AlignItems(ui.Center).
				TextColor(pal.Primary).FontWeight(500)
			if btn.Hovered() {
				btn.Background(pal.SubtleHover)
			}
			if btn.Pressed() {
				btn.Background(pal.SubtlePress)
			}
			btn.Children(func() { ui.Text(c, ts.Action).SingleLine() })
		}
		// 原生只给 Escape 关闭，鼠标用户也该有一个出口；这条提示随时可以不要，
		// 所以它是中性的「收起」而不是删除，图标用 X 而不用垃圾桶。
		x := parts.CloseButton().
			Label(cmp.Or(p.CloseLabel, "Close")).Tooltip(cmp.Or(p.CloseLabel, "Close")).
			Shrink(0).Size(glyph+theme.Space(c, 1.5), glyph+theme.Space(c, 1.5)).
			Padding(0).Radius(theme.Radius(c, theme.RadiusSm)).
			Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center).
			TextColor(pal.MutedForeground)
		if x.Hovered() {
			x.Background(pal.SubtleHover).TextColor(pal.SurfaceFg)
		}
		x.Children(func() { ui.Icon(c, lucide.X()).Size(glyph, glyph) })
	})
}
