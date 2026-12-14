package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IPFieldOptions 调整 IPField。
type IPFieldOptions struct {
	// Label、Placeholder 与 Error 是调用方给的文案。
	Label, Placeholder, Error string
}

// IPField 编辑四个八位组，并校验各自的区间。
func IPField(value *string, o IPFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: IPField needs a value")
	}
	if o.Label == "" {
		o.Label = "IP address"
	}
	if o.Placeholder == "" {
		o.Placeholder = "192.168.0.1"
	}
	if o.Error == "" {
		o.Error = "Each octet must be 0 through 255."
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	// pendingCaret 存着「等字段拿到分组后的文本就把插入符放到这里」的位置；
	// -1 表示没有在等的事。
	pendingCaret := ui.NewSignal[int](-1)
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Placeholder(o.Placeholder)
		in.Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		// 给数字分组会连带挪动它所处的文本里的插入符。插入符只能等字段
		// 真的拿到了分组后的文本才挪，那是它自己的绑定做的；这个 watch 在其后
		// 建立，因此接着跑。
		ui.Watch(sig_value.Get, func(text, was string) {
			if at := pendingCaret.Peek(); at >= 0 && at <= len(text) {
				in.SetTextSelection(at, at)
				pendingCaret.Set(-1)
			}
		})
		wireChanged(root, in, func() {
			formatted := formatIPv4(sig_value.Get())
			if formatted != sig_value.Get() {
				sig_value.Set(formatted)
				pendingCaret.Set(len(formatted))
			}
		})
		// 只有已经输了字而又不是个地址时，那句错误才站着。
		ui.Show(func() bool {
			text := sig_value.Get()
			return text != "" && !validIPv4(text)
		}, func() {
			kit.Arrive(ui.Text(o.Error).Style(style.TextColor(style.Palette.Danger), style.FontSize(t.Rem(0.85))), style.Transform{}, 0)
		})
	})
}

// formatIPv4 给数字分组，并保留敲下去的八位组边界。
func formatIPv4(s string) string {
	if strings.Contains(s, ".") {
		parts := strings.Split(s, ".")
		var octets []string
		for _, part := range parts {
			digits := asciiDigits(part)
			for len(digits) > 3 && len(octets) < 3 {
				octets = append(octets, digits[:3])
				digits = digits[3:]
			}
			octets = append(octets, digits)
		}
		if len(octets) > 4 {
			octets = octets[:4]
		}
		return strings.Join(octets, ".")
	}
	digits := asciiDigits(s)
	if len(digits) > 12 {
		digits = digits[:12]
	}
	var parts []string
	for len(digits) > 3 && len(parts) < 3 {
		parts = append(parts, digits[:3])
		digits = digits[3:]
	}
	if digits != "" {
		parts = append(parts, digits)
	}
	return strings.Join(parts, ".")
}

// validIPv4 检查四个八位组各自在不在区间内。
func validIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			return false
		}
	}
	return true
}
