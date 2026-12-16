package toolkit

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/code"
	"github.com/barryzxy/iotgo-mygo/tmaitools"
)

// draft 是内置这几件共用的输入台。
//
// 它放在包级而不是页面里：页面随宿主换页重装，用户敲进去的半截文本不该因此清空。
// 代价是整应用共用一份——同仓开两页工具箱会读到同一串字。要各窗独立，或要把值
// 存进配置，就在自己的 Group 里重挂 Build 绑宿主自己的变量；包注释讲的
// 「状态住在目录里」说的就是这件事。
var draft = struct {
	text    string
	encode  bool
	json    string
	hash    string
	epoch   int64
	frame   string
	crc     int
	url     int
	pattern string
	subject string
}{
	text:   "Hello, toolbox!",
	encode: true,
	json:   `{"vendor":"tmai","port":502,"nodes":[1,2,3]}`,
	hash:   "abc",
	// 起点是个定值而不是 time.Now()：测试与截图不该因为跑在哪一刻而变脸。
	// 真要看此刻，面板上有 Now 那颗。
	epoch: 1700000000,
	// 那一串正是上面 text 的字节：一眼能对出「dump 的就是这句话」。
	frame: "48 65 6c 6c 6f 2c 20 74 6f 6f 6c 62 6f 78 21 0a",
	// 挑 Modbus 那一档开局：这帧字节本来就是从串口那条线上捞来的东西。
	crc: 3,
	// 正则那两样不借 draft.text：RegexTester 把两个框的编辑写回宿主，共用一份草稿
	// 就等于让人试个正则改掉原话。初值挑的是能显出两个捕获组的串。
	pattern: `(\w+)=(\w+)`,
	subject: "vendor=tmai port=502 nodes=3",
}

// nums 是「数字与位」那几件共用的草稿值。
//
// 和 draft 同一条理由放在包级：换页重装不该把用户算到一半的数丢掉。初值挑的都是
// 一眼能对上的数——4660 是 0x1234，0x12345678 摆成大小端一眼看得出换了几个字节，
// 10 的单精度位串是 41200000。定值而不是随机或当前时间，测试与截图才不会变脸。
var nums = struct {
	radix  uint64
	base   int
	mask   uint32
	endian uint64
	width  int
	float  float32
}{
	radix:  4660,
	base:   10,
	mask:   0x2A00,
	endian: 0x12345678,
	width:  32,
	float:  10,
}

// Options 是宿主拼这份目录时要交回来的几样，零值可用：三样都不填就是英文原样的目录。
//
// T 是主要的那一个。目录里每一句给人看的话——分类名、分节名、工具名与说明、各件面板
// 的字段标题、按钮、报错句——都过一遍它，宿主递自己的 i18n.T 进来，整扇工具箱就跟着
// 语言走。库不自带翻译器，也不留一处包级钩子：换语言是宿主重建那一页，而不是让库记住
// 「此刻说什么话」（口径同 tmaitools.PageWords 与 software.Words）。
//
// 只有两处不是查词而是排版，T 够不着，所以另立字段：Unix 时间那一件的长日期与「距今
// 多久」。Go 的 layout 认得 Monday 与 2 January，认不得「星期一」与「1月2日」，把整句
// 塞进 T 只会翻出一串解析不回去的格式符。留 nil 就用库自己的英文排版。
//
// 钩子答出一句空字，也当作「这句没译」而用回原文：目录里有几处把译文交给控件当无障碍名，
// 而那几个件宁可看见英文也不能看见空白。
type Options struct {
	T        func(text string) string
	LongDate func(t time.Time) string
	Since    func(now, at time.Time) string
}

