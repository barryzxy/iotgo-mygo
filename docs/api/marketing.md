# marketing

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AnnouncePill(tag string; text string) ui.Element`

AnnouncePill is a tagged news link; cue Tap.

### `AppRating(score float64; counts [5]int; o AppRatingOptions) ui.Element`

AppRating is a store rating summary; counts[0] holds five stars.

### `Awards(awards []Award; o AwardsOptions) ui.Element`

Awards is a row of award badges.

### `BentoFeatures(tiles []Bento; o BentoFeaturesOptions) ui.Element`

BentoFeatures lays features out in tiles of two widths.

### `BillingSwitch(monthly float64; perYear float64; yearly *bool; o BillingSwitchOptions) ui.Element`

BillingSwitch flips monthly and yearly billing; cue Toggle.

### `BlogCard(p Post; o BlogCardOptions) ui.Element`

BlogCard is a post card with a cover; cue Tap.

### `BlogList(posts []Post; opened *string; o BlogListOptions) ui.Element`

BlogList lists posts by title; cue Tap.

### `Byline(author string; photo *ui.Bitmap; date time.Time; o BylineOptions) ui.Element`

Byline is an author with the date and read time.

### `CTA(title string; text string; act string; o CTAOptions) ui.Element`

CTA is a call-to-action band with one action; cue Tap.

### `Careers(roles []Opening; opened *string; o CareersOptions) ui.Element`

Careers lists open roles by team; cue Tap.

### `CaseStudy(cs Case; o CaseStudyOptions) ui.Element`

CaseStudy is a customer story card; cue Tap.

### `Changelog(releases []Release; o ChangelogOptions) ui.Element`

Changelog lists release notes, newest first.

### `ContactSection(info []ContactInfo; form *ContactForm; sent *bool; o ContactSectionOptions) ui.Element`

ContactSection is contact info beside a form; cue Success.

### `CookieBanner(consent *Consent; o CookieBannerOptions) ui.Element`

CookieBanner asks for cookie consent; cue Tap.

### `Download(platforms []Platform; o DownloadOptions) ui.Element`

Download offers the app per platform; cue Tap.

### `FAQ(items []QA; open *string; o FAQOptions) ui.Element`

FAQ opens one answer at a time; cue Toggle.

### `FeatureGrid(features []Feature; o FeatureGridOptions) ui.Element`

FeatureGrid lays features out in a grid; they stagger in.

### `FeatureRow(rows []Showcase; o FeatureRowOptions) ui.Element`

FeatureRow sets text beside media, sides alternating.

### `Hero(title string; text string; primary string; secondary string; o HeroOptions) ui.Element`

Hero is a headline with two actions; cue Tap.

### `HeroSplit(title string; text string; act string; media *ui.Bitmap; o HeroSplitOptions) ui.Element`

HeroSplit is a hero with media beside; cue Tap.

### `History(steps []Milestone; o HistoryOptions) ui.Element`

History is a company timeline.

### `HowItWorks(steps []HowStep; o HowItWorksOptions) ui.Element`

HowItWorks shows two to six numbered steps.

### `Integrations(apps []Integration; opened *string; o IntegrationsOptions) ui.Element`

Integrations is a grid of app tiles; cue Tap.

### `LaunchCountdown(launch time.Time; o LaunchCountdownOptions) ui.Element`

LaunchCountdown counts down to a launch.

### `LogoCloud(logos []Logo; o LogoCloudOptions) ui.Element`

LogoCloud scrolls customer logos in a loop; hover pauses it.

### `Newsletter(email *string; sent *bool; o NewsletterOptions) ui.Element`

Newsletter signs up a valid email; cue Success.

### `Partners(tiers []PartnerTier; o PartnersOptions) ui.Element`

Partners shows partner tiers, the top one larger.

### `PlanCompare(plans []string; rows []CompareRow; o PlanCompareOptions) ui.Element`

PlanCompare is a feature matrix; it scrolls when narrow.

### `PricingCard(p Plan; o PricingCardOptions) ui.Element`

PricingCard is one plan with its features; cue Tap.

### `PricingTable(plans []Plan; picked *string; o PricingTableOptions) ui.Element`

PricingTable sets plans side by side; cue Tap.

### `PromoBanner(text string; code string; o PromoBannerOptions) ui.Element`

PromoBanner is a promo strip whose code copies; cue Pop.

### `PublicRoadmap(items []RoadItem; o PublicRoadmapOptions) ui.Element`

PublicRoadmap shows planned, in progress and done.

### `SiteFooter(brand string; columns []FooterColumn; o SiteFooterOptions) ui.Element`

SiteFooter shows links, socials and legal text; cue Tap.

### `SiteNav(brand string; links []string; active *string; act string; o SiteNavOptions) ui.Element`

SiteNav folds its links into a menu; cue Open.

### `SocialProof(faces []Face; count int; o SocialProofOptions) ui.Element`

SocialProof is overlapping avatars and a loved-by count.

### `StatsBand(stats []Stat; o StatsBandOptions) ui.Element`

StatsBand shows big numbers that count up on arrival.

### `Team(members []Member; o TeamOptions) ui.Element`

Team lays people out in a grid of lifting cards.

### `Testimonials(quotes []Quote; at *int; o TestimonialsOptions) ui.Element`

Testimonials pages through quotes; cue Swipe.

### `VersusTable(us string; them string; rows []Versus; o VersusTableOptions) ui.Element`

VersusTable compares us with them.

### `Waitlist(email *string; place *int; o WaitlistOptions) ui.Element`

Waitlist joins an email, showing its place; cue Success.

## 类型

### `type AppRatingOptions { Store, Icon, Ratings, One string }`

### `type Award { Title, Org, Year, Icon string }`

### `type AwardsOptions { Title string }`

### `type Bento { Icon, Title, Text string; Wide bool; Media *ui.Bitmap }`

### `type BentoFeaturesOptions { Title, Text string }`

### `type BillingSwitchOptions { Monthly, Yearly, Save, Currency, Per, Billed string }`

### `type BlogCardOptions {  PostWords }`

### `type BlogListOptions { Title, Empty string;  PostWords }`

### `type BylineOptions { Role string; Minutes int;  PostWords }`

### `type CTAOptions { Note string }`

### `type CareersOptions { Title, All, Empty, Count, One string; Team *string }`

### `type Case { Company, Icon, Quote, Name, Role string; Photo, Cover *ui.Bitmap; Metrics []Metric }`

### `type CaseStudyOptions { Read string }`

### `type Cell { Included bool; Text string }`

### `type Change { Kind ChangeKind; Text string }`

### `type ChangeKind { int }`

### `type ChangelogOptions { Title, Date, Latest string; Kinds [3]string }`

### `type CompareRow { Feature string; Cells []Cell }`

### `type Consent { Decided, Analytics, Marketing bool }`

### `type ContactForm { Name, Email, Text string }`

### `type ContactInfo { Icon, Label, Value string }`

### `type ContactSectionOptions { Title, Text, Name, Email, Message, Send, Sent string }`

### `type CookieBannerOptions { Open *bool; Text, Accept, Settings, Save, Saved, Change string; Necessary, Analytics, Marketing, Always string }`

### `type Countdown { Secs int64; Parts [4]string }`

### `type DownloadOptions { Title, Text, Get string; Opened *string }`

### `type FAQOptions { Title string }`

### `type Face { Name string; Photo *ui.Bitmap }`

### `type Feature { Icon, Title, Text string }`

### `type FeatureGridOptions { Title, Text string; Columns int }`

### `type FeatureRowOptions { Title, Text string }`

### `type FooterColumn { Title string; Links []Link }`

### `type HeroOptions { Eyebrow string }`

### `type HeroSplitOptions { Eyebrow string; Points []string }`

### `type HistoryOptions { Title, Text string }`

### `type HowItWorksOptions { Title, Text string }`

### `type HowStep { Title, Text, Icon string }`

### `type Integration { Name, Text, Icon string; Connected bool }`

### `type IntegrationsOptions { Title, Text, Connected string }`

### `type LaunchCountdownOptions { Title, Text, Live string; Units [4]string }`

### `type Link { Label, URL string }`

### `type Logo { Name, Icon string }`

### `type LogoCloudOptions { Title string }`

### `type Member { Name, Role string; Photo *ui.Bitmap }`

### `type Metric { Value, Label string }`

### `type Milestone { Year, Title, Text, Icon string }`

### `type NewsletterOptions { Title, Text, Label, Send, Sent, Note string }`

### `type Opening { Title, Team, Place, Kind string }`

### `type Partner { Name, Icon, Text string }`

### `type PartnerTier { Name string; Partners []Partner }`

### `type PartnersOptions { Title, Text string }`

### `type Plan { Name, Text string; Monthly, Yearly float64; Features []string; Highlight bool; Badge string }`

### `type PlanCompareOptions { Title, Highlight, Yes, No string }`

### `type PlanWords { Currency, Per, Free, Choose, Start, Current string }`

### `type Platform { Name, Icon, Note, URL string }`

### `type Post { Title, Excerpt, Tag, Author string; Photo, Cover *ui.Bitmap; Date time.Time; Minutes int }`

### `type PostWords { Date, Read string }`

### `type PricingCardOptions {  PlanWords; Yearly, Current bool }`

### `type PricingTableOptions {  PlanWords; Yearly bool }`

### `type PromoBannerOptions { Copy, Copied string }`

### `type PublicRoadmapOptions { Title, Text, Empty, Vote, Votes string; Stages [3]string }`

### `type QA { Question, Answer string }`

### `type Quote { Text, Name, Role string; Photo *ui.Bitmap; Rating int }`

### `type Release { Version, Title string; Date time.Time; Changes []Change }`

### `type RoadItem { Title, Text string; Stage RoadStage; Votes int }`

### `type RoadStage { int }`

### `type Showcase { Eyebrow, Title, Text string; Points []string; Media *ui.Bitmap }`

### `type SiteFooterOptions { Tagline, Legal string; Socials []Social; Opened *string }`

### `type SiteNavOptions { Menu string }`

### `type Social { Label, Icon, URL string }`

### `type SocialProofOptions { Text string; Rating float64 }`

### `type Stat { Value float64; Decimals int; Prefix, Suffix, Label string }`

### `type StatsBandOptions { Title string }`

### `type TeamOptions { Title, Text string; Columns int }`

### `type TestimonialsOptions { Title, Prev, Next, Dot string }`

### `type Versus { Feature string; Us, Them bool }`

### `type VersusTableOptions { Title, Yes, No string }`

### `type WaitlistOptions { Title, Text, Label, Join, Waiting, Place, Joined string; Count int; Recent []string }`

## 常量

### `ChangeFixed `

### `ChangeImproved `

### `ChangeNew ChangeKind`

### `RoadBuilding `

### `RoadPlanned RoadStage`

### `RoadShipped `

