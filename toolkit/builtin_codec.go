package toolkit

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/code"
	"github.com/barryzxy/iotgo-mygo/tmaitools"
)

// 这一放剩下三节：编码、文本与模式、摘要与时间。与 builtin_numbers.go 同一条理由——
// builtin.go 只管拼目录，条目各自成节，同包内可见，行为不变。

// encodingSection 是「编码」那一节的四件：Base64、URL 百分号编码、JSON 排版、色值写法。
func encodingSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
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
			// 色值排在这一节末尾：它与上面三件做的是同一件事——同一份数据换一种写法读，
			// 只不过那份数据是一个颜色。它自己占 draft.color，不借草稿字：一个颜色
			// 与一串字互相盖掉，两边都读不出对方在讲什么。
			{
				ID: "color", Name: tr("Color"),
				Description: tr("Read one color as hex, rgb(), hsl() and relative luminance."),
				Icon:        "palette",
				Keywords:    []string{"color", "colour", "hex", "rgb", "rgba", "hsl", "css", "swatch", "palette", "contrast", "luminance"},
				Build: func() {
					tmaitools.ColorTool(tr("Color"), &draft.color, tmaitools.ColorToolOptions{
						Input: tr("Hex or rgb()"), Swatch: tr("Color"), Luminance: tr("Luminance"),
						// Hex、RGB、HSL、CSS、Alpha 留默认：那五个是两边同写的缩写，
						// 过一遍钩子只会多出为「原样」而立的词条（口径同 BCD、CRC）。
						Copy: tr("Copy"), Bad: tr("not a color I can read"),
						Hint: tr("Accepts #rgb, #rgba, #rrggbb, #rrggbbaa and rgb()/rgba()."),
					})
				},
			},
		},
	}
}

// textSection 是「文本与模式」那一节的四件：正则测试、大小写互转、ASCII 表、中文大写金额。
func textSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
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
			// 大小写那一件与 URL、Base64 共用 draft.text：同一份草稿换一种写法读，
			// 而它五行全是读数、一个字都不写回，改不掉人敲进去的原话。
			{
				ID: "letter-case", Name: tr("Letter case"),
				Description: tr("Read the same text upper, lower, swapped, titled and sentence-cased."),
				Icon:        "a-large-small",
				Keywords:    []string{"case", "upper", "lower", "uppercase", "lowercase", "title case", "capitalize", "swap case"},
				Build: func() {
					tmaitools.CaseTool(tr("Letter case"), &draft.text, tmaitools.CaseToolOptions{
						Input: tr("Text"), Upper: tr("UPPER"), Lower: tr("lower"),
						Swap: tr("Swap"), Title: tr("Title"), Sentence: tr("Sentence"),
						Copy: tr("Copy"),
					})
				},
			},
			// ASCII 表紧跟大小写那件：一件讲字母怎么写，一件讲字符是哪一号——查线路上的
			// 那颗字节的人，往往刚从上一件那串字里抬起头。名字不过钩子：ASCII 中英同写。
			{
				ID: "ascii", Name: "ASCII",
				Description: tr("Spread one code point into decimal, hex, its bits, glyph and abbreviation."),
				Icon:        "type",
				Keywords:    []string{"ascii", "character", "code point", "control char", "caret", "escape", "ctrl", "table"},
				Build: func() {
					tmaitools.AsciiTool("ASCII", &draft.ascii, &draft.asciiMode, tmaitools.AsciiToolOptions{
						Input: tr("Code"), CharInput: tr("Character"),
						// 档位标题取「Direction」而不是进制那件的「Read as」：同一个英文键在两处
						// 要译成两句不同的话（那里是「读取进制」，这里是「方向」），宿主一张词表办不到。
						Mode:   tr("Direction"),
						ByCode: tr("Number → character"), ByChar: tr("Character → number"),
						Decimal: tr("Dec"), Hex: tr("Hex"), Binary: tr("Bin"),
						Character: tr("Char"), Name: tr("Name"), Printable: tr("printable"),
						Grid: tr("Control codes"), Copy: tr("Copy"),
						Bad:  tr("not a code (0–127, or 0x 0b 0o)"),
						Many: tr("one character only"),
						Wide: tr("beyond ASCII (0–127)"),
						Hint: tr("The number box takes 27, 0x1B or U+001B; the character box takes one glyph."),
					})
				},
			},
			// 大写金额另立 draft.amount：这一件要的是「一眼看得出角分」的那串数，
			// 借 draft.text 那句 Hello 进去只会先看见一行报错。
			{
				ID: "cn-amount", Name: tr("Chinese uppercase figures"),
				Description: tr("Write a number as the amount on an invoice, and digit by digit."),
				Icon:        "coins",
				Keywords:    []string{"amount", "currency", "invoice", "rmb", "cny", "capital numerals", "大写", "壹贰叁"},
				Build: func() {
					tmaitools.CNAmountTool(tr("Chinese uppercase figures"), &draft.amount, tmaitools.CNAmountToolOptions{
						Input: tr("Number"), Amount: tr("Amount"), Digits: tr("Digits"),
						Copy: tr("Copy"), Bad: tr("not a number to read"),
						Hint: tr("Rounded to the fen; up to 12 digits before the point."),
					})
				},
			},
		},
	}
}

// digestSection 是「摘要与时间」那一节的两件。它要多收一个 o：Unix 时间那件的
// 长日期与「距今多久」是排版而不是查词，只能从 Options 直接递给面板。
func digestSection(o Options, tr translate) tmaitools.Section {
	return tmaitools.Section{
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
	}
}
