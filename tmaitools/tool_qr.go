package tmaitools

import (
	"fmt"
	"image"
	"image/color"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
)

// 这一件把一串文本编成二维码画在面板上，顺手把「要印多大」的那几个数读出来：
// 版本、模块数、字节数。人贴的多是一个下载地址或一串设备 ID，画完还要拿手机扫，
// 所以图在前、数在后。
//
// 它不转调 appkit.QRCode：tmaitools 与 appkit 同层，够不着（见 internal/archtest）。
// 何况这一件要的是「读数和那张图出自同一次编码」——各调一次就会出现「图编不下而
// 读数照常摆」那种自相矛盾的脸。放大与留白的技法照 appkit/qrcode.go 那一头走。

// 四档纠错在宿主那头的编号。宿主持 int 而不是库的 qr.Level：那样 rsc.io/qr 只出现在
// 这一个文件里，配置里存的也就是 0 到 3。零值是 L，即第一档
// （口径同 BCD、varint 的零值方向）。
const (
	qrLevelL = iota
	qrLevelM
	qrLevelQ
	qrLevelH
)

// qrLevels 是给 picker 的那圈值，qrLevelNames 是它那四颗钮上的字。
//
// 缩写不过宿主钩子：L、M、Q、H 两边同写，译一遍只会多出为「原样」而立的词条
// （口径同 CRC、BCD、ASCII）。
var (
	qrLevels     = []int{qrLevelL, qrLevelM, qrLevelQ, qrLevelH}
	qrLevelNames = []string{"L", "M", "Q", "H"}
)

// qrLevelAt 把宿主的档位换成库的常量。认不得的退回 L——与 qrLevelClamp、
// picker 的 indexOf 同一口径：三处都拿第一档接住越界值，屏上就不会出现
// 「钮亮在第四颗、算的是第一档」那种对不上的脸。
func qrLevelAt(v int) qr.Level {
	switch v {
	case qrLevelM:
		return qr.M
	case qrLevelQ:
		return qr.Q
	case qrLevelH:
		return qr.H
	}
	return qr.L
}

// qrLevelClamp 把越界的档位钳回 0–3，与各件对自己的输入格做的同一件事。
func qrLevelClamp(v int) int {
	if v < qrLevelL || v > qrLevelH {
		return qrLevelL
	}
	return v
}

// qrMargin 是四周留白的模块数，取规范要求的四格。留白不够时手机解不出码，
// 而这一件画出来就是给人扫的，不像 appkit 那张可能被塞进一个小卡位里。
const qrMargin = 4

// qrMaxSide 是这张图在面板里最宽占到的 DIP。再宽就把右栏顶出可见区，
// 人也得滚动才能看全一张码——留白连同放大倍率都由它倒推。
const qrMaxSide = 260

// qrScale 从大到小挑每模块几像素，让整张图（含留白）不超过 qrMaxSide。
// 小版本因此能占满面板、扫得动；四十版的密码退到两像素一格，也不至于画到屏外。
func qrScale(modules int) int {
	for _, sc := range []int{8, 6, 5, 4, 3} {
		if (modules+2*qrMargin)*sc <= qrMaxSide {
			return sc
		}
	}
	return 2
}

// qrPlate 是一次编码的结果：模块边长、版本号、吃进去的字节数，与放大好的位图。
//
// 版本号是从模块数反推的（库不回版本）：第 v 版的边长是 4v+17，反解即 (size−17)/4。
// 这个式子对 1 到 40 版都成立，所以它同时也是「库答出的边长是不是个正经版本」的检查。
type qrPlate struct {
	modules int
	version int
	bytes   int
	scale   int
	img     image.Image
}

// qrEncode 编码一串文本并按整数倍放大成黑白位图。文本编不下时把库的错误原样交回，
// 由面板换成宿主那句「太长了」。
func qrEncode(text string, level int) (*qrPlate, error) {
	code, err := qr.Encode(text, qrLevelAt(level))
	if err != nil {
		return nil, err
	}
	modules, scale := code.Size, qrScale(code.Size)
	side := (modules + 2*qrMargin) * scale
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{}
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			// 减去留白才是模块坐标；跑出去的那些格由 Black 自己判为白。
			on := code.Black(x/scale-qrMargin, y/scale-qrMargin)
			img.Set(x, y, white)
			if on {
				img.Set(x, y, black)
			}
		}
	}
	return &qrPlate{
		modules: modules, version: (modules - 17) / 4, bytes: len(text),
		scale: scale, img: img,
	}, nil
}

// qrAsking 是把文本格与档位打包给一次编码的那对：分开各问一格就会出现
// 「文本换了、图还按上一档编」的半帧。
type qrAsking struct {
	text  string
	level int
}

