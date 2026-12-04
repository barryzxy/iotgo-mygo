# mail

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `CallControls(c *ui.Context, state *CallState; o CallControlsOptions)`

CallControls toggles call controls; cue Toggle.

### `CallScreen(c *ui.Context, caller string; started time.Time; ended *bool; o CallScreenOptions)`

CallScreen shows caller and timer; end cues Close.

### `ComposeWindow(c *ui.Context, value *Compose; o ComposeWindowOptions)`

ComposeWindow edits and sends mail; cue Send.

### `ContactCard(c *ui.Context, person Contact; action *string; o ContactCardOptions)`

ContactCard shows avatar, name, fields and actions; cue Tap.

### `Contacts(c *ui.Context, contacts []Contact; selected *string; o ContactsOptions)`

Contacts lists people under letters and selects one; cue Select.

### `Folders(c *ui.Context, folders []Folder; selected *string)`

Folders selects mail folders with counts; cue Select.

### `Inbox(c *ui.Context, mails []Mail; selected *string; o InboxOptions)`

Inbox lists mail, unread bold; cue Select.

### `IncomingCall(c *ui.Context, caller string; accepted *bool; declined *bool; o IncomingCallOptions)`

IncomingCall accepts or declines a pulsing call; cue Notify.

### `MailAttachments(c *ui.Context, attachments []Attachment; o MailAttachmentsOptions)`

MailAttachments shows attachment cards with sizes.

### `MailLabels(c *ui.Context, labels []MailLabel; selected *map[string]bool)`

MailLabels toggles colored labels; cue Toggle.

### `MailRow(c *ui.Context, m Mail; archived *bool)`

MailRow shows a message and swipes to archive; cue Swipe.

### `MailSearch(c *ui.Context, query *MailQuery; o MailSearchOptions)`

MailSearch edits text, sender, and filter chips.

### `MailThread(c *ui.Context, messages []ThreadMessage; open *map[string]bool)`

MailThread toggles collapsed messages; the last starts open; cue Toggle.

### `MessageTemplates(c *ui.Context, replies []SavedReply; selected *int; o MessageTemplatesOptions)`

MessageTemplates selects saved replies; cue Select.

### `Notification(c *ui.Context, notice Notice; opened *bool)`

Notification opens a notification row; cue Tap.

### `NotificationSettings(c *ui.Context, settings *[]NotificationSetting; o NotificationSettingsOptions)`

NotificationSettings toggles channels by event; cue Toggle.

### `OutOfOffice(c *ui.Context, value *AutoReply; o OutOfOfficeOptions)`

OutOfOffice edits automatic reply dates and message; cue Toggle.

### `Participants(c *ui.Context, participants []Participant; o ParticipantsOptions)`

Participants lists call participants with mute marks.

### `PriorityInbox(c *ui.Context, important []Mail; other []Mail; o PriorityInboxOptions)`

PriorityInbox groups important and other messages.

### `ReadingPane(c *ui.Context, mails []Mail; selected *string)`

ReadingPane shows selected mail beside the list.

### `Recipients(c *ui.Context, to *[]string; cc *[]string; bcc *[]string; o RecipientsOptions)`

Recipients edits To, Cc, and Bcc chips; cue Pop.

### `ScreenShare(c *ui.Context, sharing *bool; o ScreenShareOptions)`

ScreenShare stops the active share; cue Close.

### `SendLater(c *ui.Context, at *time.Time; o SendLaterOptions)`

SendLater selects a scheduled send time; cue Select.

### `Signature(c *ui.Context, text *string; o SignatureOptions)`

Signature edits a signature with live preview.

### `Snooze(c *ui.Context, at *time.Time; o SnoozeOptions)`

Snooze selects a later reading time; cue Select.

### `Spam(c *ui.Context, spam *bool; o SpamOptions)`

Spam marks a message as not spam; cue Tap.

### `UndoSend(c *ui.Context, visible *bool; o UndoSendOptions)`

UndoSend undoes a sent message; cue Close.

### `Unsubscribe(c *ui.Context, reasons []string; reason *string; confirmed *bool; o UnsubscribeOptions)`

Unsubscribe confirms a selected reason; cue Success.

### `VideoGrid(c *ui.Context, participants []Participant)`

VideoGrid shows participant tiles and speaker rings.

### `Voicemail(c *ui.Context, messages []VoiceMessage; playing *int; o VoicemailOptions)`

Voicemail plays messages and reveals transcripts; cue Toggle.

## 类型

### `type Attachment { Name string; Size int64 }`

### `type AutoReply { Enabled bool; Start, End time.Time; Message string }`

### `type CallControlsOptions { Mute, Video, Share, End string }`

### `type CallScreenOptions { End, Live, Ended string }`

### `type CallState { Muted, Video, Sharing, Ended bool }`

### `type Compose { To, Subject, Body string }`

### `type ComposeWindowOptions { Title, To, Subject, Body, Send string }`

### `type Contact { ID, Name, Email, Phone, Role string }`

### `type ContactCardOptions { Call, Message, Email, Phone string }`

### `type ContactsOptions { Empty string }`

### `type Folder { ID, Name, Icon string; Count int }`

### `type InboxOptions { Title, Unread, Empty string }`

### `type IncomingCallOptions { Accept, Decline, Calling, Accepted, Declined string }`

### `type Mail { ID, Sender, Subject, Preview, Body, Time string; Unread, Attached bool }`

### `type MailAttachmentsOptions { One, Many string }`

### `type MailLabel { ID, Name string; Color ui.Color }`

### `type MailQuery { Text, From string; Attachments, Links bool }`

### `type MailSearchOptions { Search, From, Attachments, Links string }`

### `type MessageTemplatesOptions { Title string }`

### `type Notice { ID, Text, Detail, Time, Icon string }`

### `type NotificationSetting { Event string; Email, Push bool }`

### `type NotificationSettingsOptions { Title, Email, Push, Toggle string }`

### `type OutOfOfficeOptions { Enabled, Start, End, Message, Range, Off, DateFormat string }`

### `type Participant { ID, Name string; Muted, Speaking bool }`

### `type ParticipantsOptions { Title, Speaking, Muted string }`

### `type PriorityInboxOptions { Important, Other, Empty string }`

### `type RecipientsOptions { To, Cc, Bcc, Remove string }`

### `type SavedReply { ID, Title, Body string }`

### `type ScreenShareOptions { Sharing, Detail, Stop string }`

### `type SendLaterOptions { Title, Tomorrow, Monday, Pick, Format string }`

### `type SignatureOptions { Title, Placeholder, Preview, Empty string }`

### `type SnoozeOptions { Title, Later, Tomorrow, Pick, Format string }`

### `type SpamOptions { Warning, Detail, NotSpam string }`

### `type ThreadMessage { ID, Sender, Body, Time string }`

### `type UndoSendOptions { Sent, Undo string }`

### `type UnsubscribeOptions { Title, Confirm, Done string }`

### `type VoiceMessage { ID, Sender, Time, Transcript string; Length time.Duration }`

### `type VoicemailOptions { Title, Play, Pause string }`

