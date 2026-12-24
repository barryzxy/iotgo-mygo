# tmaitools

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AsciiTool(label string; code *int; mode *int; o AsciiToolOptions) ui.Element`

AsciiTool 把一个 ASCII 码位摊成十进制、十六进制、位串、字形与缩写。

### `AwgTool(label string; awg *int; o AwgToolOptions) ui.Element`

AwgTool 把宿主存的 AWG 号摊成线径、截面、圆密耳、每米电阻与就近的公制截面。

### `BCDTool(label string; text *string; mode *int; o BCDToolOptions) ui.Element`

BCDTool 在压缩 BCD 的字节与十进制串之间来回。

### `BatteryTool(label string; capacity *float64; active *float64; duty *float64; sleep *float64; eff *float64; o BatteryToolOptions) ui.Element`

BatteryTool 按容量、活动与休眠电流及其占比算续航，并另报纯休眠那一档能撑多久。

### `BaudTool(label string; clockMHz *float64; target *float64; overs *int; bits *int; o BaudToolOptions) ui.Element`

BaudTool 按时钟、目标波特率与每位采样数算最接近的整数分频，并摊开它带来的误差。

### `BitmaskTool(label string; value *uint32; width int; names []string; o BitmaskToolOptions) ui.Element`

BitmaskTool 摆一枚掩码的每一位，点一格翻一格。

### `BoardUnitsTool(label string; text *string; o BoardUnitsToolOptions) ui.Element`

BoardUnitsTool 把一个板上长度摊成密耳、毫米、微米、英寸与铜厚 oz 五种读法。

### `BuckTool(label string; vin *float64; vout *float64; iout *float64; freq *float64; ripple *int; o BuckToolOptions) ui.Element`

BuckTool 按进出电压、负载电流与开关频率算降压那颗电感，并连着报出占空比、纹波电流

### `CIDRTool(label string; ip *string; bits *int; o CIDRToolOptions) ui.Element`

CIDRTool 由一个地址与前缀长度算出整个网段。

### `CNAmountTool(label string; text *string; o CNAmountToolOptions) ui.Element`

CNAmountTool 把一段数字写成中文大写：一行金额（元角分），一行逐位。

### `CRCTool(label string; hex *string; plain *string; choice *int; o CRCToolOptions) ui.Element`

CRCTool 对一串字节算 CRC，并把结果按「屏上的字、十进制、线上的字节」各摆一行。

### `CaseTool(label string; text *string; o CaseToolOptions) ui.Element`

CaseTool 把一段字同时摆成全大写、全小写、大小写互换、标题与句首五种写法。

### `ColorTool(label string; value *s.Color; o ColorToolOptions) ui.Element`

ColorTool 把一个颜色同时摆成十六进制、RGB、HSL、CSS 与相对亮度。

### `CrystalTool(label string; load *float64; stray *float64; series *int; o CrystalToolOptions) ui.Element`

CrystalTool 按 datasheet 的负载电容与板上杂散算两颗负载电容，并报出买得到的那档实际

### `DividerTool(label string; vin *float64; top *float64; bottom *float64; scale *float64; bits *int; o DividerToolOptions) ui.Element`

DividerTool 按输入与上下臂算分压输出，并在给了满量程时把它换算成 ADC 码。

### `ESeriesTool(label string; value *float64; series *int; o ESeriesToolOptions) ui.Element`

ESeriesTool 把一个阻值放到所选的 E 档里，报出它左右那一档、就近的那颗与差了多少。

### `EndianTool(label string; value *uint64; width *int; o EndianToolOptions) ui.Element`

EndianTool 把一颗字摆成字节，再把同样的字节按几种排列各读一遍。

### `HexDumpTool(label string; text *string; o HexDumpToolOptions) ui.Element`

HexDumpTool 把一串十六进制摆成「偏移 | 字节 | 正文」那种老式 dump。

### `IEEE754Tool(label string; value *float32; o IEEE754ToolOptions) ui.Element`

IEEE754Tool 把一颗单精度浮点数摊成三十二位，点一格翻一格。

### `JunctionTool(label string; watts *float64; theta *float64; ambient *float64; limit *float64; o JunctionToolOptions) ui.Element`

JunctionTool 按耗散功率、热阻与环境温度算结温，并报出它离上限还剩几度。

### `LedTool(label string; supply *float64; forward *float64; current *float64; series *int; o LedToolOptions) ui.Element`

LedTool 按供电、灯压与目标电流算限流电阻，并在所选的 E 档里取一颗买得到的标准值。

### `LoopTool(label string; low *float64; high *float64; current *float64; burden *float64; o LoopToolOptions) ui.Element`

LoopTool 把 4-20 mA 的回路电流摊成工程量，另报量程百分比与取样电阻上的电压。

### `ModbusExTool(label string; fc *int; ex *int; o ModbusExToolOptions) ui.Element`

ModbusExTool 由失败的码与异常码读出这一帧回的是什么、那一码通常为什么撞上。

### `ModbusFcTool(label string; code *int; o ModbusFcToolOptions) ui.Element`

ModbusFcTool 把一个功能码读成它的名字、所在的数据表区与一次能带的对象数。

### `ModbusLrcTool(label string; hex *string; frame *string; o ModbusLrcToolOptions) ui.Element`

ModbusLrcTool 由一帧载荷算出 LRC 与整行，或由一整行反查它的 LRC 对不对。

### `MqttTopicTool(label string; topic *string; filter *string; o MqttTopicToolOptions) ui.Element`

MqttTopicTool 把一个主题与一个订阅过滤器拆开数层、判命中，并说出写错在哪一层。

### `OpAmpTool(label string; mode *int; rg *float64; rf *float64; vin *float64; o OpAmpToolOptions) ui.Element`

OpAmpTool 按两只电阻与所选的接法算闭环增益，报出倍数、分贝、输出与输入阻抗。

### `OpcuaNidTool(label string; nid *string; o OpcuaNidToolOptions) ui.Element`

OpcuaNidTool 把一串节点 ID 拆成形式、命名空间与值，并给出可以抄回去的那几个字。

### `Page(section *string; tool *string; groups []Group; o PageOptions) ui.Element`

Page 画一整页工具箱：左栏分节、中栏工具列表、右边面板区，最右是宿主自己的侧栏。

```go
page := tmaitools.Page(&a.toolSection, &a.toolName, groups,
	tmaitools.PageOptions{Words: tmaitools.PageWords{Title: "Toolbox"}})
