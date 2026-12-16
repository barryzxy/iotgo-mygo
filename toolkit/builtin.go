package toolkit

import (
	"github.com/barryzxy/iotgo-mygo/code"
)

// draft 是内置这几件共用的输入台。
//
// 它放在包级而不是页面里：页面随宿主换页重装，用户敲进去的半截文本不该因此清空。
// 代价是整应用共用一份——同仓开两页工具箱会读到同一串字。要各窗独立，或要把值
// 存进配置，就在自己的 Group 里重挂 Build 绑宿主自己的变量；包注释讲的
// 「状态住在目录里」说的就是这件事。
var draft = struct {
	text   string
	encode bool
	json   string
	hash   string
	epoch  int64
}{
	text:   "Hello, toolbox!",
	encode: true,
	json:   `{"vendor":"tmai","port":502,"nodes":[1,2,3]}`,
	hash:   "abc",
	// 起点是个定值而不是 time.Now()：测试与截图不该因为跑在哪一刻而变脸。
	// 真要看此刻，面板上有 Now 那颗。
	epoch: 1700000000,
}

// Builtin 返回目录里自带的那几件，宿主 append 自己的 Group 就能往上加。
//
// 这四块面板直接接 code 包的现成件，一行胶水不写：值绑定与英文默认文案都是它们的
// 既有参数。进制、位掩码、字节序、IEEE754 那些要自己摆控件的计算件不在这里——
// 它们先是某个类目包的一个导出件，接进来只是给它写一条 Tool。
//
// Name 与 Description 是英文：库没有自己的翻译器（见 PageWords）。宿主换语言时
// 遍历一遍改字段，或干脆在自己的 Group 里另立同名工具，把 Builtin 整条不要。
func Builtin() []Group {
	return []Group{{
		ID: "grp-codec", Name: "Codec",
		Sections: []Section{
			{
				ID: "encoding", Name: "Encoding",
				Tools: []Tool{
					{
						ID: "base64", Name: "Base64",
						Description: "Turn text into base64 and back, with the standard alphabet.",
						Icon:        "binary",
						Keywords:    []string{"b64", "encode", "decode", "string to base64"},
						Build: func() {
							code.Base64Tool("Base64", &draft.text, &draft.encode, code.Base64ToolOptions{})
						},
					},
					{
						ID: "json", Name: "JSON format",
						Description: "Indent or minify a JSON document and say whether it parses.",
						Icon:        "braces",
						Keywords:    []string{"json", "pretty", "indent", "minify", "validate", "beautify"},
						Build: func() {
							code.JSONFormat("JSON", &draft.json, code.JSONFormatOptions{})
						},
					},
				},
			},
			{
				ID: "digest-time", Name: "Digest & time",
				Tools: []Tool{
					{
						ID: "sha256", Name: "SHA-256",
						Description: "Hash the text and show the digest in readable blocks.",
						Icon:        "hash",
						Keywords:    []string{"hash", "digest", "sha", "checksum", "sha 256"},
						Build: func() {
							code.HashTool("SHA-256", &draft.hash, code.HashToolOptions{})
						},
					},
					{
						ID: "unix-time", Name: "Unix time",
						Description: "Convert between epoch seconds and a UTC date.",
						Icon:        "clock",
						Keywords:    []string{"epoch", "timestamp", "utc", "ctime", "time stamp"},
						Build: func() {
							code.UnixTime("Unix time", &draft.epoch, code.UnixTimeOptions{})
						},
					},
				},
			},
		},
	}}
}
