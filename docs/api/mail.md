# mail

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `CallControls(state *CallState; o CallControlsOptions) ui.Element`

CallControls toggles call controls; cue Toggle.

### `CallScreen(caller string; started time.Time; ended *bool; o CallScreenOptions) ui.Element`

CallScreen shows caller and timer; end cues Close.

### `ComposeWindow(value *Compose; o ComposeWindowOptions) ui.Element`

ComposeWindow edits and sends mail; cue Send.

### `ContactCard(person Contact; action *string; o ContactCardOptions) ui.Element`

ContactCard shows avatar, name, fields and actions; cue Tap.

### `Contacts(contacts []Contact; selected *string; o ContactsOptions) ui.Element`

Contacts lists people under letters and selects one; cue Select.

### `Folders(folders []Folder; selected *string) ui.Element`

Folders selects mail folders with counts; cue Select.

### `Inbox(mails []Mail; selected *string; o InboxOptions) ui.Element`

Inbox lists mail, unread bold; cue Select.

### `IncomingCall(caller string; accepted *bool; declined *bool; o IncomingCallOptions) ui.Element`

IncomingCall accepts or declines a pulsing call; cue Notify.

### `MailAttachments(attachments []Attachment; o MailAttachmentsOptions) ui.Element`

MailAttachments shows attachment cards with sizes.

### `MailLabels(labels []MailLabel; selected *map[string]bool) ui.Element`

MailLabels toggles colored labels; cue Toggle.

### `MailRow(m Mail; archived *bool) ui.Element`

MailRow shows a message and swipes to archive; cue Swipe.

### `MailSearch(query *MailQuery; o MailSearchOptions) ui.Element`

MailSearch edits text, sender, and filter chips.

### `MailThread(messages []ThreadMessage; open *map[string]bool) ui.Element`

MailThread toggles collapsed messages; the last starts open; cue Toggle.

### `MessageTemplates(replies []SavedReply; selected *int; o MessageTemplatesOptions) ui.Element`

MessageTemplates selects saved replies; cue Select.

### `Notification(notice Notice; opened *bool) ui.Element`

Notification opens a notification row; cue Tap.

### `NotificationSettings(settings *[]NotificationSetting; o NotificationSettingsOptions) ui.Element`

NotificationSettings toggles channels by event; cue Toggle.

### `OutOfOffice(value *AutoReply; o OutOfOfficeOptions) ui.Element`

OutOfOffice edits automatic reply dates and message; cue Toggle.

### `Participants(participants []Participant; o ParticipantsOptions) ui.Element`

Participants lists call participants with mute marks.

### `PriorityInbox(important []Mail; other []Mail; o PriorityInboxOptions) ui.Element`

PriorityInbox groups important and other messages.

### `ReadingPane(mails []Mail; selected *string) ui.Element`

ReadingPane shows selected mail beside the list.

### `Recipients(to *[]string; cc *[]string; bcc *[]string; o RecipientsOptions) ui.Element`

Recipients edits To, Cc, and Bcc chips; cue Pop.

### `ScreenShare(sharing *bool; o ScreenShareOptions) ui.Element`

ScreenShare stops the active share; cue Close.

### `SendLater(at *time.Time; o SendLaterOptions) ui.Element`

SendLater selects a scheduled send time; cue Select.

### `Signature(text *string; o SignatureOptions) ui.Element`

Signature edits a signature with live preview.

### `Snooze(at *time.Time; o SnoozeOptions) ui.Element`

Snooze selects a later reading time; cue Select.

### `Spam(spam *bool; o SpamOptions) ui.Element`

Spam marks a message as not spam; cue Tap.

### `UndoSend(visible *bool; o UndoSendOptions) ui.Element`

UndoSend undoes a sent message; cue Close.

### `Unsubscribe(reasons []string; reason *string; confirmed *bool; o UnsubscribeOptions) ui.Element`

Unsubscribe confirms a selected reason; cue Success.

### `VideoGrid(participants []Participant) ui.Element`

VideoGrid shows participant tiles and speaker rings.

### `Voicemail(messages []VoiceMessage; playing *int; o VoicemailOptions) ui.Element`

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

### `type MailLabel { ID, Name string; Color s.Color }`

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

