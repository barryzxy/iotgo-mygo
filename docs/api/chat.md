# chat

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Attachment(c *ui.Context, name string; bytes int64)`

Attachment is a file chip showing its size.

### `Bubble(c *ui.Context, m Message; o BubbleOptions)`

Bubble is one message, mine on the right in accent.

### `CallBanner(c *ui.Context, title string; joined *bool; o CallBannerOptions)`

CallBanner is a "call in progress" bar with join.

### `ChannelList(c *ui.Context, label string; channels []Channel; selected *int)`

ChannelList shows "#" channels with unread dots.

### `ChatEmpty(c *ui.Context, title string; text string; action string)`

ChatEmpty is an empty chat with a wave.

### `ChatHeader(c *ui.Context, name string; status string; image *ui.Bitmap; o ChatHeaderOptions)`

ChatHeader shows avatar, name, status and call buttons.

### `ChatSearch(c *ui.Context, label string; list []Message; query *string; jump *int; o ChatSearchOptions)`

ChatSearch finds messages; a click on one jumps to it.

### `ChatWindow(c *ui.Context, name string; status string; list []Message; onSend func(text string); o ChatWindowOptions)`

ChatWindow joins a header, a message list and a composer.

### `CodeMessage(c *ui.Context, lang string; code string; o CodeMessageOptions)`

CodeMessage is a code block bubble with copy.

### `Composer(c *ui.Context, draft *string; onSend func(text string); o ComposerOptions)`

Composer has attach, a text area and send; Enter sends.

### `ContactMessage(c *ui.Context, name string; image *ui.Bitmap; added *bool; o ContactMessageOptions)`

ContactMessage is a contact card in a bubble with add.

### `ConversationList(c *ui.Context, label string; items []Conversation; selected *int)`

ConversationList shows avatar, name, last line, time and unread.

### `DayDivider(c *ui.Context, label string)`

DayDivider is a day label between two lines; fades in.

### `DeletedMessage(c *ui.Context, o DeletedMessageOptions)`

DeletedMessage is a "Message deleted" placeholder; fades in.

### `EditedMessage(c *ui.Context, at time.Time; o EditedMessageOptions)`

EditedMessage is an "(edited)" mark whose tip shows the time.

### `EmojiBurst(c *ui.Context, emoji string)`

EmojiBurst is a big emoji message that bounces.

### `FloatingConversation(c *ui.Context, l *FloatingConversationState; s *ConversationState; o FloatingConversationOptions)`

FloatingConversation scrolls the transcript behind a floating composer, but

### `Forwarded(c *ui.Context, from string; m Message; o ForwardedOptions)`

Forwarded is a "forwarded from" header in a bubble.

### `GlassComposer(c *ui.Context, l *FloatingConversationState; draft *string; onSend func(text string); o GlassComposerOptions)`

GlassComposer keeps the draft, the actions and Enter, and swaps only the

### `Handoff(c *ui.Context, name string; image *ui.Bitmap; at time.Time; o HandoffOptions)`

Handoff is an "agent joined" event with an avatar.

### `HoldToRecord(c *ui.Context, label string; recording *bool; onCancel func(); o HoldToRecordOptions)`

HoldToRecord records while held; sliding away cancels.

### `ImageMessage(c *ui.Context, label string; image *ui.Bitmap; open *bool; o ImageMessageOptions)`

ImageMessage is an image bubble that opens large.

### `JumpToLatest(c *ui.Context, count int; o JumpToLatestOptions)`

JumpToLatest is a pill with a count after scrolling up.

### `LinkPreview(c *ui.Context, title string; host string; image *ui.Bitmap)`

LinkPreview is a title, host and image card; fades in.

### `LocationMessage(c *ui.Context, address string)`

LocationMessage is a map tile with pin and address.

### `MarkdownMessage(c *ui.Context, m Message)`

MarkdownMessage is a bubble rendered with ui/markdown.

### `Members(c *ui.Context, label string; online []string; offline []string; chosen *int; o MembersOptions)`

Members lists online and offline groups; a tap picks one.

### `Mention(c *ui.Context, name string)`

Mention is a highlighted "@name" in text.

### `MessageList(c *ui.Context, label string; list []Message; o MessageListOptions)`

MessageList groups bubbles by sender; new ones slide up.

### `MessageMenu(c *ui.Context, label string; chosen *int; o MessageMenuOptions; content func())`

MessageMenu shows reply, copy, edit and delete over hovered content.

### `MessageStatus(c *ui.Context, state SendState; retry func(); o MessageStatusOptions)`

MessageStatus shows a sending clock or a failed retry.

### `MessageTime(c *ui.Context, at time.Time; content func())`

MessageTime shows a message's time on hover.

### `OnlineBar(c *ui.Context, label string; names []string)`

OnlineBar shows avatars of who is online; new ones pop.

### `Pinned(c *ui.Context, sender string; text string; o PinnedOptions)`

Pinned is a pinned message bar; a click jumps.

### `PollMessage(c *ui.Context, question string; options []string; votes *[]int; chosen *int; o PollMessageOptions)`

PollMessage shows options with vote bars; bars grow.

### `QuickReplies(c *ui.Context, label string; replies []string; chosen *int)`

QuickReplies are reply chips; the tapped one sends.

### `ReactionPicker(c *ui.Context, label string; emoji []string; chosen *string)`

ReactionPicker is a row of emoji; it scales in.

### `Reactions(c *ui.Context, label string; items *[]Reaction)`

Reactions shows emoji counts; a tap toggles mine.

### `Receipt(c *ui.Context, state Delivery; o ReceiptOptions)`

Receipt shows sent, delivered and read checks; checks cross-fade.

### `ReplyQuote(c *ui.Context, sender string; text string; o ReplyQuoteOptions)`

ReplyQuote quotes a message; a click jumps to it.

### `Sticker(c *ui.Context, label string; image *ui.Bitmap; o StickerOptions)`

Sticker is a large image without a bubble; pops in.

### `StreamingMarkdown(c *ui.Context, m Message)`

StreamingMarkdown renders growing Markdown block by block.

### `SystemMessage(c *ui.Context, text string)`

SystemMessage is a centered muted event line.

### `Thread(c *ui.Context, replies int; open *bool; o ThreadOptions)`

Thread shows a reply count that opens a side thread.

### `Translate(c *ui.Context, original string; translated string; showTranslation *bool; o TranslateOptions)`

Translate toggles original and translation; it cross-fades.

### `Turn(c *ui.Context, outgoing bool; content func( *ui.Context))`

Turn lays one utterance out apart from its surface, such as a Bubble.

### `Typing(c *ui.Context, label string)`

Typing is three dots bouncing in a bubble.

### `UnreadDivider(c *ui.Context, label string)`

UnreadDivider is a "new messages" line that fades.

### `VoiceMessage(c *ui.Context, label string; levels []float64; length time.Duration; playing *bool; o VoiceMessageOptions)`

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

### `type ConversationState { Scroll ui.ScrollState (Scroll is where the transcript stands; hosts may read or set it.); paused bool; pauseY float32 }`

### `type DeletedMessageOptions { Text string }`

### `type Delivery { uint8 }`

### `type EditedMessageOptions { Mark string }`

### `type FloatingConversationOptions { JumpLabel string (JumpLabel names the button that resumes following. Required.); Content func( *ui.Context) (Content builds the turns, usually with Turn.); Composer func( *ui.Context) (Composer builds the docked input, usually a GlassComposer.); TopInset float32 (TopInset clears a header the transcript scrolls under; negative is zero.) }`

### `type FloatingConversationState { height float32; cardHeight float32; footerHeight float32 }`

### `type ForwardedOptions { From string }`

### `type GlassComposerOptions { Label, Placeholder string (Label names the editor, Placeholder hints while it is empty.); Send, Stop string (Send and Stop name the two pill actions.); Running bool (Running reports the host is still working.); Accessory func( *ui.Context) (Accessory holds controls in the card's bottom row, such as chips.); Footer func( *ui.Context) (Footer sits under the card, so the glass stays visually light.); OnStop func() (OnStop runs when Stop is clicked. Required while Running.); Lines int (Lines caps how tall the editor grows; zero gives six lines.) }`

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

