package toolkit

import "github.com/barryzxy/iotgo-mygo/tmaitools"

// proto 是「协议与总线」那五件共用的草稿值。
//
// 与 draft、nums、parts、signals、heat、copper 同一条理由放在包级：换页重装不该把人查到
// 一半的那一码、那一帧、那一串主题丢掉。
//
// 初值挑的是同一条链路上的前后两帧：功能码开局就摆 0x83（十进制 131），因为这一件最该被
// 看见的正是「高位是异常响应而不是新码」；异常那件配 03 与 02，回帧读出来就是 83 02——
// 与上一件那一个字节是同一帧，人往下翻时看得见两件事接得上。
//
// LRC 那两格填成同一帧的正反两面：载荷 01 03 00 00 00 02 算出 FA，第二格粘的就是
// :010300000002FA，开局就让人看见「对得上」那一句长什么样，而不是先撞一次报错。
//
// 主题与过滤器各填一格、且让过滤器命中主题：三层的 home/+/temperature 既数得出层数，
// 又用掉一颗 +，比 home/# 多说明一件事。节点 ID 挑 ns=2;s=，因为它同时有命名空间与
// 一个带点的字符串值——i=42 那种一眼就看完，看不出这一件在拆什么。
var proto = struct {
	fc     int
	exFC   int
	ex     int
	hex    string
	frame  string
	topic  string
	filter string
	nid    string
}{
	fc: 131,
	// 异常那件不复用上面那一个 131：宿主存的是「帧里那个字节」，而这一件吃的是
	// 失败的功能码本身（不带高位），填 131 会让回帧首字节读成 0xFF。
	exFC:  3,
	ex:    2,
	hex:   "01 03 00 00 00 02",
	frame: ":010300000002FA",
	// 主题是要发的那一串（不带通配符），过滤器是订阅那一格（带一颗 +）：两格填反了
	// 开局就会撞上一句「通配符不属于主题」，而那正是这一件要说的事，不该由初值示范错。
	topic:  "home/basement/temperature",
	filter: "home/+/temperature",
	nid:    "ns=2;s=Boiler.Temperature",
}

// mbTerms 把两张表里的每一句话过一遍钩子：功能码的规范名、异常码的规范名与那句成因。
//
// 键是库内那一份原句，值是经宿主换过的说法——查表要的正是「屏上那句中文，抄回去时
// 认得出它是表里哪一行」。缺的档退回原文（mbTerm 那一头判），所以漏一条只是那一句
// 留英文，不会画出一片空白。
//
// 三十来句写成一串 tr("…") 字面量而不是遍历表，是因为宿主那张词表是扫字面量建的：
// tr(row.Name) 这种调用它看不见，中文词条就永远补不上去。代价是表与词表会漂——
// builtin_test.go 里那条遍历两张表的用例就是钉这个的，改了表里的字，那里先红。
func mbTerms(tr translate) map[string]string {
	return map[string]string{
		// 功能码：只收规范里定义的那一圈，厂商自定义段没有名字可译。
		"Read Coils":                    tr("Read Coils"),
		"Read Discrete Inputs":          tr("Read Discrete Inputs"),
		"Read Holding Registers":        tr("Read Holding Registers"),
		"Read Input Registers":          tr("Read Input Registers"),
		"Write Single Coil":             tr("Write Single Coil"),
		"Write Single Register":         tr("Write Single Register"),
		"Read Exception Status":         tr("Read Exception Status"),
		"Diagnostics":                   tr("Diagnostics"),
		"Get Comm Event Counter":        tr("Get Comm Event Counter"),
		"Get Comm Event Log":            tr("Get Comm Event Log"),
		"Write Multiple Coils":          tr("Write Multiple Coils"),
		"Write Multiple Registers":      tr("Write Multiple Registers"),
		"Report Server ID":              tr("Report Server ID"),
		"Mask Write Register":           tr("Mask Write Register"),
		"Read/Write Multiple Registers": tr("Read/Write Multiple Registers"),
		"Read FIFO Queue":               tr("Read FIFO Queue"),
		// 异常码的名字与成因：名字是要抄进文档的术语，成因是要比对现场的那一句。
		"Illegal Function":                              tr("Illegal Function"),
		"Illegal Data Address":                          tr("Illegal Data Address"),
		"Illegal Data Value":                            tr("Illegal Data Value"),
		"Server Device Failure":                         tr("Server Device Failure"),
		"Acknowledge":                                   tr("Acknowledge"),
		"Slave Device Busy":                             tr("Slave Device Busy"),
		"Memory Parity Error":                           tr("Memory Parity Error"),
		"Gateway Path Unavailable":                      tr("Gateway Path Unavailable"),
		"Gateway Target No Response":                    tr("Gateway Target No Response"),
		"this slave has no such function code":          tr("this slave has no such function code"),
		"the address is outside the slave's table":      tr("the address is outside the slave's table"),
		"that value is not allowed for the address":     tr("that value is not allowed for the address"),
		"the slave cannot process the request":          tr("the slave cannot process the request"),
		"a long operation started, no reply is ready":   tr("a long operation started, no reply is ready"),
		"the slave is programming, send it again later": tr("the slave is programming, send it again later"),
		"the programming memory failed its check":       tr("the programming memory failed its check"),
		"the bridge on the way is not ready":            tr("the bridge on the way is not ready"),
		"the remote slave did not answer":               tr("the remote slave did not answer"),
	}
}