```

### `ParallelTool(label string; text *string; o ParallelToolOptions) ui.Element`

ParallelTool 把一串阻值同时按并联与串联合计，并报出读到了几颗。

### `ProgTool(label string; value *uint64; width *int; op *int; o ProgToolOptions) ui.Element`

ProgTool 是一台按位宽算的程序员计算器。

### `PwmTool(label string; volt *float64; duty *float64; freq *float64; o PwmToolOptions) ui.Element`

PwmTool 按供电、占空比与频率算平均电压，以及那一拍的高、低电平各有多长。

### `QRTool(label string; text *string; level *int; o QRToolOptions) ui.Element`

QRTool 把 text 编成二维码画出来，并按 level 那一档读出版本、模块数与字节数。

### `RCTool(label string; ohms *float64; cap *float64; unit *int; o RCToolOptions) ui.Element`

RCTool 按电阻与电容算一阶 RC 的时间常数、-3 dB 拐角与稳定所需的时间。

### `RadixTool(label string; value *uint64; base *int; o RadixToolOptions) ui.Element`

RadixTool 把一颗整数同时摆成十、十六、二、八四种写法。

### `ResistorPowerTool(label string; volts *float64; ohms *float64; pkg *int; o ResistorPowerToolOptions) ui.Element`

ResistorPowerTool 按电压与阻值算耗散功率，并把它对着所选封装的额定点比一比。

### `ResistorTool(label string; value *float64; rings *int; o ResistorToolOptions) ui.Element`

ResistorTool 把一个阻值摆成一排色环，并给出容差与它摊成的区间。

### `SmdCodeTool(label string; code *string; o SmdCodeToolOptions) ui.Element`

SmdCodeTool 把贴片丝印码读成阻值，并把一个阻值写成它剩下的那几种码。

### `TraceAmpsTool(label string; width *float64; rise *int; copper *int; layer *int; o TraceAmpsToolOptions) ui.Element`

TraceAmpsTool 按 IPC-2221 把一条已经画好的走线读成它能带的电流。

### `TraceWidthTool(label string; amps *float64; rise *int; copper *int; layer *int; o TraceWidthToolOptions) ui.Element`

TraceWidthTool 按 IPC-2221 把电流与温升摊成所需截面积与线宽。

### `URLTool(label string; text *string; mode *int; o URLToolOptions) ui.Element`

URLTool 把一段字做百分号编码，或把它解回来。

### `VarintTool(label string; text *string; mode *int; o VarintToolOptions) ui.Element`

VarintTool 在字节串的 LEB128 varint 与一个十进制数之间来回。

### `ViaCurrentTool(label string; hole *float64; plating *float64; rise *int; o ViaCurrentToolOptions) ui.Element`

ViaCurrentTool 按孔径与镀铜厚把一个过孔摊成等效线宽、截面与载流。

### `WireDropTool(label string; amps *float64; metres *float64; area *float64; supply *float64; o WireDropToolOptions) ui.Element`

WireDropTool 按电流、米数与截面算回路的电阻、压降、占比与损耗。

## 函数

### `List(groups []Group; sectionID string; query string) []Hit`

List 返回中栏此刻该列出的行。

### `Matches(needle string; t Tool) bool`

Matches 报告工具是否命中 needle，needle 须已过 NormalizeQuery。

### `ModbusExceptions() []ModbusException`

ModbusExceptions 是那张表，顺序就是面板上那一排的次序。

### `ModbusFunctions() []ModbusFunction`

ModbusFunctions 是那张表，顺序就是面板上那一排的次序。

### `NormalizeQuery(q string) string`

NormalizeQuery 把输入框里的词收成可比对的形态：去首尾空白，转小写。

## 类型

### `type AsciiToolOptions { Input, CharInput, Mode, ByCode, ByChar string (Input 是「按码位读」那一档的输入框标题，CharInput 是「按字符读」那一档的；); Decimal, Hex, Binary, Character, Name, Printable string (Decimal/Hex/Binary/Character/Name 是五行读数的标签；Printable 是 Name 那行); Grid string (Grid 是那一排控制码方格的小标题；每格自己的无障碍名是「27 ESC」那一种。); Copy, Bad, Many, Wide string (Copy 是每行末尾那颗钮的字；Bad 是数读不出来，Many 是敲了不止一个字，); Hint string (Hint 是那一句「两档各吃什么」的说明，留空就不摆。) }`

### `type AwgToolOptions { Sizes string (Sizes 是那一排号钮的名字；钮上的 26/24/22 是型号，不在说法位里。); Diameter, Section, Mils, PerMetre, Metric string (Diameter 是线径，Section 是截面，Mils 是圆密耳，PerMetre 是每米电阻，); Copy string (Copy 是每行末尾那颗钮的字。); Hint string (Hint 是那句「按 20 °C 退火铜算」的交代，整句由宿主给，留空就不画。) }`

### `type BCDToolOptions { Input, Numbers, Mode, Decode, Encode string (Input 是解码方向上输入框的标题（那一格吃的是 hex），Numbers 是编码方向上替掉它的); Digits, Bytes string (Digits 是十进制那一行读数的标签，Bytes 是十六进制那一行的。); Copy, Bad, Illegal, NotDigits string (Copy 是每行末尾那颗钮的字。三句报错各指一处：Bad 是「这串抠不出字节」，); Hint string (Hint 是那句「每字节两位、高半字节在前」的交代：整句由宿主给，留空就不画。) }`

### `type BatteryToolOptions { Capacity, Active, Duty, Sleep, Eff string (五格输入的标题，单位写在标题里，框里只放数字。); Average, Runtime, Standby string (Average 是加权后的平均电流，Runtime 是按它算出的续航，Standby 是「活动占比归零」); Hour, Day, Month, Year string (Hour 与 Day、Month、Year 是续航那四个单位词：中文宿主写「小时/天/月/年」，); Copy, Bad, Pct string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个数」，); Hint string (Hint 是那句「容量按 0.2C/20 °C 标、低温与 Peukert 会打折」的交代，整句由宿主给。) }`

### `type BaudToolOptions { Clock, Target, Oversampling, Bits string (Clock 与 Target 是两格输入的标题（MHz 与 bps 写在标题里），Oversampling 是采样档位); Divider, Actual, Error, Drift string (Divider 是取到的整数分频，Actual 是它真正给出的波特率，Error 是相对目标的偏差，); Copy, Bad, Wide string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，); Hint string (Hint 是那句「误差按整帧累积」的交代，整句由宿主给，留空就不画。) }`

### `type BitmaskToolOptions { Grid, Bit string (Grid 是那一格位阵的标题，Bit 是「第 N 位」里的那个「位」——每一位都靠它做无障碍名。); Clear, Fill, Copy string (Clear/Fill 是把整枚掩码清零与全置的两颗，Copy 是每行读数末尾那颗。); Binary, Hex, Decimal string (Binary/Hex/Decimal 是三行读数的标签。) }`

### `type BoardUnitsToolOptions { Input, Mil, MM, UM, Inch, Oz string (Input 是那一格的标题，五「In」行是同一长度的五种名字。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这一串读不成一个长度」。); Hint string (Hint 是那句「oz 是 35 µm 一层铜」的交代，整句由宿主给，留空就不画。) }`

### `type BuckToolOptions { Vin, Vout, Iout, Freq, Ripple string (四格输入的标题，单位写在标题里，框里只放数字。); Duty, Inductance, RippleCurrent, PeakCurrent string (Duty 是理想占空比，Inductance 是要选的那颗电感，RippleCurrent 是 ΔIL，); Copy, Bad, Under string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，); Hint string (Hint 是那句「只在连续导通下成立、比的是饱和电流」的交代，整句由宿主给，留空就不画。) }`

### `type CIDRToolOptions { Input, Prefix string (Input 是地址框的标题，Prefix 是前缀框的标题（那一格前面画着一个 /）。); Notation, Mask, Network, Broadcast, Wildcard, First, Last string (Notation 是「这个段写成 CIDR」那行，Mask/Network/Broadcast/Wildcard 各指一行。); Hosts string (Hosts 说总数与可用数，须含两个 %d——两个数都摆着，因为「/24 有几个可用地址」); Small string (Small 是 /31 与 /32 那两句的说明，只在前缀到这两位时画出来。); Copy, Bad, Split, Wide string (Copy 是每行末尾那颗钮的字，Bad 是「这读不出一个 IPv4 地址」，); Hint string (Hint 是那句「地址落在段外也会先取网络地址」的交代：整句由宿主给，留空就不画。) }`

### `type CNAmountToolOptions { Input, Amount, Digits string (Input 是输入框的标题；Amount 是「大写金额」那行的标签，Digits 是「逐位大写」那行。); Copy, Bad, Hint string (Copy 是每行末尾那颗钮的字，Bad 是「这串数读不出来」，Hint 是那句四舍五入的说明。) }`

### `type CRCToolOptions { Input, Plain, Use string (Input 是十六进制输入框的标题，Plain 是那串原文的标题，Use 是把原文转成十六进制的钮。); Choice, Hex, Decimal, Wire string (Choice 是档位那一排的标题，Hex/Decimal/Wire 是三行读数的标签。); Copy, Bad, Empty string (Copy 是每行末尾那颗钮的字，Bad 是「这串读不出字节」，Empty 是一个字节都没有那句。) }`

### `type CaseToolOptions { Input, Upper, Lower, Swap, Title, Sentence string (Input 是输入框的标题；五个标签是五行读数的标签，同时也是那一种写法的名字。); Copy string (Copy 是每行末尾那颗钮的字。) }`

### `type ColorToolOptions { Input, Swatch string (Input 是那一格输入框的标题；Swatch 是色块的无障碍名——块上没有字，那一句是它); Hex, RGB, HSL, CSS, Luminance, Alpha string (Hex/RGB/HSL/CSS/Luminance 是五行读数的标签；Alpha 是那一行透明读数，只在真透明时出现。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这么写不是一个颜色」。); Hint string (Hint 是那一句「认哪些写法」的说明，留空就不摆。) }`

### `type CrystalToolOptions { Load, Stray, Series, E6, E12, E24 string (Load 与 Stray 是两格输入的标题（pF 写在标题里，框里只放数字）。Series 与三颗); Each, Standard, Actual, Off string (Each 是要焊的那两颗，Standard 是档位里取到的那颗，Actual 是装上后的实际负载，); Copy, Bad, Under string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，); Hint string (Hint 是那句「杂散是估的、材质要 NP0」的交代，整句由宿主给，留空就不画。) }`

### `type DividerToolOptions { Vin, Top, Bottom, Scale, Resolution string (Vin、Top、Bottom 是三格必填输入的标题（单位写在标题里，框里只放数），Scale 是那格); Out, Ratio, Bleeder, Code string (Out 是分下来的电压，Ratio 是它比输入少多少倍，Bleeder 是这一串自己漏掉的电流，); Copy, Bad, Over string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个数」，); Hint string (Hint 是那句「分压器硬则费电、软则被采样拖塌」的交代，整句由宿主给，留空就不画。) }`

### `type ESeriesToolOptions { Input, Series, E6, E12, E24 string (Input 是要的那个阻值，Series 是档位那排钮的标题。E6、E12、E24 是标准号，); Standard, Below, Above, Dev string (Standard 是就近取到的那颗，Below 与 Above 是它左右那一档，Dev 是那颗的偏差。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这一格读不出阻值」。); Hint string (Hint 是那句「每一档按十倍重复」的交代，整句由宿主给，留空就不画。) }`

### `type EndianToolOptions { Input, Width, Bytes string (Input 是输入框的标题，Width 是位宽开关那排的标题，Bytes 是字节排的标题。); Byte string (Byte 是「字节 A」里的那个「字节」——每一格都靠它做无障碍名。); Hint string (Hint 是那句「A 是最高位字节」的说明：整句话由宿主给，留空就不画。); Copy, Bad, Wide string (Copy 是每行末尾那颗钮的字，Bad 是「这串十六进制读不出来」，Wide 是「装不进这一档字」。) }`

### `type Group { ID, Name string; Sections []Section; Tools []Tool }`

### `type HexDumpToolOptions { Input, Rows string (Input 是输入框的标题，Rows 是那一叠行的标题。); Bytes, Frame, ASCII string (Bytes/Frame/ASCII 是三行读数的标签，Frame 抄的是整份字节，ASCII 抄的是正文。); Copy, Empty, Bad string (Copy 是每行末尾那颗钮的字，Empty 是还没抠出字节那句，Bad 是「这串读不出字节」。); Columns int (Columns 是每行几个字节，留空当 16，别的数往上进到 8 的整组。) }`

### `type Hit { Tool Tool; Section Section; Cross bool (Cross 为真说明这一条是搜索跨全目录捞来的，行上要把分节名标出来；) }`

### `type IEEE754ToolOptions { Input, Bits string (Input 是十进制输入框的标题，Bits 是那三十二格的标题。); Sign, Exponent, Fraction string (Sign/Exponent/Fraction 是三个段的名字，逐位再挂上序号。); Hex, Power, Value, Class string (Hex/Power/Value 是三行读数的标签，Class 是那一档分类的标签。); Clear, Fill, Copy, Bad string (Clear/Fill 抹掉与置满整串位，Copy 是每行末尾那颗钮的字，Bad 是「这串数读不出来」。); FormatClass func( IEEEClass) string (FormatClass 说出位串属于哪一档，留空退英文（zero/subnormal/…）。) }`

### `type IEEEClass { int }`

### `type JunctionToolOptions { Power, Theta, Ambient, Limit string (Power、Theta、Ambient 与 Limit 是四格输入的标题（单位写在标题里，框里只放数字）。); Junction, Headroom string (Junction 是算出来的结温，Headroom 是离上限还剩几度（负数即已经超了）。); Copy, Bad, Over string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个数」，Over 是「结温顶到了上限」。); Hint string (Hint 是那句「θJA 是按 datasheet 那块板测的」的交代，整句由宿主给，留空就不画。) }`

### `type LedToolOptions { Supply, Forward, Current, Series, E6, E12, E24 string (Supply、Forward 与 Current 是三格输入的标题（单位写在这三个标题里，框里只放数字）。); Needed, Standard, Actual, Power string (Needed 是要买的那个阻值，Standard 是档位里取到的那颗，Actual 是装上之后的电流，); Copy, Bad, Low string (Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，); Hint string (Hint 是那句「往上取，灯暗些但活得久」的交代，整句由宿主给，留空就不画。) }`

### `type LoopToolOptions { Low, High, Current, Burden string (Low、High 是量程两端，Current 是读到的回路电流，Burden 是取样电阻（单位写在标题里，); Reading, Span, Volts string (Reading 是摊回工程量的那一行，Span 是量程百分比，Volts 是取样电阻两端的电压。); Copy, Bad, Same, Open, Full string (Copy 是每行末尾那颗钮的字。四句各指一处：Bad 改框里的字，Same 改量程那两格，); Hint string (Hint 是那句「0 mA 与 4 mA 不是一回事」的交代，整句由宿主给，留空就不画。) }`

### `type ModbusExToolOptions { FC, Ex, Common string (FC 是「哪一码失败了」那格的标题，Ex 是异常码那格，Common 是那一排钮的标题。); Byte, Reply, Name, Cause string (Byte 是回帧里那个功能字节（0x83），Reply 是跟在从站地址后面的两个字节，); Echo string (Echo 是那一句「0x05 的回帧与请求一模一样」，只在异常码是 5 时画。); Gateway string (Gateway 是那一句「这两码来自网关而不是从站」，只在 0x0a 与 0x0b 时画。); Terms map[string]string (Terms 换掉表里那些规范名与成因，键就是库内那一份的原句；缺的那句退回原文。); Copy, Bad, Undef string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个字节」，); Hint string (Hint 是那句「保留位与厂商扩展」的交代，整句由宿主给，留空就不画。) }`

### `type ModbusException { Code int; Name string; Cause string }`

### `type ModbusFcToolOptions { Code, Common string (Code 是输入框的标题，Common 是那一排常用码的标题。); Decimal, Byte, Name, Area, Limit string (Decimal 是那格数的十进制写法（沿用 CRC 件已有的说法），Byte 是它落进帧里的那两位，); Coils, Discrete, InputRegs, HoldingRegs, BothRegs, Status string (六个区名各一句：记法贴在词后面，所以整句要一起译（Coils (0x) 而不是把 0x 单拆）。); LimitText, BothText string (LimitText 含一个 %d，BothText 含两个（读写那一码的读个数与写个数不同）。); Exception string (Exception 是那一句「高位置着的码是异常响应」，只在码大于 127 时画。); Terms map[string]string (Terms 换掉表里那些规范名，键就是库内那一份的原句；缺的档退回原文。); Copy, Bad, Undef string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个字节」，); Hint string (Hint 是那句「自定义段与厂商扩展」的交代，整句由宿主给，留空就不画。) }`

### `type ModbusFunction { Code int; Name string; Area int; Max int; MaxRead int }`

### `type ModbusLrcToolOptions { Input, Verify string (Input 是载荷那一格的标题，Verify 是要校验的那一整行的标题。); LRC, With, Line string (LRC 是算出来的那一个字节，With 是把它接到载荷后面，Line 是 ASCII 那一行。); Tail string (Tail 是那句「CR 与 LF 由驱动补上」，只在画了整行之后跟着画。); Computed, InFrame, Match string (Computed 与 InFrame 是校验那两行的标签，Match 是「对得上」那一句。); Mismatch string (Mismatch 含两个 %02X：算出来的与帧里带的。); Copy, Bad, Short string (Copy 是每行末尾那颗钮的字，Bad 是「这串读不出字节」，); Hint string (Hint 是那句关于 RTU 与 ASCII 各用哪种校验的交代，整句由宿主给，留空就不画。) }`

### `type MqttTopicToolOptions { Topic, Filter string (Topic 是那一格（要发的主题）的标题，Filter 是订阅过滤器那一格。); Levels, Bytes string (Levels 是层数那行，Bytes 是 UTF-8 字节数那行——两者都要抄，所以各带一颗钮。); MatchYes, MatchNo string (MatchYes 与 MatchNo 是命中与否那两句，两格都填了才画其中一句。); EmptyLevel, PlusLevel, HashLevel, HashEnd, Dollar, NoWildcard string (四句通配符的规则与一句「主题里不带通配符」，全按各条错法分开写：); Copy, Hint string (Copy 是每行末尾那颗钮的字，Hint 是那句关于 65535 与保留前缀的交代，留空就不画。) }`

### `type OpAmpToolOptions { Mode, NonInverting, Inverting string (Mode 是那一排钮的标题，NonInverting 与 Inverting 是两颗钮的脸。); Ground, Input, Feed, Signal string (Ground 与 Input 是同一格在两种模式下的名字（Rg 到地 / Rin 从源来），Feed 是那只); Gain, Db, Out, Zin, ZinHigh string (Gain 是倍数，Db 是同一个数的另一种问法，Out 是输出，Zin 是输入阻抗那一行的标题，); Copy, BadOhm, BadNum string (Copy 是每行末尾那颗钮的字。两句报错各指一处：BadOhm 说那两只电阻，BadNum 说输入格。); Hint string (Hint 是那句「增益由电阻定，带宽与压摆由芯片定」的交代，整句由宿主给，留空就不画。) }`

### `type OpcuaNidToolOptions { Input, Kind, Ns, Id, Svr string (Input 是那一格的标题，Kind/Ns/Id/Svr 是四行读数的标签。); NsZero, NsUri string (NsZero 是那句「没写命名空间就是 0」，只在串里确实没写时画；NsUri 是那句); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这串不是节点 ID」。); Hint string (Hint 是那句关于形式与保留命名空间的交代，整句由宿主给，留空就不画。) }`

### `type PageOptions { Words PageWords (Words 是页面上的每一句话，留空的字段用英文默认。); LeftSize, ListSize, CenterSize *float32 (LeftSize 是分节栏宽，ListSize 是工具列表宽，CenterSize 是「列表加面板」); Right func() (Right 是宿主挂在最右的那一栏：本应用的侧栏、笔记、日志。给 nil 就没有第四栏，); RightOpen *bool (RightOpen 绑右栏的开合，默认合上：一进来就摆四栏，操作员先要找的是工具，); OnPick func(tool Tool, section Section) (OnPick 在选中的工具换件时调用，宿主拿它同步路由或记「最近使用」。) }`

### `type PageWords { Title string (Title 是左栏顶上的页名，留空就不占一行。); NavLabel string (NavLabel 给左栏整栏当无障碍名。); ListTitle string (ListTitle 是中栏列表的抬头。); Count string (Count 跟着列表条数，须含一个 %d。); SearchLabel, SearchPlaceholder string (SearchLabel 与 SearchPlaceholder 是搜索框自己的说法。); SearchSub string (SearchSub 是搜索态下替掉分节名的那一行副标。); SectionEmpty string (SectionEmpty 用于分节里一件工具都没有。); SearchEmpty string (SearchEmpty 用于一个命中都没有。); MainEmpty string (MainEmpty 用于选中的工具没有 Build，面板区空着。); ToggleSide string (ToggleSide 是右栏工具条那颗的无障碍名与 tooltip。) }`

### `type ParallelToolOptions { Input, Parallel, SeriesTotal, Read string (Input 是那一格列表的标题，Parallel 与 SeriesTotal 是两种合计，Read 是读到几颗。); Copy, Bad, Few string (Copy 是每行末尾那颗钮的字，Bad 是「这一项读不成阻值」，Few 是「只读到一颗」。); Hint string (Hint 是那句「小数写点、逗号留给分隔」的交代，整句由宿主给，留空就不画。) }`

### `type ProgToolOptions { Input, Width, Operation, Operand, ShiftBy string (Input 是主输入框的标题，Width 是位宽那一排的名字，Operation 是运算那一排的名字。); Hex, Decimal, Binary, Signed, Result, Pop string (Hex/Decimal/Binary/Signed 是四行常规读数，Result 是那一次运算的结果，); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这读不出一个数」。); Hint string (Hint 是那句「0x 十六进制、0b 二进制、负数按补码」的交代：整句由宿主给，留空就不画。) }`

### `type PwmToolOptions { Volt, Duty, Freq string (Volt、Duty 与 Freq 是三格输入的标题，单位写在标题里，框里只放数字。); Avg, Period, On, Off string (Avg 是摊平后的电压，Period/On/Off 是一拍的三段时长。); Copy, Bad, Over string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个数」，Over 是「占空比过了 100」。); Hint string (Hint 是那句「平均电压只在负载自己滤波时才成立」的交代，整句由宿主给，留空就不画。) }`

### `type QRToolOptions { Input, Level, Alt string (Input 是文本格的标题，Level 是那排档位上方的标题，Alt 是图块自己的无障碍名。); Version, Modules, Bytes string (Version、Modules、Bytes 是三行读数的标签；模块数与字节数的值是纯数与); Copy string (Copy 是每行末尾那颗钮的字。); TooLong, Hint string (TooLong 是编不下那一句，Hint 是那句关于留白与扫描的交代。) }`

### `type RCToolOptions { Resistor, Capacitor, Unit string (Resistor 与 Capacitor 是两格输入的标题，Unit 是那一排档位钮的名字。三档字面是 pF/nF/µF，); Tau, Cut, Settle string (Tau 是时间常数，Cut 是 -3 dB 拐角，Settle 是「走进 1 % 以内」那一段时间。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出一个正数」。); Hint string (Hint 是那句「电容翻倍、拐角降十倍」的交代，整句由宿主给，留空就不画。) }`

### `type RadixToolOptions { Input, Choice string (Input 是那一格输入框的标题；Choice 是「按哪一进制读」那一排的名字。); Binary, Octal, Decimal, Hex string (Binary/Octal/Decimal/Hex 既当读数的标签，也当按钮组那四颗的脸。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这么写解不出来」。) }`

### `type ResistorPowerToolOptions { Volt, Ohms, Packages string (Volt 与 Ohms 是两格输入的标题，Packages 是那一排封装钮的名字——钮上的 0402/0603); Dissipated, Rated, Share, Ceiling string (Dissipated 是吃掉的瓦数，Rated 是那一档扛得住的，Share 是占了额定几成，); Copy, Bad, NotOhm, Over string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」，NotOhm 是「这格读不出阻值」，); Hint string (Hint 是那句「额定点是自由空气 70 °C 上的」的交代，整句由宿主给，留空就不画。) }`

### `type ResistorToolOptions { Input, Rings string (Input 是输入框的标题；Rings 两用——既是环数那一排的小标题，也是每道环无障碍名的开头。); Four, Five string (Four 与 Five 是两档环数钮的脸。); Value, Tolerance, Range string (Value 是阻值那行读数的标签，Tolerance 与 Range 分别是容差与它摊成的区间。); Copy, Bad, Small, Big string (Copy 是每行末尾那颗钮的字。报错分三处：Bad 是「这串读不出数」，); Hint string (Hint 是那句「字母站在小数点上，m 与 M 分毫兆」的交代，整句由宿主给，留空就不画。) }`

### `type Section { ID, Name string; Tools []Tool }`

### `type SmdCodeToolOptions { Input, Value, Three, Four, RMark string (Input 是那一格码的标题，Value 是读出的阻值，三种码各占一行。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这一串读不成丝印码」。); Hint string (Hint 是那句「三位是 5%、四位是 1%、000 是跳线」的交代，整句由宿主给，留空就不画。) }`

### `type Tool { ID string (ID 既是路由标识也是搜索字段，须在本页目录里唯一。); Name string (Name 是列表行的标题，同时用作无障碍名。); Description string (Description 说明这件能算什么，排在名称下面。); Icon string (Icon 是列表行图标的 kebab 名，留空退成 toolbox。); Keywords []string (Keywords 收别名与缩写（endianness、IEEE754 这类），只喂搜索。); Fill bool (Fill 把面板区整个交给工具，外面不再套滚动条：); Build func() (Build 画工具面板，在页面的绘制轮里调用。留空面板区显示占位文案。) }`

### `type TraceAmpsToolOptions { Width, Rise, Copper, Layers string (Width 是那一格线宽的标题，Rise、Copper、Layers 是三排钮的标题。); External, Internal string (External 与 Internal 是层那两颗钮的脸，与走线宽度那一件同字同意。); Amps, Area, WidthMil, WidthMM string (Amps 是这条线带得了的电流，Area 是它的截面，两行 Width 是同一条线的两种单位。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这一格读不出一个长度」。); Hint string (Hint 是那句「曲线是起点不是认证」的交代，整句由宿主给，留空就不画。) }`

### `type TraceWidthToolOptions { Amps, Rise, Copper, Layers string (Amps 是要带的电流，Rise 是那一排温升钮的名字，Copper 是那一排铜厚钮的名字，); External, Internal string (External 与 Internal 是层那两颗钮的脸，是这一件唯一要翻译的钮字。); Area, WidthMil, WidthMM string (Area 是算出来的截面积，WidthMil 与 WidthMM 是同一条线宽的两种单位。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。); Hint string (Hint 是那句「IPC-2221 是经验曲线、不是认证」的交代，整句由宿主给，留空就不画。) }`

### `type URLToolOptions { Input, Mode, Encode, Decode string (Input 是输入框的标题，Mode 是方向那一排的标题，Encode/Decode 是那颗钮的字。); Component, Whole, Decoded string (Component 是「按一段值编」那行读数的标签，Whole 是「按整串 URL 编」那行，); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这串解不开」。); Hint string (Hint 是那句「空格写成 %20、表单里才写 +」的说明：整句话由宿主给，留空就不画。) }`

### `type VarintToolOptions { Input, Numbers, Mode, Decode, Encode string (Input 是解码方向上输入框的标题（那一格吃的是 hex），Numbers 是编码方向上替掉它的); Value, Bytes string (Value 是十进制那一行读数的标签，Bytes 是十六进制那一行的。); Used, Left string (Used 说这个数的 varint 占了几字节，须含一个 %d；Left 说解码时字节串里还剩几字节); Copy, Bad, NotNumber, Truncated, Overflow string (Copy 是每行末尾那颗钮的字。四句报错各指一处：Bad 是「这串抠不出字节」，); Hint string (Hint 是那句「低七位是数、最高位是续位」的交代：整句由宿主给，留空就不画。) }`

### `type ViaCurrentToolOptions { Hole, Plating, Rise string (Hole 是成孔直径，Plating 是孔壁镀铜厚，Rise 是那一排温升钮的名字——); Width, Area, Amps string (Width 是摊平之后的等效线宽，Area 是孔壁截面，Amps 是那一孔带得了几安。); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。); Hint string (Hint 是那句「这是把孔壁当走线估的」的交代，整句由宿主给，留空就不画。) }`

### `type WireDropToolOptions { Amps, Length, Area, Supply string (Amps 是负载电流，Length 是单程米数，Area 是导体截面，Supply 是源端电压——); Loop, Drop, Share, Loss string (Loop 是来回两根的总电阻，Drop 是线上掉的电压，Share 是它占供电几成，); Copy, Bad string (Copy 是每行末尾那颗钮的字，Bad 是「这格读不出正数」。); Hint string (Hint 是那句「按 20 °C 铜算、常见口径是压降不超过 5 %」的交代，整句由宿主给。) }`

## 常量

### `IEEEInfinite `

### `IEEENaN `

### `IEEENormal `

### `IEEESubnormal `

### `IEEEZero IEEEClass`

