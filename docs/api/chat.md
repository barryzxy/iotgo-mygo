# chat

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Attachment(name string; bytes int64) ui.Element`

Attachment is a file chip showing its size.

### `Bubble(m Message; o BubbleOptions) ui.Element`

Bubble is one message, mine on the right in accent.

### `CallBanner(title string; joined *bool; o CallBannerOptions) ui.Element`

CallBanner is a "call in progress" bar with join.

### `ChannelList(label string; channels []Channel; selected *int) ui.Element`

ChannelList shows "#" channels with unread dots.

### `ChatEmpty(title string; text string; action string) ui.Element`

ChatEmpty is an empty chat with a wave.

### `ChatHeader(name string; status string; image *ui.Bitmap; o ChatHeaderOptions) ui.Element`

ChatHeader shows avatar, name, status and call buttons.

### `ChatSearch(label string; list []Message; query *string; jump *int; o ChatSearchOptions) ui.Element`

ChatSearch finds messages; a click on one jumps to it.

### `ChatWindow(name string; status string; list []Message; onSend func(text string); o ChatWindowOptions) ui.Element`

ChatWindow joins a header, a message list and a composer.

### `CodeMessage(lang string; code string; o CodeMessageOptions) ui.Element`

CodeMessage is a code block bubble with copy.

### `Composer(draft *string; onSend func(text string); o ComposerOptions) ui.Element`

Composer has attach, a text area and send; Enter sends.

### `ContactMessage(name string; image *ui.Bitmap; added *bool; o ContactMessageOptions) ui.Element`

ContactMessage is a contact card in a bubble with add.

### `ConversationList(label string; items []Conversation; selected *int) ui.Element`

ConversationList shows avatar, name, last line, time and unread.

### `DayDivider(label string) ui.Element`

DayDivider is a day label between two lines; fades in.

### `DeletedMessage(o DeletedMessageOptions) ui.Element`

DeletedMessage is a "Message deleted" placeholder; fades in.

### `EditedMessage(at time.Time; o EditedMessageOptions) ui.Element`

EditedMessage is an "(edited)" mark whose tip shows the time.

### `EmojiBurst(emoji string) ui.Element`

EmojiBurst is a big emoji message that bounces.

### `FloatingConversation(l *FloatingConversationState; s *ConversationState; o FloatingConversationOptions) ui.Element`

FloatingConversation scrolls the transcript behind a floating composer, but

### `Forwarded(from string; m Message; o ForwardedOptions) ui.Element`

Forwarded is a "forwarded from" header in a bubble.

### `GlassComposer(l *FloatingConversationState; draft *string; onSend func(text string); o GlassComposerOptions) ui.Element`

GlassComposer keeps the draft, the actions and Enter, and swaps only the

### `Handoff(name string; image *ui.Bitmap; at time.Time; o HandoffOptions) ui.Element`

Handoff is an "agent joined" event with an avatar.

### `HoldToRecord(label string; recording *bool; onCancel func(); o HoldToRecordOptions) ui.Element`

HoldToRecord records while held; sliding away cancels.

### `ImageMessage(label string; image *ui.Bitmap; open *bool; o ImageMessageOptions) ui.Element`

ImageMessage is an image bubble that opens large.

### `JumpToLatest(count int; o JumpToLatestOptions) ui.Element`

JumpToLatest is a pill with a count after scrolling up.

### `LinkPreview(title string; host string; image *ui.Bitmap) ui.Element`

LinkPreview is a title, host and image card; fades in.

### `LocationMessage(address string) ui.Element`

LocationMessage is a map tile with pin and address.

### `MarkdownMessage(m Message) ui.Element`

MarkdownMessage is a bubble rendered with ui/markdown.

### `Members(label string; online []string; offline []string; chosen *int; o MembersOptions) ui.Element`

Members lists online and offline groups; a tap picks one.

### `Mention(name string) ui.Element`

Mention is a highlighted "@name" in text.

### `MessageList(label string; list []Message; o MessageListOptions) ui.Element`

MessageList groups bubbles by sender; new ones slide up.

### `MessageMenu(label string; chosen *int; o MessageMenuOptions; content func()) ui.Element`

MessageMenu shows reply, copy, edit and delete over hovered content.

### `MessageStatus(state SendState; retry func(); o MessageStatusOptions) ui.Element`

MessageStatus shows a sending clock or a failed retry.

### `MessageTime(at time.Time; content func()) ui.Element`

MessageTime shows a message's time on hover.

### `OnlineBar(label string; names []string) ui.Element`

OnlineBar shows avatars of who is online; new ones pop.

### `Pinned(sender string; text string; o PinnedOptions) ui.Element`

Pinned is a pinned message bar; a click jumps.

### `PollMessage(question string; options []string; votes *[]int; chosen *int; o PollMessageOptions) ui.Element`

PollMessage shows options with vote bars; bars grow.

### `QuickReplies(label string; replies []string; chosen *int) ui.Element`

QuickReplies are reply chips; the tapped one sends.

### `ReactionPicker(label string; emoji []string; chosen *string) ui.Element`

ReactionPicker is a row of emoji; it scales in.

### `Reactions(label string; items *[]Reaction) ui.Element`

Reactions shows emoji counts; a tap toggles mine.

### `Receipt(state Delivery; o ReceiptOptions) ui.Element`

Receipt shows sent, delivered and read checks; checks cross-fade.

### `ReplyQuote(sender string; text string; o ReplyQuoteOptions) ui.Element`

ReplyQuote quotes a message; a click jumps to it.

### `Sticker(label string; image *ui.Bitmap; o StickerOptions) ui.Element`

Sticker is a large image without a bubble; pops in.

### `StreamingMarkdown(m Message) ui.Element`

StreamingMarkdown renders growing Markdown block by block.

### `SystemMessage(text string) ui.Element`

SystemMessage is a centered muted event line.

### `Thread(replies int; open *bool; o ThreadOptions) ui.Element`

Thread shows a reply count that opens a side thread.

### `Translate(original string; translated string; showTranslation *bool; o TranslateOptions) ui.Element`

Translate toggles original and translation; it cross-fades.

### `Turn(outgoing bool; content func()) ui.Element`

Turn lays one utterance out apart from its surface, such as a Bubble.

### `Typing(label string) ui.Element`

Typing is three dots bouncing in a bubble.

### `UnreadDivider(label string) ui.Element`

UnreadDivider is a "new messages" line that fades.

### `VoiceMessage(label string; levels []float64; length time.Duration; playing *bool; o VoiceMessageOptions) ui.Element`

VoiceMessage is play, a waveform and the time left.

## 类型

### `type BubbleOptions { ShowTime bool (ShowTime shows the message time under the text.) }`

### `type CallBannerOptions { Join, Leave string }`

### `type Channel { Name string; Unread int }`

### `type ChatHeaderOptions { Voice, Video string }`

### `type ChatSearchOptions { Placeholder, Empty string }`

### `type ChatWindowOptions { Height float32 (Height of the message list; zero gives the default.); Avatar *ui.Bitmap; Header ChatHeaderOptions; Composer ComposerOptions }`

### `type CodeMessageOptions { Copy string }`

### `type ComposerOptions { Placeholder, Attach, Send string }`

### `type ContactMessageOptions { Add, Added string }`

### `type Conversation { Name, Last string; At time.Time; Unread int; Avatar *ui.Bitmap }`

### `type ConversationState { Scroll *ui.ScrollState (Scroll is where the transcript stands; hosts may read or set it. Leave it); paused bool; pauseY float32 }`

### `type DeletedMessageOptions { Text string }`

### `type Delivery { uint8 }`

### `type EditedMessageOptions { Mark string }`

### `type FloatingConversationOptions { JumpLabel string (JumpLabel names the button that resumes following. Required.); Content func() (Content builds the turns, usually with Turn.); Composer func() (Composer builds the docked input, usually a GlassComposer.); TopInset float32 (TopInset clears a header the transcript scrolls under; negative is zero.) }`

### `type FloatingConversationState { height float32; cardHeight float32; footerHeight float32 }`

### `type ForwardedOptions { From string }`

### `type GlassComposerOptions { Label, Placeholder string (Label names the editor, Placeholder hints while it is empty.); Send, Stop string (Send and Stop name the two pill actions.); Running bool (Running reports the host is still working.); Accessory func() (Accessory holds controls in the card's bottom row, such as chips.); Footer func() (Footer sits under the card, so the glass stays visually light.); OnStop func() (OnStop runs when Stop is clicked. Required while Running.); Lines int (Lines caps how tall the editor grows; zero gives six lines.) }`

### `type HandoffOptions { Joined string }`

### `type HoldToRecordOptions { Hint, CancelHint string }`

### `type ImageMessageOptions { Width float32 (Width of the thumbnail; zero gives the default.); Back, Forth, Close string }`

### `type JumpToLatestOptions { One, Many string }`

### `type MembersOptions { Online, Offline string }`

### `type Message { Sender, Text string; Mine bool; At time.Time }`

### `type MessageListOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type MessageMenuOptions { Reply, Copy, Edit, Delete string }`

### `type MessageStatusOptions { Sending, Failed, Retry string }`

### `type PinnedOptions { Label string (Label names the bar for assistive technology.) }`

### `type PollMessageOptions { Total string (Total words the vote count, "%d" taking it.) }`

### `type Reaction { Emoji string; Count int; Mine bool }`

### `type ReceiptOptions { Sent, Delivered, Read string }`

### `type ReplyQuoteOptions { Label string (Label names the quote for assistive technology.) }`

### `type SendState { uint8 }`

### `type StickerOptions { Size float32 (Size of the square side; zero gives the default.) }`

### `type ThreadOptions { One, Many string (One and Many word the count, "%d" taking it.) }`

### `type TranslateOptions { Show, Hide string }`

### `type VoiceMessageOptions { Play, Pause, Waveform string }`

## 常量

### `ContentWidth `

### `Delivered `

### `Failed `

### `Read `

### `Sending SendState`

### `Sent Delivery`

