# form

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionBar(c *ui.Context, dirty bool; o ActionBarOptions; content func())`

ActionBar scrolls content above a Save bar shown when dirty.

### `AddressForm(c *ui.Context, value *input.Address; country *string; countries []string; o AddressFormOptions)`

AddressForm edits a country and a street address.

### `AdvancedSearch(c *ui.Context, fields []string; rules *[]Rule; o AdvancedSearchOptions)`

AdvancedSearch edits field, operator and value rules.

### `AutosaveForm(c *ui.Context, edits *uint64; o AutosaveFormOptions; content func())`

AutosaveForm reports Changed a pause after content bumps *edits.

### `BugReport(c *ui.Context, value *Bug; severities []string; o BugReportOptions)`

BugReport takes title, steps, severity and an attached file.

### `ConditionalField(c *ui.Context, label string; on *bool; content func())`

ConditionalField shows content under a switch; its height springs.

### `Consent(c *ui.Context, terms string; agreed *bool; o ConsentOptions)`

Consent is a terms check that enables its submit button.

### `ContactForm(c *ui.Context, value *Contact; o ContactFormOptions)`

ContactForm takes name, email and message; Send enables when valid.

### `DirtyBar(c *ui.Context, dirty bool; o DirtyBarOptions)`

DirtyBar slides up with Discard and Save while dirty.

### `DynamicFields(c *ui.Context, fields *[]DynamicField; kinds []string; o DynamicFieldsOptions)`

DynamicFields adds and removes fields of chosen kinds.

### `ErrorSummary(c *ui.Context, errors []feedback.FormError; o ErrorSummaryOptions)`

ErrorSummary counts the form's errors; each focuses its field.

### `FeedbackForm(c *ui.Context, value *Feedback; o FeedbackFormOptions)`

FeedbackForm takes stars and a comment; Send enables once rated.

### `Field(c *ui.Context, label string; content func())`

Field labels the control content builds; clicking the label focuses or toggles

### `FieldGroup(c *ui.Context, label string; o FieldGroupOptions; control func())`

FieldGroup labels a control; its error shakes in.

### `Fieldset(c *ui.Context, legend string; o FieldsetOptions; content func())`

Fieldset frames fields under a legend; it fades in.

### `FileField(c *ui.Context, label string; path *string; o FileFieldOptions)`

FileField takes a dropped file; browse opens the caller's picker.

### `FilterPanel(c *ui.Context, facets []Facet; selected *[]Filter; o FilterPanelOptions)`

FilterPanel checks facet options with counts and clears them.

### `Form(c *ui.Context, content func())`

Form lays its Fields macOS-style: labels in one right-aligned column beside

### `FormCard(c *ui.Context, title string; o FormCardOptions; content func())`

FormCard holds titled fields on a card; it rises in.

### `FormResult(c *ui.Context, outcome Outcome; o FormResultOptions; content func())`

FormResult swaps the form for a success or error panel.

### `FormRow(c *ui.Context, fields []func())`

FormRow sets fields side by side, stacking them when narrow.

### `FormSection(c *ui.Context, title string; o FormSectionOptions; content func())`

FormSection groups fields under a title; it fades in.

### `HelpPopover(c *ui.Context, label string; help string)`

HelpPopover is a "?" button opening help in a popover.

### `ImageField(c *ui.Context, label string; path *string; preview *ui.Bitmap; o ImageFieldOptions)`

ImageField previews the caller's decoded image; pick opens its picker.

### `InlineForm(c *ui.Context, label string; value *string; o InlineFormOptions)`

InlineForm is an input and a submit for non-blank text.

### `InviteForm(c *ui.Context, emails *[]string; role *string; roles []string; o InviteFormOptions)`

InviteForm collects emails as chips and a role to invite.

### `LoginBox(c *ui.Context, value *Login; o LoginBoxOptions)`

LoginBox takes email, password and remember on a card.

### `NewsletterForm(c *ui.Context, email *string; o NewsletterFormOptions)`

NewsletterForm takes an email; on subscribe a thank-you swaps in.

### `NumberRange(c *ui.Context, label string; low *float64; high *float64; lo float64; hi float64; step float64; o NumberRangeOptions)`

NumberRange edits low and high, pushing one to keep order.

### `PaymentForm(c *ui.Context, value *Payment; o PaymentFormOptions)`

PaymentForm takes card, expiry, CVC and name, then pays.

### `ProfileForm(c *ui.Context, value *Profile; o ProfileFormOptions)`

ProfileForm edits name, bio and links beside an avatar.

### `QuestionBlock(c *ui.Context, prompt string; answer *string; o QuestionBlockOptions)`

QuestionBlock asks a prompt with a hint and counted answer.

### `RequiredLegend(c *ui.Context, o RequiredLegendOptions)`

RequiredLegend explains the required mark; it fades in.

### `ReviewStep(c *ui.Context, sections []ReviewSection; edit *int; o ReviewStepOptions)`

ReviewStep summarizes sections; Edit sets *edit to that section.

### `ScheduleField(c *ui.Context, label string; at *time.Time; o ScheduleFieldOptions)`

ScheduleField edits the date and the time of one moment.

### `SettingsForm(c *ui.Context, groups []SettingGroup)`

SettingsForm lays out grouped switch and select rows.

### `SettingsPage(c *ui.Context, category *string; cats []SettingsCategory; o SettingsPageOptions)`

SettingsPage is a category rail over searchable rows.

```go
root, panel := form.SettingsPage(c, &a.category, a.categories, form.SettingsPageOptions{Title: "Device"})
// The item carries its own control: Toggle for a bare switch, otherwise Build.
// A wide control sets Stacked so it drops under the title across the row.
```

### `ShippingForm(c *ui.Context, value *Shipping; speeds []Speed; o ShippingFormOptions)`

ShippingForm edits an address and picks a delivery speed card.

### `StepHeader(c *ui.Context, steps []string; current int)`

StepHeader numbers steps; connectors fill and the current step pops.

### `Survey(c *ui.Context, questions []Question; answers *[]int; o SurveyOptions)`

Survey asks one question at a time; -1 means unanswered.

### `TypeToConfirm(c *ui.Context, name string; typed *string; o TypeToConfirmOptions)`

TypeToConfirm enables a destructive action once name is typed exactly.

### `Wizard(c *ui.Context, steps []string; current *int; page func(i int); o WizardOptions)`

Wizard pages through steps with Back and Next; pages slide.

## 类型

### `type ActionBarOptions { Save, Cancel string (Save and Cancel are button copy.) }`

### `type AddressFormOptions { Country string (Country labels the select; Address labels the rows.); Address input.AddressFieldOptions }`

### `type AdvancedSearchOptions { Operators []string (Operators default to contains, is, is not and starts with.); FieldLabel, OpLabel, ValueLabel, Remove, Add, Search string (The rest are labels and button copy.) }`

### `type AutosaveFormOptions { Delay time.Duration (Delay is the pause before saving; one second when zero.); Saving, Saved string (Saving and Saved are status copy.) }`

### `type Bug { Title, Steps, Severity, Attachment string }`

### `type BugReportOptions { Title, Steps, Severity, Attachment, Send string (Labels and button copy; Attach tunes the file field.); Attach FileFieldOptions }`

### `type ConsentOptions { Submit string (Submit labels the button the check enables.) }`

### `type Contact { Name, Email, Message string }`

### `type ContactFormOptions { Name, Email, Message, Send string (Labels first, then the error messages.); NameError, EmailError, MessageError string }`

### `type DirtyBarOptions { Message, Discard, Save string (Message, Discard and Save are caller copy.) }`

### `type DynamicField { Kind, Value string }`

### `type DynamicFieldsOptions { Kind, Add, Remove string (Kind labels the type select; Add and Remove label buttons.) }`

### `type ErrorSummaryOptions { Title string (Title formats the error count in.) }`

### `type Facet { Title string; Options []string; Counts []int }`

### `type Feedback { Rating int; Comment string }`

### `type FeedbackFormOptions { Rating, Comment, Send string (Rating, Comment and Send are labels.) }`

### `type FieldGroupOptions { Help, Error string (Help and Error are caller copy; errors mark controls invalid.) }`

### `type FieldsetOptions { Disabled bool (Disabled disables every field inside.) }`

### `type FileFieldOptions { Empty, Browse, Remove string (Empty, Browse and Remove are caller copy.) }`

### `type Filter { Facet, Option string }`

### `type FilterPanelOptions { Clear string (Clear is the clear button's copy.) }`

### `type FormCardOptions { Description, Submit, Cancel string (Description, Submit and Cancel are caller copy.) }`

### `type FormResultOptions { SuccessTitle, SuccessText, Done, ErrorTitle, ErrorText, Retry string (Copy for the success and error panels.) }`

### `type FormSectionOptions { Description string (Description is caller copy under the title.) }`

### `type ImageFieldOptions { Empty, Choose, Replace, Remove string (Empty, Choose, Replace and Remove are caller copy.) }`

### `type InlineFormOptions { Placeholder, Submit string (Placeholder and Submit are caller copy.) }`

### `type InviteFormOptions { Emails, Placeholder, Role, Send, EmailError string (Labels, placeholder, button copy and the bad-address error.) }`

### `type Login { Email, Password string; Remember bool }`

### `type LoginBoxOptions { Email, Password, Remember, Submit string (Email, Password, Remember and Submit are labels.); Error string (Error is the caller's sign-in failure; it shakes in.) }`

### `type NewsletterFormOptions { Label, Placeholder, Subscribe, Done string (Label, Placeholder, Subscribe and Done are caller copy.) }`

### `type NumberRangeOptions { From, To string (From and To name the two inputs.) }`

### `type Outcome { int }`

### `type Payment { Number, Expiry, CVC, Name string }`

### `type PaymentFormOptions { Name, Pay string (Name and Pay are labels; the rest tune card fields.); Card input.CardNumberFieldOptions; Expiry input.ExpiryFieldOptions; CVC input.CVCFieldOptions }`

### `type Profile { Name, Bio string; Links []string; Avatar *ui.Bitmap }`

### `type ProfileFormOptions { Name, Bio, Links, Link, Remove, AddLink, Save, NameError string (Labels, button copy and the name error.) }`

### `type Question { Text string; Options []string }`

### `type QuestionBlockOptions { Hint, Placeholder string (Hint and Placeholder are copy; Max is 280 when zero.); Max int }`

### `type RepeaterOptions { Add, Remove string (Add is button copy; Remove formats the group number in.) }`

### `type RequiredLegendOptions { Text string (Text follows the mark; "Required" when empty.) }`

### `type ReviewSection { Title string; Items []display.KeyValuePair }`

### `type ReviewStepOptions { Edit, EditFor string (Edit is the link text; EditFor formats its accessible name.) }`

### `type Rule { Field, Op, Value string }`

### `type ScheduleFieldOptions { Date, Time string (Date and Time name the two inputs.) }`

### `type Setting { Title, Description string; On *bool; Choice *string; Choices []string; Control func(c *ui.Context) ui.Element (Control draws its own widget, ahead of On or Choice.); Stacked bool (Stacked puts Control under the text across the row's width, for a control) }`

### `type SettingGroup { Title string; Settings []Setting }`

### `type SettingsCategory { ID, Title, Icon string; Sections []SettingsSection }`

### `type SettingsItem { ID, Title, Description string; Build func(c *ui.Context); Toggle *bool (Toggle 绑一个布尔字段，非 nil 时 SettingsPage 自动画裸开关（choice.SwitchOnly），); Stacked bool (Stacked puts the control under the text across the row's width. A wide) }`

### `type SettingsPageOptions { Title string (Title heads the whole page.); SearchLabel string (SearchLabel names the field for readers.); SearchPlaceholder string (SearchPlaceholder is the field's own copy.); ResultsTitle string (ResultsTitle heads matches from every category.); EmptyText string (EmptyText shows when nothing matches.) }`

### `type SettingsSection { ID, Title string; Items []SettingsItem }`

### `type Shipping { Address input.Address; Speed string }`

### `type ShippingFormOptions { Delivery string (Delivery titles the speed cards; Address labels the rows.); Address input.AddressFieldOptions }`

### `type Speed { Name, Detail string }`

### `type SurveyOptions { Progress, Back, Done string (Progress formats "%d of %d"; Back and Done are copy.) }`

### `type TypeToConfirmOptions { Prompt, Action string (Prompt formats the name in; Action labels the button.) }`

### `type WizardOptions { Back, Next, Finish string (Back, Next and Finish are button copy.) }`

## 常量

### `Failed `

### `Pending Outcome`

### `Succeeded `