// QRToolOptions 是二维码那一件的说法位。
type QRToolOptions struct {
	// Input 是文本格的标题，Level 是那排档位上方的标题，Alt 是图块自己的无障碍名。
	Input, Level, Alt string
	// Version、Modules、Bytes 是三行读数的标签；模块数与字节数的值是纯数与
	// 「29 × 29」这种不带词的写法，所以不必再给格式串。
	Version, Modules, Bytes string
	// Copy 是每行末尾那颗钮的字。
	Copy string
	// TooLong 是编不下那一句，Hint 是那句关于留白与扫描的交代。
	TooLong, Hint string
}

// QRTool 把 text 编成二维码画出来，并按 level 那一档读出版本、模块数与字节数。
//
// 两个指针都归宿主：文本是要印出去的那一串，档位是打印机与手机能接受多密的码，
// 都不是这一件能替人定的。读数与图全是现算的，一个字都不写回输入格。
func QRTool(label string, text *string, level *int, o QRToolOptions) ui.Element {
	if label == "" || text == nil || level == nil {
		panic(fmt.Sprintf("tmaitools: QRTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Text")
	word(&o.Level, "Error correction")
	word(&o.Alt, "QR code")
	word(&o.Version, "Version")
	word(&o.Modules, "Modules")
	word(&o.Bytes, "Bytes")
	word(&o.Copy, "Copy")
	word(&o.TooLong, "too long to encode at that level")
	// Hint 不给默认（口径同其余各件）：那一句是「怎么印才扫得出」的领域交代，
	// 空着就是不画那一行，由宿主决定要不要说。

	*level = qrLevelClamp(*level)
	src := kit.MirrorPtr(text)
	sel := kit.MirrorPtr(level)
	bad := ui.NewSignal("")

	// 报错只在事件里写（口径同 LRC、BCD）：两句合用一颗信号，因为图与数本来就出自
	// 同一次编码，编不下时该说的只有「这一档装不住这么多字」。
	ask := func(v string, lv int) string {
		if blank(v) {
			return ""
		}
		if _, err := qrEncode(v, lv); err != nil {
			return o.TooLong
		}
		return ""
	}
	ui.Watch(src.Get, func(v, _ string) { bad.Set(ask(v, sel.Peek())) })
	ui.Watch(sel.Get, func(lv, _ int) { bad.Set(ask(src.Peek(), lv)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			face(o.Level, func() {
				picker("tmaitools-qr-level", qrLevelNames, qrLevels, sel,
					func(v int) { sel.Set(qrLevelClamp(v)) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.MaxLines(2), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 图与三行读数出自同一次编码：分开编码就会出现「换了档，图还是上一档那张」。
			// 一格一个数，所以两格一起现问（getter 只回一个值，包成一对）。
			// 空文本不编码——空串也画得出一张码，但它不是任何人的内容，
			// 摆在面板上只是一块没用的白斑。
			ui.DynamicOn(func() qrAsking { return qrAsking{src.Get(), sel.Get()} },
				func(p qrAsking) {
					if blank(p.text) {
						return
					}
					plate, err := qrEncode(p.text, p.level)
					if err != nil || plate == nil {
						return
					}
					qrFigure(plate, o)
					paneColumn(1, func() {
						readout(o.Version, func() string { return strconv.Itoa(plate.version) }, o.Copy)
						readout(o.Modules, func() string {
							return fmt.Sprintf("%d × %d", plate.modules, plate.modules)
						}, o.Copy)
						readout(o.Bytes, func() string { return strconv.Itoa(plate.bytes) }, o.Copy)
					})
				})
		})
	})
	return root
}

// qrFigure 画那张放大好的码。
//
// 方块边长按位图自己的像素数来，而不是塞进一个定死的框里拉伸：非整数倍的缩放会让
// 模块边界糊成灰带，而那正是解不出一张码最常见的原因。底色是白的、码是黑的，
// 不跟主题走——深色底配浅色码大多数扫码软件不认，颜色对比也是它能不能被读出来的事。
//
// 边框只是给浅色主题画出一条边界，不承担语义；无障碍名与 tooltip 都是 Alt 那一句，
// 读屏的人由此知道这块画的是一个码（图标规范 A 档要的就是这条）。
func qrFigure(plate *qrPlate, o QRToolOptions) {
	t := ui.Untrack(ui.Current().Theme)
	side := float32((plate.modules + 2*qrMargin) * plate.scale)
	ui.Box().Key("qr").Label(o.Alt).Tooltip(o.Alt).
		Style(s.Width(side), s.Height(side), s.Shrink(0), s.Background(s.Color{
			R: 255, G: 255, B: 255, A: 255,
		}), s.BorderWidth(1), s.BorderColor(t.Border)).
		Children(func() {
			ui.Image(ui.NewBitmap(plate.img))
		})
}
