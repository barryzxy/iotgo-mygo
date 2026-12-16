package toolkit

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/tmaitools"
	s "github.com/egoist/mygo/style"
)

// translate 是 Builtin 里那个 tr 的类型：把一句英文换成当前语言，答出空字就退回原文。
//
// 九个分节摊在七个文件里（builtin_numbers.go 摆「数字与位」，builtin_codec.go 摆编码、
// 文本与摘要三节，builtin_circuit.go 摆「电路与元件」，builtin_signals.go 摆「信号与时序」，
// builtin_heat.go 摆「功率与发热」，builtin_wire.go 摆「导线与 PCB」，
// builtin_protocol.go 摆「协议与总线」），
// 靠它把同一个钩子递进去，
// 所以一节不必再判一次 o.T 是否为 nil。拆文件只为给 builtin.go 留出加件的空间，
// 条目顺序、图标与措辞仍以 Builtin 的文档注释为准。
type translate func(text string) string

// draft 是内置这几件共用的输入台。
//
// 它放在包级而不是页面里：页面随宿主换页重装，用户敲进去的半截文本不该因此清空。
// 代价是整应用共用一份——同仓开两页工具箱会读到同一串字。要各窗独立，或要把值
// 存进配置，就在自己的 Group 里重挂 Build 绑宿主自己的变量；包注释讲的
// 「状态住在目录里」说的就是这件事。
var draft = struct {
	text       string
	encode     bool
	json       string
	hash       string
	epoch      int64
	frame      string
	crc        int
	url        int
	pattern    string
	subject    string
	amount     string
	bcd        string
	bcdMode    int
	varint     string
	varintMode int
	ip         string
	prefix     int
	color      s.Color
	ascii      int
	asciiMode  int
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
	// 大写金额挑这串开局：亿万千百各个单位都点到位，末尾的 .06 又正好要补那颗零，
	// 一眼就能看出面板把跨节的零与「有分无角」都写对了。同样是定值，不为时刻变脸。
	amount: "123456789.06",
	// BCD 与 varint 各立一串：两件吃的都是「一帧里捞出来的字节」，但能同时把
	// 读数摆满的串不一样——12 34 56 让 BCD 六个数位齐全，AC 02 01 让 varint
	// 正好读走两字节又剩一字节，把「用了几个、还剩几个」两句话都画上。
	bcd: "12 34 56",
	// 两件的零值方向都是「字节 → 数」：开局就解码，比先摆一个空着的输入格有用。
	varint: "AC 02 01",
	// 挑一个落在段中间的地址而不是网络号：这一件被打开的时候，人问的正是
	// 「我这个地址属于哪一段」，前缀 26 又能把首尾主机地址都点出来。
	ip:     "192.168.1.100",
	prefix: 26,
	// 色值挑 #FF8800：三通道各不相同又不带透明，五行读数一眼对得出那串十六进制
	// 是从哪三个数来的——零值只会给一整块黑，看不出这一件在算什么。
	color: s.RGB(255, 136, 0),
	// ASCII 挑 27：那颗既有缩写（ESC）又有 caret 写法（^[），位串也不是整片零。
	// 档位的零值就是「按码位读」，与 BCD、varint 同样不必写出来。
	ascii: 27,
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
	prog   uint64
	progW  int
	progOp int
}{
	radix:  4660,
	base:   10,
	mask:   0x2A00,
	endian: 0x12345678,
	width:  32,
	float:  10,
	// 与 radix 同一个数：0x1234 摆到 16 位档上，四行读数一眼对得上进制那件。
	// 运算那格留零值——tmaitools 那一侧的第一档就是 AND，钳位也钳向它。
	prog:  0x1234,
	progW: 16,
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

// Builtin 返回目录里自带的那四十七件，可直接喂给 tmaitools.Page。目录拼在这一层，
// 是因为它要把两处的件放在一起：
//
// Numbers & bits 那十件（进制、程序员计算、位掩码、网段、字节序、IEEE 754、BCD、
// varint、hex dump、CRC）连同 URL 百分号编码、色值写法、大小写互转、ASCII 表、
// 中文大写金额、色环电阻、LED 限流电阻、电阻串并联、电阻分压器、贴片丝印码、E 系列取档、
// 晶振负载电容与运放增益，连同 4-20 mA 回路、UART 波特率分频、一级 RC 定时与 PWM 占空比，
// 连同电阻额定功率、结温余量、降压电感与电池续航，
// 连同 AWG 线规、铜线压降、PCB 走线宽度、过孔载流、走线载流反查与板上单位，
// 连同 Modbus 功能码与异常码两张表、ASCII 帧的 LRC、MQTT 主题过滤器与 OPC UA 节点 ID，
// 转调 tmaitools 里那些自摆的计算面板；
// Base64、JSON、SHA-256、Unix 时间、正则测试直接接 code 包的现成件，一行胶水不写
// ——值绑定都是它们的既有参数。
// tmaitools 与 code 同层，彼此够不到，所以这份拼合只能站在 tier 6 的这一包里；
// 宿主只想要页面的那三栏，直接 import tmaitools 自己拼 Group 也可以。
// 值住在上面的 draft 与 nums、builtin_circuit.go 的 parts、builtin_signals.go 的 signals、
// builtin_heat.go 的 heat、builtin_wire.go 的 copper、builtin_protocol.go 的 proto 里——hex dump 与 CRC 共用
// draft.frame：前者把那串字节
// 摊开给人看，后者给它算一个校验值，两件说的是同一份进料；URL、Base64 与大小写共用
// draft.text，同一份草稿字换一种编法或一种写法，而这三件都只读不写回，不会改掉人敲
// 进去的原话。大写金额另用 draft.amount：它吃的是数，喂进一句 Hello 只会读到报错。
// 正则那一件是 code 的 RegexTester，它把两个框都写回宿主，所以配了独立的草稿字。
// 会写回宿主的几件各立自己的格子：程序员计算占 nums 那三格，BCD 与 varint 各占一串
// draft，网段另用 draft.ip 与 draft.prefix，色值占 draft.color，ASCII 占 draft.ascii
// 与 draft.asciiMode，色环占 parts 的阻值与环数、限流电阻占它自己那三格电压电流、串并联占
// parts 里那一串字、分压器占它自己那四格电阻与位宽、贴片码、取档、晶振与运放各占 parts 里
// 自己的那几格，回路、波特率、RC、PWM 四件同样各占 signals 里自己的那几格，额定功率、结温、
// 降压与电池各占 heat 里自己的那几格，线规、压降、走线、过孔、走线反查与板上单位各占 copper
// 里自己的那几格，功能码、异常码、LRC、主题过滤器与节点 ID 各占 proto 里自己的那几格——
// 让它们共用进制或共用草稿字，都会出现
// 「算到一半被另一页改掉」那种说不清是谁干的歪。额定功率那件算出的瓦数也不接进结温那件的
// heat.watts：两件的读数全是推论、一行都不回写，而结温那一格吃的是人自己抄过来的数——
// 把它接上，就成了上一页的一次改值偷偷挪了下一页的结论。
//
// 每一句话都过一遍 o.T，所以宿主只要递进自己的 T() 就不必再遍历字段补翻译。两处例外
// 是有意留白：Keywords 只喂搜索，中英两边都该按英文别名搜得着，而 Name 已经跟着语言
// 换了；Base64、JSON、CRC、URL、ASCII、SHA-256、IEEE 754、BCD、Varint、Modbus、MQTT、
// OPC UA、LRC 这些专名两桌写的是同一串，过一遍钩子只会多出为「原样」而立的词条。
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
			numbersSection(tr),
			encodingSection(tr),
			textSection(tr),
			digestSection(o, tr),
			circuitSection(tr),
			signalSection(tr),
			heatSection(tr),
			wireSection(tr),
			protocolSection(tr),
		},
	}}
}