// protocolSection 是「协议与总线」那五件：Modbus 的功能码与异常码两张表、ASCII 帧的
// LRC 校验、MQTT 的主题与订阅过滤器，以及 OPC UA 的节点 ID。
//
// 这一节与前八节的区别只在进料：前面那些吃的是手上的元件与板上的尺寸，这里吃的是
// 抓包窗口里那一串字节与配置文件里那一串路径。前四件是一路的三段——同一帧 RTU/ASCII
// 上的码、回帧上的异常码、以及那一行的校验；后两件是别几条总线上「这一串指的是什么」
// 的同一问法。放在一起是因为调试时人就是在这几格之间来回抄。
//
// 两张表里的规范名与成因走 Terms 而不是 Options 字段：那三十来句是表的内容，摊成说法位
// 会把 Options 撑成第二张表（见 mbTerm 上那段）。图标的分工：book-text 说「这是一张表」，
// triangle-alert 说「这是回错的那一帧」，shield-check 说的是校验而不是安全，
// inbox 是订阅那一格收信的地方，list-tree 是浏览树——节点 ID 就是从那里带出来的。
//
// 两排常用钮的标题各写全（Common codes、Common exceptions）而不是共用一个 Common：
// 宿主那张词表一个键只答得出一个意思，而 Common 早被网段那件答成了「常用网段」，
// 撞上去中文界面里功能码那一排就成了常用网段。
func protocolSection(tr translate) tmaitools.Section {
	terms := mbTerms(tr)
	return tmaitools.Section{
		ID: "protocol", Name: tr("Protocols & buses"),
		Tools: []tmaitools.Tool{
			{
				ID: "modbus-fc", Name: tr("Modbus function code"),
				Description: tr("Read a function byte as its name, its data area and how many objects one request carries."),
				Icon:        "book-text",
				Keywords:    []string{"modbus", "function code", "fc", "coil", "register", "holding", "input", "exception", "0x83", "limit", "2000", "125"},
				Build: func() {
					tmaitools.ModbusFcTool(tr("Modbus function code"), &proto.fc,
						tmaitools.ModbusFcToolOptions{
							Code: tr("Function code"), Common: tr("Common codes"),
							Decimal: tr("Decimal"), Byte: tr("Byte"), Name: tr("Name"),
							Area: tr("Data area"), Limit: tr("Per request"),
							Coils: tr("Coils (0x)"), Discrete: tr("Discrete inputs (1x)"),
							InputRegs: tr("Input registers (3x)"), HoldingRegs: tr("Holding registers (4x)"),
							BothRegs: tr("Holding & input registers"), Status: tr("Exception status (2x)"),
							LimitText: tr("%d per request"), BothText: tr("%d read, %d written"),
							Exception: tr("the high bit is set, so this is the exception response of that code"),
							Terms:     terms,
							Copy:      tr("Copy"),
							Bad:       tr("not a byte (3, 03, 0x03)"),
							Undef:     tr("no such function code in the standard"),
							Hint:      tr("65 to 72 and 100 to 110 belong to the manufacturer: the device's own manual outranks this table."),
						})
				},
			},
			{
				ID: "modbus-ex", Name: tr("Modbus exception code"),
				Description: tr("Read a failed code and an exception byte as the reply frame and what usually causes it."),
				Icon:        "triangle-alert",
				Keywords:    []string{"modbus", "exception", "error", "reply", "illegal", "gateway", "busy", "acknowledge", "0x83", "80"},
				Build: func() {
					tmaitools.ModbusExTool(tr("Modbus exception code"), &proto.exFC, &proto.ex,
						tmaitools.ModbusExToolOptions{
							FC: tr("Failed function code"), Ex: tr("Exception code"), Common: tr("Common exceptions"),
							Byte: tr("Byte"), Reply: tr("Reply bytes"), Name: tr("Name"),
							Cause:   tr("Typical cause"),
							Echo:    tr("an ACK comes back as the request itself, same code and same data"),
							Gateway: tr("these two come from the gateway, not from the slave behind it"),
							Terms:   terms,
							Copy:    tr("Copy"),
							Bad:     tr("not a byte (3, 03, 0x03)"),
							Undef:   tr("no such exception code in the standard"),
							Hint:    tr("07 and 09 are reserved and everything from 0x0a up is the vendor's own: the slave's manual outranks this table."),
						})
				},
			},
			{
				ID: "modbus-lrc", Name: tr("Modbus ASCII LRC"),
				Description: tr("Compute the LRC of a payload, or check the one an ASCII frame already carries."),
				Icon:        "shield-check",
				Keywords:    []string{"modbus", "ascii", "lrc", "checksum", "frame", "colon", "crlf", "payload", "rtu", "crc"},
				Build: func() {
					tmaitools.ModbusLrcTool(tr("Modbus ASCII LRC"), &proto.hex, &proto.frame,
						tmaitools.ModbusLrcToolOptions{
							Input: tr("Payload bytes"), Verify: tr("Frame to check"),
							LRC: tr("LRC"), With: tr("Bytes with LRC"), Line: tr("ASCII line"),
							Tail:     tr("the ASCII driver ends the line with CR and LF"),
							Computed: tr("Computed LRC"), InFrame: tr("LRC in the frame"),
							Match:    tr("the frame's LRC matches its bytes"),
							Mismatch: tr("%02X computed, %02X in the frame"),
							Copy:     tr("Copy"),
							Bad:      tr("not a hex byte string"),
							Short:    tr("a frame needs at least an address and an LRC"),
							Hint:     tr("RTU counts the same bytes with a CRC instead: two drivers, two checksums."),
						})
				},
			},
			{
				ID: "mqtt-topic", Name: tr("MQTT topic filter"),
				Description: tr("Split a topic into levels and check whether a subscription filter would match it."),
				Icon:        "inbox",
				Keywords:    []string{"mqtt", "topic", "filter", "subscription", "wildcard", "plus", "hash", "levels", "sys", "broker"},
				Build: func() {
					tmaitools.MqttTopicTool(tr("MQTT topic filter"), &proto.topic, &proto.filter,
						tmaitools.MqttTopicToolOptions{
							Topic: tr("Topic"), Filter: tr("Filter"),
							Levels: tr("Levels"), Bytes: tr("Bytes"),
							MatchYes:   tr("the filter matches that topic"),
							MatchNo:    tr("the filter does not match that topic"),
							EmptyLevel: tr("an empty level (two slashes in a row, or a trailing one)"),
							PlusLevel:  tr("+ has to fill a whole level"),
							HashLevel:  tr("# has to fill a whole level"),
							HashEnd:    tr("# has to be the last level"),
							Dollar:     tr("topics starting with $ are reserved; use $SYS/ for broker stats"),
							NoWildcard: tr("+ and # belong to a filter, not to a published topic"),
							Copy:       tr("Copy"),
							Hint:       tr("Levels are case sensitive and the limit is 65535 bytes, not characters."),
						})
				},
			},
			{
				ID: "opcua-nid", Name: tr("OPC UA node id"),
				Description: tr("Split a node id into its form, its namespace and the identifier to copy back."),
				Icon:        "list-tree",
				Keywords:    []string{"opc ua", "opcua", "node id", "nid", "namespace", "nsu", "numeric", "guid", "opaque", "identifier", "server index"},
				Build: func() {
					tmaitools.OpcuaNidTool(tr("OPC UA node id"), &proto.nid,
						tmaitools.OpcuaNidToolOptions{
							Input: tr("Node id"), Kind: tr("Type"), Ns: tr("Namespace"),
							Id: tr("Identifier"), Svr: tr("Server index"),
							NsZero: tr("no namespace in the string, so it is 0"),
							NsUri:  tr("nsu= gives a URI, not an index; the server's namespace array holds the number"),
							Copy:   tr("Copy"),
							Bad:    tr("not a node id (ns=2;i=42)"),
							Hint:   tr("ns=0 is the standard address space: a server's own nodes start one namespace above it."),
						})
				},
			},
		},
	}
}
