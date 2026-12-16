package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 匹配那三条规则各错一次都不响：broker 不报错，只是永远收不到消息，
// 所以这一件得自己把「为什么不命中」说清楚——首层通配符不碰 $、# 吃掉自己那层、+ 只吃一层。
func TestMqttTopicMath(t *testing.T) {
	for _, tc := range []struct {
		filter, topic string
		want          bool
	}{
		{"sport/#", "sport", true},
		{"sport/#", "s", false},
		{"#", "a/b", true},
		{"sport/+", "sport/tennis", true},
		{"sport/+", "sport/tennis/player1", false},
		{"+/tennis/#", "sport/tennis/player1/ranking", true},
		{"sport/tennis/player1/#", "sport/tennis/player1", true},
		{"sport/tennis/+", "sport/tennis/", true},
		{"#", "$SYS/broker/load", false},
		{"+/broker/load", "$SYS/broker/load", false},
		{"$SYS/#", "$SYS/broker/load", true},
		{"a/b", "a/b", true},
		{"a/b", "a/b/c", false},
		{"a/b/c", "a/b", false},
		// 任一格空着都不是能发出去的东西，别报命中。
		{"", "a/b", false},
		{"a/#", "", false},
	} {
		if got := mqttMatches(tc.filter, tc.topic); got != tc.want {
			t.Errorf("mqttMatches(%q, %q) = %v, want %v", tc.filter, tc.topic, got, tc.want)
		}
	}
	// 层数按 / 数，所以尾斜杠也要算一层空的；空着是零层，不是「一层都没有」。
	for _, tc := range []struct {
		in   string
		want int
	}{{"", 0}, {"a", 1}, {"a/b", 2}, {"a/", 2}, {"/", 2}} {
		if got := mqttLevels(tc.in); got != tc.want {
			t.Errorf("mqttLevels(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// 逐句报错是这一件的正文：合并成一句「写法不对」会让人去查拼写而不是去查那一个字符，
// 所以半截通配符、# 不在末尾、空的层、$ 前缀、主题里带通配符各回各的那一句。
func TestMqttTopicFault(t *testing.T) {
	o := MqttTopicToolOptions{}
	word(&o.EmptyLevel, "an empty level (two slashes in a row, or a trailing one)")
	word(&o.PlusLevel, "+ has to fill a whole level")
	word(&o.HashLevel, "# has to fill a whole level")
	word(&o.HashEnd, "# has to be the last level")
	word(&o.Dollar, "topics starting with $ are reserved; use $SYS/ for broker stats")
	word(&o.NoWildcard, "+ and # belong to a filter, not to a published topic")
	for _, tc := range []struct {
		in     string
		filter bool
		want   string
	}{
		{"", true, ""},
		{"home/basement", true, ""},
		{"home//basement", true, o.EmptyLevel},
		{"home/basement/", false, o.EmptyLevel},
		{"a/+b", true, o.PlusLevel},
		{"a/#b", true, o.HashLevel},
		{"a/#/b", true, o.HashEnd},
		{"$private/a", true, o.Dollar},
		{"$SYS/broker/load", false, ""},
		// 主题里出现通配符是概念错，排在打字错前面——先把它拦住，人才不会去数斜杠。
		{"a/+", false, o.NoWildcard},
		{"a/#", false, o.NoWildcard},
	} {
		if got := mqttFault(tc.in, tc.filter, o); got != tc.want {
			t.Errorf("mqttFault(%q, filter=%v) = %q, want %q", tc.in, tc.filter, got, tc.want)
		}
	}
}

// 面板要钉的是两行数、那句命中判定与它的反面：改一个字，命中与否就换一句；
// 两格只填其一时不判命中——那时候问的是「它会收到什么」，不是「它像不像话」。
func TestMqttTopicTool(t *testing.T) {
	topic, filter := "home/basement/temperature", "home/#"
	tt := ui.NewTester(func() {
		MqttTopicTool("mqtt", &topic, &filter, MqttTopicToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Levels Copy")
	if got := tt.Clipboard(); got != "3" {
		t.Errorf("levels = %q, want 3", got)
	}
	// 字节而不是字符：65535 那条限的是 UTF-8 字节，一个汉字占三个。
	click(t, tt, "Bytes Copy")
	if got := tt.Clipboard(); got != "25" {
		t.Errorf("bytes = %q, want 25", got)
	}
	find(t, tt, "the filter matches that topic")
	missing(t, tt, "the filter does not match that topic")

	// 把过滤器收成一层：命中与否得跟着换，不能停在上一句。
	click(t, tt, "Filter")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("home/basement")
	tt.Frame()
	find(t, tt, "the filter does not match that topic")
	missing(t, tt, "the filter matches that topic")

	// 半截的通配符：报的是那一条规则，不是「写法不对」。
	click(t, tt, "Filter")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("home/+met")
	tt.Frame()
	find(t, tt, "+ has to fill a whole level")

	// 主题里带通配符：这一句只在主题那一格出现，别把它算到过滤器头上。
	click(t, tt, "Topic")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("home/+")
	tt.Frame()
	find(t, tt, "+ and # belong to a filter, not to a published topic")
	// 打完字宿主得跟着改——两格都是绑上去的，不是这一件自己抄一份。
	if topic != "home/+" || filter != "home/+met" {
		t.Errorf("hosts = %q/%q, want both as typed", topic, filter)
	}

	// $ 主题配首层通配符：不命中，而且那句得说明是「不命中」而不是「写错了」。
	topic, filter = "$SYS/broker/load", "+/broker/load"
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "the filter does not match that topic")
	missing(t, tt, "+ has to fill a whole level")

	// 空的层：连着两个斜杠，或者末尾多一个。
	topic, filter = "home//temperature", "home/#"
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "an empty level (two slashes in a row, or a trailing one)")
}

// 缺 label 或漏绑指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不算。
// 两格都空着时既不数层也不判命中——那是还没打字。提示不给就不占那一行。
func TestMqttTopicToolGuards(t *testing.T) {
	topic, filter := "a/b", ""
	panics(t, "MqttTopicTool without a label", func() {
		render(func() { MqttTopicTool("", &topic, &filter, MqttTopicToolOptions{}) })
	})
	panics(t, "MqttTopicTool without a topic pointer", func() {
		render(func() { MqttTopicTool("mqtt", nil, &filter, MqttTopicToolOptions{}) })
	})
	panics(t, "MqttTopicTool without a filter pointer", func() {
		render(func() { MqttTopicTool("mqtt", &topic, nil, MqttTopicToolOptions{}) })
	})

	topic = ""
	tt := ui.NewTester(func() {
		MqttTopicTool("mqtt", &topic, &filter, MqttTopicToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	missing(t, tt, "Levels Copy")
	missing(t, tt, "the filter matches that topic")
	missing(t, tt, "the filter does not match that topic")
	missing(t, tt, "65535 is the byte limit")

	topic = "a/b"
	tt2 := ui.NewTester(func() {
		MqttTopicTool("mqtt2", &topic, &filter, MqttTopicToolOptions{Hint: "65535 is the byte limit"})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	find(t, tt2, "65535 is the byte limit")
}