// Builtin 返回目录里自带的那十二件，可直接喂给 tmaitools.Page。目录拼在这一层，
// 是因为它要把两处的件放在一起：
//
// Numbers & bits 那六件（进制、位掩码、字节序、IEEE 754、hex dump、CRC）连同
// URL 百分号编码，转调 tmaitools 里那些自摆的计算面板；Base64、JSON、SHA-256、
// Unix 时间、正则测试直接接 code 包的现成件，一行胶水不写——值绑定都是它们的既有参数。
// tmaitools 与 code 同层，彼此够不到，所以这份拼合只能站在 tier 6 的这一包里；
// 宿主只想要页面的那三栏，直接 import tmaitools 自己拼 Group 也可以。
// 值住在上面的 draft 与 nums 里——hex dump 与 CRC 共用 draft.frame：前者把那串字节
// 摊开给人看，后者给它算一个校验值，两件说的是同一份进料；URL 与 Base64 共用
// draft.text，同一份草稿字换一种编法，而 URL 件只读不写回，不会改掉人敲进去的原话。
// 正则那一件是 code 的 RegexTester，它把两个框都写回宿主，所以配了独立的草稿字。
//
// 每一句话都过一遍 o.T，所以宿主只要递进自己的 T() 就不必再遍历字段补翻译。两处例外
// 是有意留白：Keywords 只喂搜索，中英两边都该按英文别名搜得着，而 Name 已经跟着语言
// 换了；Base64、JSON、CRC、URL、ASCII、SHA-256、IEEE 754 这些专名两桌写的是同一串，
// 过一遍钩子只会多出为「原样」而立的词条。
func Builtin(o Options) []tmaitools.Group {
	tr := func(text string) string {
		if o.T == nil {
			return text
		}
		if got := o.T(text); got != "" {
			return got
		}
		return text
	}
	return []tmaitools.Group{{
		ID: "grp-codec", Name: tr("Codec"),
		Sections: []tmaitools.Section{
			{
				ID: "numbers", Name: tr("Numbers & bits"),
				Tools: []tmaitools.Tool{
					{
						ID: "radix", Name: tr("Base converter"),
						Description: tr("Type a number in any radix and read it back in the other three."),
						Icon:        "calculator",
						Keywords:    []string{"radix", "hex", "decimal", "binary", "octal", "base 16", "number system"},
						Build: func() {
							tmaitools.RadixTool(tr("Radix"), &nums.radix, &nums.base, tmaitools.RadixToolOptions{
								Input: tr("Value"), Choice: tr("Read as"),
								Decimal: tr("Dec"), Hex: tr("Hex"), Binary: tr("Bin"), Octal: tr("Oct"),
								Copy: tr("Copy"), Bad: tr("not a whole number in this radix"),
							})
						},
					},
					{
						ID: "bitmask", Name: tr("Bit mask"),
						Description: tr("Flip single bits of a mask and read the whole thing as hex or decimal."),
						Icon:        "list-checks",
						Keywords:    []string{"mask", "flags", "bits", "bit field", "register", "and or"},
						Build: func() {
							tmaitools.BitmaskTool(tr("Mask"), &nums.mask, 16, nil, tmaitools.BitmaskToolOptions{
								Grid: tr("Mask"), Bit: tr("bit"), Clear: tr("Clear"), Fill: tr("Fill"),
								Copy: tr("Copy"), Binary: tr("Bin"), Hex: tr("Hex"), Decimal: tr("Dec"),
							})
						},
					},
					{
						ID: "endian", Name: tr("Byte order"),
						Description: tr("Lay a word's bytes out big, little, and the two middle-order swaps."),
						Icon:        "arrow-right-left",
						Keywords:    []string{"endianness", "big endian", "little endian", "byte swap", "word swap", "ntohl"},
						// Hint 留空：那排字节本来就带 A B C D 的格名，补一句中文说明反而把面板撑高。
						Build: func() {
							tmaitools.EndianTool(tr("Endian"), &nums.endian, &nums.width, tmaitools.EndianToolOptions{
								Input: tr("Value"), Width: tr("Width"), Bytes: tr("Bytes"), Byte: tr("Byte"),
								Copy: tr("Copy"), Bad: tr("not a hex number"), Wide: tr("too many bytes for this word"),
							})
						},
					},
					{
						ID: "ieee754", Name: "IEEE 754",
						Description: tr("Spread a float32 into its sign, exponent and fraction bits."),
						Icon:        "superscript",
						Keywords:    []string{"float", "single precision", "f32", "exponent", "mantissa", "nan", "ieee"},
						Build: func() {
							tmaitools.IEEE754Tool("IEEE 754", &nums.float, tmaitools.IEEE754ToolOptions{
								Input: tr("Decimal"), Bits: tr("Bits"), Sign: tr("Sign"),
								Exponent: tr("Exp"), Fraction: tr("Frac"), Hex: tr("Hex"),
								Power: tr("Power"), Value: tr("Value"), Class: tr("Class"),
								Clear: tr("Clear"), Fill: tr("Fill"), Copy: tr("Copy"), Bad: tr("not a number"),
								// 分类是五档定值，过一遍钩子就都有了中文名；NaN 是两边同写的专名，
								// 递进钩子只会逼宿主为「原样」立一条词条。
								FormatClass: func(k tmaitools.IEEEClass) string {
									if k == tmaitools.IEEENaN {
										return k.String()
									}
									return tr(k.String())
								},
							})
						},
					},
					{
						ID: "hex-dump", Name: tr("Hex dump"),
						Description: tr("Lay a byte frame out as offset, hex pairs and printable text."),
						Icon:        "table-2",
						Keywords:    []string{"hexdump", "hex dump", "bytes", "frame", "raw", "ascii", "offset"},
						// ASCII 与 Columns 留默认：前者是专名，后者是版式不是话。
						Build: func() {
							tmaitools.HexDumpTool(tr("Hex dump"), &draft.frame, tmaitools.HexDumpToolOptions{
								Input: tr("Hex"), Rows: tr("Dump"), Bytes: tr("Bytes"), Frame: tr("Frame"),
								Copy: tr("Copy"), Empty: tr("Nothing to dump yet"), Bad: tr("not a hex byte string"),
							})
						},
					},
					{
						ID: "crc", Name: "CRC",
						Description: tr("Checksum a frame with six wired CRC variants, on paper and on wire."),
						Icon:        "scan-line",
						Keywords:    []string{"crc", "checksum", "modbus", "ccitt", "crc32", "polynomial", "reflect"},
						Build: func() {
							tmaitools.CRCTool("CRC", &draft.frame, &draft.text, &draft.crc, tmaitools.CRCToolOptions{
								Input: tr("Hex"), Plain: tr("Text"), Use: tr("Use as hex"), Choice: tr("Algorithm"),
								Decimal: tr("Decimal"), Wire: tr("On wire"), Copy: tr("Copy"),
								Bad: tr("not a hex byte string"), Empty: tr("Type bytes to checksum"),
							})
						},
					},
				},
			},
			{
				ID: "encoding", Name: tr("Encoding"),
				Tools: []tmaitools.Tool{
					{
						ID: "base64", Name: "Base64",
						Description: tr("Turn text into base64 and back, with the standard alphabet."),
						Icon:        "binary",
						Keywords:    []string{"b64", "encode", "decode", "string to base64"},
						Build: func() {
							code.Base64Tool("Base64", &draft.text, &draft.encode, code.Base64ToolOptions{
								Encode: tr("Encode"), Decode: tr("Decode"),
								Invalid: tr("invalid base64"), YourText: tr("Text"), Copy: tr("Copy"),
							})
						},
					},
					{
						ID: "url-encode", Name: tr("URL escape"),
						Description: tr("Percent-escape a query value or a whole URL, and read an escaped one back."),
						Icon:        "globe",
						Keywords:    []string{"url", "percent", "escape", "uri", "query string", "encodeuri"},
						Build: func() {
							tmaitools.URLTool("URL", &draft.text, &draft.url, tmaitools.URLToolOptions{
								Input: tr("Text"), Mode: tr("Direction"), Encode: tr("Encode"), Decode: tr("Decode"),
								Component: tr("Query value"), Whole: tr("Whole URL"), Decoded: tr("Decoded"),
								Copy: tr("Copy"), Bad: tr("a % must be followed by two hex digits"),
							})
						},
					},
					{
						ID: "json", Name: tr("JSON format"),
						Description: tr("Indent or minify a JSON document and say whether it parses."),
						Icon:        "braces",
						Keywords:    []string{"json", "pretty", "indent", "minify", "validate", "beautify"},
						Build: func() {
							code.JSONFormat("JSON", &draft.json, code.JSONFormatOptions{
								Format: tr("Format"), Minify: tr("Minify"), Valid: tr("Valid"), Invalid: tr("Invalid"),
								FormatError: func(err error) string {
									return fmt.Sprintf(tr("invalid JSON: %s"), err)
								},
							})
						},
					},
				},
			},
			{
				ID: "text", Name: tr("Text & pattern"),
				Tools: []tmaitools.Tool{
					{
						ID: "regex", Name: tr("Regex tester"),
						Description: tr("Type a pattern over a sample and read the spans and capture groups."),
						Icon:        "regex",
						Keywords:    []string{"regex", "regexp", "pattern", "match", "capture group", "grep"},
						Build: func() {
							code.RegexTester(tr("Regex"), &draft.pattern, &draft.subject, code.RegexTesterOptions{
								Pattern: tr("Pattern"), Text: tr("Text"), Empty: tr("Type some text"),
								Invalid: tr("Invalid"), Matches: tr("%d matches"),
								FormatError: func(err error) string {
									return fmt.Sprintf(tr("bad pattern: %s"), err)
								},
							})
						},
					},
				},
			},
			{
				ID: "digest-time", Name: tr("Digest & time"),
				Tools: []tmaitools.Tool{
					{
						ID: "sha256", Name: "SHA-256",
						Description: tr("Hash the text and show the digest in readable blocks."),
						Icon:        "hash",
						Keywords:    []string{"hash", "digest", "sha", "checksum", "sha 256"},
						Build: func() {
							code.HashTool("SHA-256", &draft.hash, code.HashToolOptions{
								Text: tr("Text to hash"), Copy: tr("Copy"),
							})
						},
					},
					{
						ID: "unix-time", Name: tr("Unix time"),
						Description: tr("Convert between epoch seconds and a UTC date."),
						Icon:        "clock",
						Keywords:    []string{"epoch", "timestamp", "utc", "ctime", "time stamp"},
						Build: func() {
							code.UnixTime(tr("Unix time"), &draft.epoch, code.UnixTimeOptions{
								Epoch: tr("Unix seconds"), Date: tr("Date (UTC)"),
								BadNumber: tr("not a whole number"),
								// 那句提示里的格式串由库给，宿主只译「请按……来写」这一层，
								// 免得把 layout 抄第二份到目录里来。
								BadDate:     fmt.Sprintf(tr("use %s"), "2006-01-02 15:04:05"),
								Now:         tr("Now"),
								FormatLong:  o.LongDate,
								FormatSince: o.Since,
							})
						},
					},
				},
			},
		},
	}}
}
