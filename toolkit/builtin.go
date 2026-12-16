package toolkit

import (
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

// Builtin 返回目录里自带的那十二件，可直接喂给 tmaitools.Page。目录拼在这一层，
// 是因为它要把两处的件放在一起：
//
// Numbers & bits 那六件（进制、位掩码、字节序、IEEE 754、hex dump、CRC）连同
// URL 百分号编码，转调 tmaitools 里那些自摆的计算面板；Base64、JSON、SHA-256、
// Unix 时间、正则测试直接接 code 包的现成件，一行胶水不写——值绑定与英文默认文案
// 都是它们的既有参数。
// tmaitools 与 code 同层，彼此够不到，所以这份拼合只能站在 tier 6 的这一包里；
// 宿主只想要页面的那三栏，直接 import tmaitools 自己拼 Group 也可以。
// 值住在上面的 draft 与 nums 里——hex dump 与 CRC 共用 draft.frame：前者把那串字节
// 摊开给人看，后者给它算一个校验值，两件说的是同一份进料；URL 与 Base64 共用
// draft.text，同一份草稿字换一种编法，而 URL 件只读不写回，不会改掉人敲进去的原话。
// 正则那一件是 code 的 RegexTester，它把两个框都写回宿主，所以配了独立的草稿字。
//
// Name 与 Description 是英文：库没有自己的翻译器（见 tmaitools.PageWords）。宿主换
// 语言时遍历一遍改字段，或干脆在自己的 Group 里另立同名工具，把 Builtin 整条不要。
func Builtin() []tmaitools.Group {
	return []tmaitools.Group{{
		ID: "grp-codec", Name: "Codec",
		Sections: []tmaitools.Section{
			{
				ID: "numbers", Name: "Numbers & bits",
				Tools: []tmaitools.Tool{
					{
						ID: "radix", Name: "Base converter",
						Description: "Type a number in any radix and read it back in the other three.",
						Icon:        "calculator",
						Keywords:    []string{"radix", "hex", "decimal", "binary", "octal", "base 16", "number system"},
						Build: func() {
							tmaitools.RadixTool("Radix", &nums.radix, &nums.base, tmaitools.RadixToolOptions{})
						},
					},
					{
						ID: "bitmask", Name: "Bit mask",
						Description: "Flip single bits of a mask and read the whole thing as hex or decimal.",
						Icon:        "list-checks",
						Keywords:    []string{"mask", "flags", "bits", "bit field", "register", "and or"},
						Build: func() {
							tmaitools.BitmaskTool("Mask", &nums.mask, 16, nil, tmaitools.BitmaskToolOptions{})
						},
					},
					{
						ID: "endian", Name: "Byte order",
						Description: "Lay a word's bytes out big, little, and the two middle-order swaps.",
						Icon:        "arrow-right-left",
						Keywords:    []string{"endianness", "big endian", "little endian", "byte swap", "word swap", "ntohl"},
						Build: func() {
							tmaitools.EndianTool("Endian", &nums.endian, &nums.width, tmaitools.EndianToolOptions{})
						},
					},
					{
						ID: "ieee754", Name: "IEEE 754",
						Description: "Spread a float32 into its sign, exponent and fraction bits.",
						Icon:        "superscript",
						Keywords:    []string{"float", "single precision", "f32", "exponent", "mantissa", "nan", "ieee"},
						Build: func() {
							tmaitools.IEEE754Tool("IEEE 754", &nums.float, tmaitools.IEEE754ToolOptions{})
						},
					},
					{
						ID: "hex-dump", Name: "Hex dump",
						Description: "Lay a byte frame out as offset, hex pairs and printable text.",
						Icon:        "table-2",
						Keywords:    []string{"hexdump", "hex dump", "bytes", "frame", "raw", "ascii", "offset"},
						Build: func() {
							tmaitools.HexDumpTool("Hex dump", &draft.frame, tmaitools.HexDumpToolOptions{})
						},
					},
					{
						ID: "crc", Name: "CRC",
						Description: "Checksum a frame with six wired CRC variants, on paper and on wire.",
						Icon:        "scan-line",
						Keywords:    []string{"crc", "checksum", "modbus", "ccitt", "crc32", "polynomial", "reflect"},
						Build: func() {
							tmaitools.CRCTool("CRC", &draft.frame, &draft.text, &draft.crc, tmaitools.CRCToolOptions{})
						},
					},
				},
			},
			{
				ID: "encoding", Name: "Encoding",
				Tools: []tmaitools.Tool{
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
						ID: "url-encode", Name: "URL escape",
						Description: "Percent-escape a query value or a whole URL, and read an escaped one back.",
						Icon:        "globe",
						Keywords:    []string{"url", "percent", "escape", "uri", "query string", "encodeuri"},
						Build: func() {
							tmaitools.URLTool("URL", &draft.text, &draft.url, tmaitools.URLToolOptions{})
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
				ID: "text", Name: "Text & pattern",
				Tools: []tmaitools.Tool{
					{
						ID: "regex", Name: "Regex tester",
						Description: "Type a pattern over a sample and read the spans and capture groups.",
						Icon:        "regex",
						Keywords:    []string{"regex", "regexp", "pattern", "match", "capture group", "grep"},
						Build: func() {
							code.RegexTester("Regex", &draft.pattern, &draft.subject, code.RegexTesterOptions{})
						},
					},
				},
			},
			{
				ID: "digest-time", Name: "Digest & time",
				Tools: []tmaitools.Tool{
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
