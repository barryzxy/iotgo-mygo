package components

// avatar.go 是头像：一个人的照片或缩写，一台设备的图标，以及它们右下角那颗状态点。
//
// 底图交给 ui.Avatar——缩写怎么取（首末两词的首字母、非字母数字不算）、
// 没有照片时按名字哈希挑哪个色相、照片怎么裁成圆形填满，原生那份都定好了，
// 重做一遍只会让「同一个人在两个界面是两种缩写」。原生只认一个尺寸
// （字号的 2.25 倍），而本库的 SM/MD/LG 三档要跟着控件走，所以尺寸差用
// Element.Scale 补：它是绘制阶段的缩放，缩写会跟着一起放大缩小。
//
// 状态点不靠颜色说话：颜色对色盲不友好，读屏也看不见，所以它总得带一句话——
// AvatarStatus.Label 写「在线」「离线」「告警」，忘了写就退到色调名兜底。

import (
	"cmp"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// avatarBase 是原生头像的边长相对字号的倍数（见 ui.Avatar 的实现）。
const avatarBase = 2.25

// AvatarStatus 是头像右下角那颗点。
type AvatarStatus struct {
	// Tone 决定点的颜色。
	Tone Tone
	// Label 是把状态说给人听的那两个字：颜色不算说明。空时退到色调名
	// （Success、Danger），因为「绿点」对色盲和读屏都不是信息。
	Label string
}

// AvatarProps 配置一个头像。零值是一个用 Name 缩写画的圆头像。
type AvatarProps struct {
	// Name 是谁：缩写从它取，读屏也念它。空且没有照片时退到 Fallback。
	Name string
	// Image 是照片；nil 时用缩写。
	Image *ui.Bitmap
	// Size 是档位，三档跟本库其他控件同名。
	Size theme.Size
	// Square 用圆角方块而不是正圆：设备、通道、应用不是「人」，
	// 圆成头像会让人以为这是同一种东西。
	Square bool
	// Fallback 是既没名字也没照片时放的图形，空时用一个人的轮廓。
	Fallback *ui.SVG
	// Status 是右下角的点；nil 就不画。
	Status *AvatarStatus
	// Tip 是悬停说明（全名、IP、版本号这类 Name 里放不下的东西）。
	Tip string
}

// Avatar 画一个头像。返回的元素已经 Shrink(0)，放进工具条或行里不会被压扁。
func Avatar(c *ui.Context, p AvatarProps) ui.Element {
	t := c.Theme()
	pal := theme.Palette(c)
	size := theme.Height(c, theme.ShapeAvatar, p.Size)
	wrap := ui.Box(c).Size(size, size).Shrink(0).Center()
	if p.Tip != "" {
		wrap.Tooltip(p.Tip)
	}
	wrap.Children(func() {
		if p.Name == "" && p.Image == nil {
			// 一个空圆圈什么也不说：没有可识别的对象时至少给出图形，
			// 并且明确告诉读屏「这里是一个还没有人的头像位」。
			icon := cmp.Or(p.Fallback, lucide.User())
			glyph := size * .5
			ui.Box(c).Fill().Radius(radiusOf(c, p, size)).Background(pal.Muted).
				TextColor(pal.MutedForeground).Center().Role(ui.RoleImage).
				Label(cmp.Or(p.Tip, "Avatar")).
				Children(func() { ui.Icon(c, icon).Size(glyph, glyph) })
			return
		}
		// 原生按字号定边长（字号的 2.25 倍），本库按档位定：把布局尺寸留在
		// 原生那一档，再用 Element.Scale 缩到本库要的档位——缩放在绘制阶段，
		// 缩写与照片跟着一起变，不会出现「32 的圆里飘着 12.6 的字」。
		// 圆角也按原生那一档给，因为它会被缩放一起带走。
		intrinsic := t.FontSize * avatarBase
		face := ui.Avatar(c, p.Name, p.Image)
		draw := size
		if intrinsic > 0 {
			face = face.Size(intrinsic, intrinsic)
			draw = intrinsic
		}
		face.Radius(radiusOf(c, p, draw))
		if k := size / draw; intrinsic > 0 && (k < .99 || k > 1.01) {
			face.Scale(k, k)
		}
		if p.Tip != "" {
			face.Tooltip(p.Tip)
		}
		// 状态点用 Absolute 画到容器外面，wrapper 不裁剪它；
		// 脸居中在 wrapper 里，缩放绕中心走，所以不会跑位。
		if p.Status != nil {
			drawStatusDot(c, *p.Status, size, pal)
		}
	})
	return wrap
}

// radiusOf 返回头像该用的圆角：方档用本库的 Md，圆档用半径（传入的是
// 尚未缩放的那个边长，因为 Scale 会把圆角一并带走）。
func radiusOf(c *ui.Context, p AvatarProps, size float32) float32 {
	if p.Square {
		return theme.Radius(c, theme.RadiusMd)
	}
	return size / 2
}

// drawStatusDot 在右下角画状态点，并在它外面描一圈页面底色：
// 点压在头像的边上，没有这圈留白就分不清是头像的一部分还是状态。
func drawStatusDot(c *ui.Context, s AvatarStatus, size float32, pal theme.Colors) {
	t := c.Theme()
	d := max(theme.Scale(c, 8), size*.3)
	color := toneColor(t, s.Tone)
	dot := ui.Box(c).Absolute().Bottom(-d*.15).Right(-d*.15).Size(d, d).
		Radius(d/2).Background(color).
		Border(theme.Edge(c), pal.Background).
		Role(ui.RoleStatus)
	// 点了个中性色又没写说明，这块点只是装饰：给它一个空名字去念，
	// 比不念更吵。
	if name := cmp.Or(s.Label, toneWord(s.Tone)); name != "" {
		dot.Label(name)
	} else {
		dot.AccessHidden(true)
	}
}

// AvatarGroupProps 配置一组头像。零值是全部画出来、重叠三分之一。
type AvatarGroupProps struct {
	// Size 是每个人的档位。
	Size theme.Size
	// Max 是最多画几个，其余折成末尾的「+N」；0 表示全画。
	Max int
	// Overlap 是相邻两个盖住多少 DIP；0 用尺寸的三分之一。
	Overlap float32
	// Square 同 AvatarProps.Square（一组设备时用方块）。
	Square bool
	// MoreLabel 是「+N」那块说什么；空时用 "+N" 本身。
	MoreLabel string
}

// AvatarGroup 把一排头像叠着排开，超出 Max 的折成末尾一块「+N」。
//
// 它只负责排：谁在前、谁算在内由宿主的数组顺序说，这里不排序也不去重。
// 后画的人会盖住前一个，所以用 ZIndex 把顺序翻回来——排在最前的那个在最上面，
// 与「先加入的人」这个读法一致。
func AvatarGroup(c *ui.Context, people []AvatarProps, p AvatarGroupProps) ui.Element {
	if len(people) == 0 {
		return ui.Box(c).Shrink(0)
	}
	pal := theme.Palette(c)
	size := theme.Height(c, theme.ShapeAvatar, p.Size)
	shown := len(people)
	if p.Max > 0 && p.Max < shown {
		shown = p.Max
	}
	overlap := cmp.Or(p.Overlap, size/3)
	step := max(size-overlap, size*.5)
	w := step*float32(shown-1) + size
	box := ui.Box(c).Size(w, size).Shrink(0)
	box.Children(func() {
		for i, person := range people[:shown] {
			person.Size = p.Size
			person.Square = p.Square
			ui.Box(c).Absolute().Top(0).Left(float32(i)*step).Size(size, size).
				ZIndex(-i).Children(func() { Avatar(c, person) })
		}
		rest := len(people) - shown
		if rest <= 0 {
			return
		}
		// 「+N」不是一张脸，用它自己的底色：Muted 底 + 次要文字，
		// 免得被读成「又一个没头像的人」。
		text := "+" + strconv.Itoa(rest)
		label := cmp.Or(p.MoreLabel, text)
		ui.Box(c).Absolute().Top(0).Left(float32(shown)*step).Size(size, size).
			ZIndex(-shown).Radius(size/2).Background(pal.Muted).
			TextColor(pal.MutedForeground).Center().Border(theme.Edge(c), pal.Background).
			Label(label).Tooltip(label).
			Children(func() {
				ui.Text(c, text).FontSize(size * .38).Shrink(0)
			})
	})
	return box
}
