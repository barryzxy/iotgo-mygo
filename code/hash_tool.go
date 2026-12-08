package code

import (
	"crypto/sha256"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashToolOptions name the field and the copy button.
type HashToolOptions struct {
	Text, Copy string
}

// hashBlock is one run of a digest, keyed by where it starts so equal runs
// at different places stay separate rows.
type hashBlock struct {
	At   int
	Text string
}

// HashTool shows the SHA-256 of text in blocks; digests cross-fade.
func HashTool(label string, text *string, o HashToolOptions) (root, copy ui.Element) {
	c := ui.Current()
	if label == "" || text == nil {
		panic(fmt.Sprintf("code: HashTool %q needs a label and a bound text", label))
	}
	def(&o.Text, "Text to hash")
	def(&o.Copy, "Copy")
	t := ui.Untrack(c.Theme)
	// 文本归宿主：输入写信号，Watch 把每次编辑搬回 *text。
	textSig := ui.NewSignal(*text)
	ui.Watch(textSig.Get, func(v, _ string) {
		*text = v
	})
	// 摘要由文本决定，切成八字符一块画出来。
	digest := ui.NewMemo(func() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(textSig.Get()))) })
	blocks := ui.NewMemoFunc(func() []hashBlock {
		d := digest.Get()
		out := make([]hashBlock, 0, (len(d)+7)/8)
		for i := 0; i < len(d); i += 8 {
			out = append(out, hashBlock{At: i, Text: d[i : i+8]})
		}
		return out
	}, func(a, b []hashBlock) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("fingerprint", label, func() {
			typography.Bytes(func() int64 { return int64(len(textSig.Get())) }).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			area := ui.TextArea(textSig).Placeholder(o.Text).Lines(2, 5)
			area.Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill))
			area.OnChange(func() { edited("HashTool") })
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1), t.Space(2), t.Space(3)), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(t.Radius)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					// 每块按自己的位置与内容做键：换摘要时旧块退场、新块进场，
					// ContentTransition 让同一块原地交叉淡入。
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Label(digest.Get).Children(func() {
						ui.For(blocks.Get, func(b hashBlock) hashBlock { return b }, func(b hashBlock) {
							ink := s.Palette.Text
							if b.At/8%2 == 1 {
								ink = s.Palette.TextMuted
							}
							ui.Text(b.Text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
						})
					})
				})
				// 点击归 CopyButton：在它身上再挂 OnClick 会把写剪贴板那一段顶掉。
				copy = button.CopyButton(o.Copy, digest)
			})
		})
	})
	return root, copy
}
