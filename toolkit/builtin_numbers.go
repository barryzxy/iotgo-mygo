package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// numbersSection 是目录里「数字与位」那一节的十件。拆成单独一个文件只为给 builtin.go
// 留出加件的空间（包内可见、行为不变）；节名、条目顺序与图标都以 builtin.go 里 Builtin 的
// 文档注释为准，草稿值住在同包的 draft 与 nums 里。
func numbersSection(tr translate) tmaitools.Section {
	return tmaitools.Section{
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
			// 程序员计算器紧跟进制那件：一个管「这数是几」，一个管「这几位在算什么」，
			// 抄手册的人两头都要。它写回三个宿主值，所以配的是 nums 自己那三格，
			// 不与 radix 共用 nums.radix——那会把人刚换算的数按位宽抹掉。
			{
				ID: "prog-calc", Name: tr("Programmer calculator"),
				Description: tr("AND, OR, shift and swap a value as it sits in an 8, 16, 32 or 64 bit field."),
				Icon:        "cpu",
				Keywords:    []string{"bitwise", "and or not", "xor", "shift", "bswap", "two's complement", "signed", "popcount"},
				Build: func() {
					tmaitools.ProgTool(tr("Programmer"), &nums.prog, &nums.progW, &nums.progOp, tmaitools.ProgToolOptions{
						Input: tr("Value"), Width: tr("Width"), Operation: tr("Operation"),
						Operand: tr("Operand"), ShiftBy: tr("Shift by"),
						Hex: tr("Hex"), Decimal: tr("Dec"), Binary: tr("Bin"), Signed: tr("Signed"),
						Result: tr("Result"), Pop: tr("%d bits set"), Copy: tr("Copy"),
						Bad:  tr("not a number (0x hex, 0b binary, 0o octal)"),
						Hint: tr("Shifts are masked on both ends; a negative goes in as two's complement."),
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
			// 网段计算紧跟位掩码那件：两件事其实是同一个动作——把一条掩码按位摊开，
			// 再看它圈住了哪些地址。它另用 draft.ip 而不是借草稿字，因为那格吃的是
			// 点分地址，喂进一句 Hello 只会先读到一行报错。
			{
				ID: "cidr", Name: tr("CIDR block"),
				Description: tr("Read an address and a prefix as the block it sits in, mask and wildcard alike."),
				Icon:        "router",
				Keywords:    []string{"subnet", "netmask", "cidr", "wildcard", "broadcast", "prefix", "dhcp range"},
				Build: func() {
					tmaitools.CIDRTool("CIDR", &draft.ip, &draft.prefix, tmaitools.CIDRToolOptions{
						Input: tr("IPv4 address"), Prefix: tr("Prefix"), Notation: tr("CIDR"),
						Mask: tr("Netmask"), Network: tr("Network"), Broadcast: tr("Broadcast"),
						Wildcard: tr("Wildcard"), First: tr("First host"), Last: tr("Last host"),
						Hosts: tr("%d addresses, %d usable"), Copy: tr("Copy"),
						Bad:   tr("not a dotted IPv4 address"),
						Split: tr("put the /prefix in its own box"),
						Wide:  tr("write 0 to 32 here"),
						Small: tr("a /31 links two hosts, a /32 is the one address"),
						Hint:  tr("An address outside the block is still read as given."),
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
			// BCD 与 varint 排在浮点之后、hex dump 之前：三件都在「一串字节 ↔ 一个数」
			// 之间来回，而下面那两件是把整帧摊开与校验，进料正是这里算出来的字节。
			// 名字不过钩子：BCD 与 Varint 中英两边写的是同一串，理由同 CRC、SHA-256。
			{
				ID: "bcd", Name: "BCD",
				Description: tr("Pack decimal digits into bytes and read packed bytes back as digits."),
				Icon:        "list-ordered",
				Keywords:    []string{"bcd", "packed decimal", "binary coded decimal", "half byte", "nybble", "display digits"},
				Build: func() {
					tmaitools.BCDTool("BCD", &draft.bcd, &draft.bcdMode, tmaitools.BCDToolOptions{
						Input: tr("Hex"), Numbers: tr("Decimal"), Mode: tr("Direction"),
						Decode: tr("BCD → decimal"), Encode: tr("decimal → BCD"),
						Digits: tr("Digits"), Bytes: tr("Bytes"), Copy: tr("Copy"),
						Bad:       tr("not a hex byte string"),
						Illegal:   tr("a BCD digit is above 9"),
						NotDigits: tr("only decimal digits here"),
						Hint:      tr("Two digits to a byte, the high half first; an odd count is padded on the left."),
					})
				},
			},
			{
				ID: "varint", Name: "Varint",
				Description: tr("Read a variable length integer out of a byte string, or write one into it."),
				Icon:        "variable",
				Keywords:    []string{"varint", "protobuf", "leb128", "variable length", "continuation bit", "base 128"},
				Build: func() {
					tmaitools.VarintTool("Varint", &draft.varint, &draft.varintMode, tmaitools.VarintToolOptions{
						Input: tr("Hex"), Numbers: tr("Decimal"), Mode: tr("Direction"),
						Decode: tr("varint → number"), Encode: tr("number → varint"),
						Value: tr("Value"), Bytes: tr("Bytes"), Copy: tr("Copy"),
						Used:      tr("%d bytes"),
						Left:      tr("%d left over"),
						Bad:       tr("not a hex byte string"),
						NotNumber: tr("not a whole number"),
						Truncated: tr(`the last byte still says "more coming"`),
						Overflow:  tr("that number needs more than 64 bits"),
						Hint:      tr("The low seven bits are the number; the high bit says more bytes follow."),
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
	}
}
