# social

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Bookmark(c *ui.Context, saved *bool; o BookmarkOptions)`

Bookmark toggles saved state; cue Toggle.

### `CommentThread(c *ui.Context, comments []Comment; draft *string; o CommentThreadOptions)`

CommentThread shows nested comments and sends replies; cue Send.

### `Community(c *ui.Context, community CommunityData; joined *bool; o CommunityOptions)`

Community joins a community card; cue Toggle.

### `Feed(c *ui.Context, posts []PostData; fresh *bool; o FeedOptions)`

Feed lists posts and reveals new posts; cue Notify.

### `Followers(c *ui.Context, users []User; following *map[string]bool; o FollowersOptions)`

Followers follows back people in a list; cue Toggle.

### `Gift(c *ui.Context, gifts *[]GiftData; selected *int; o GiftOptions)`

Gift sends gifts with counts; cue Pop.

### `GroupCard(c *ui.Context, group GroupData; o GroupCardOptions)`

GroupCard shows group members and privacy.

### `Hashtag(c *ui.Context, tag string; count int; opened *bool; o HashtagOptions)`

Hashtag opens a tag chip with count; cue Tap.

### `Invite(c *ui.Context, link string; contacts []User; invited *map[string]bool; o InviteOptions)`

Invite copies a link and invites contacts; cue Pop.

### `Live(c *ui.Context, live LiveData; o LiveOptions)`

Live shows a live stream card with viewers.

### `MediaPost(c *ui.Context, images []ui.ImageSource)`

MediaPost shows an image grid of up to four.

### `Mentions(c *ui.Context, text *string; users []User; selected *string; o MentionsOptions)`

Mentions suggests people after @ while typing; cue Select.

### `NotificationsFeed(c *ui.Context, notifications []SocialNotification; o NotificationsFeedOptions)`

NotificationsFeed groups likes and follows.

### `PollPost(c *ui.Context, question string; choices *[]PollChoice; ends time.Time; voted *int; o PollPostOptions)`

PollPost collects votes with time left; cue Select.

### `Post(c *ui.Context, post PostData; state *PostState; o PostOptions)`

Post shows author, text, media, and actions.

### `PostActions(c *ui.Context, state *PostState; o PostActionsOptions)`

PostActions toggles like and save, comment and share; cue Pop.

### `PostComposer(c *ui.Context, draft *string; media ui.ImageSource; mediaAdded *bool; o PostComposerOptions)`

PostComposer edits text with count and media; cue Send.

### `ProfileBadges(c *ui.Context, badges []Badge)`

ProfileBadges shows badges earned by a profile.

### `ProfileComplete(c *ui.Context, steps []ProfileStep; o ProfileCompleteOptions)`

ProfileComplete shows steps needed to finish a profile.

### `ProfileHeader(c *ui.Context, user User; following *bool; o ProfileHeaderOptions)`

ProfileHeader shows a profile and follows; cue Toggle.

### `ProfileStats(c *ui.Context, posts int; followers int; following int; o ProfileStatsOptions)`

ProfileStats rolls post, follower, and following counts.

### `Question(c *ui.Context, question *QuestionData; vote *int; o QuestionOptions)`

Question shows a question with votes and answers; cue Tick.

### `Ranking(c *ui.Context, users []RankedUser; o RankingOptions)`

Ranking shows a weekly leaderboard.

### `ReactionBar(c *ui.Context, reactions *[]Reaction)`

ReactionBar toggles reactions and counts; cue Pop.

### `Repost(c *ui.Context, action *string; o RepostOptions)`

Repost chooses repost or quote from a menu; cue Pop.

### `Review(c *ui.Context, review ReviewData)`

Review shows a star review with photos.

### `ShareCount(c *ui.Context, count int; o ShareCountOptions)`

ShareCount rolls a share count.

### `SocialLinks(c *ui.Context, links []SocialLink; opened *string)`

SocialLinks opens icon links; cue Tap.

### `StoryRing(c *ui.Context, stories []Story; opened *string)`

StoryRing opens unseen story avatars; cue Open.

### `Testimonial(c *ui.Context, quote string; name string; role string)`

Testimonial shows a quote, name, and role.

### `Trending(c *ui.Context, topics []Topic; o TrendingOptions)`

Trending ranks trending topics.

### `UserCard(c *ui.Context, user User; open *bool)`

UserCard reveals a user hover card; cue Toggle.

### `Verified(c *ui.Context, label string; o VerifiedOptions)`

Verified shows a check badge with tooltip.

### `VoteArrows(c *ui.Context, score *int; vote *int; o VoteArrowsOptions)`

VoteArrows changes scores; cue Tick.

### `WhoToFollow(c *ui.Context, users []User; following *map[string]bool; o WhoToFollowOptions)`

WhoToFollow follows suggested people; cue Toggle.

## 类型

### `type Badge { ID, Name, Icon, Detail string }`

### `type BookmarkOptions { Save, Saved string }`

### `type Comment { ID, Text, Time string; Author User; Replies []Comment }`

### `type CommentThreadOptions { Placeholder, Reply string }`

### `type CommunityData { ID, Name, Description, Icon string; Members int; Cover ui.ImageSource; Faces []string }`

### `type CommunityOptions { Join, Joined, Members string }`

### `type FeedOptions { New string }`

### `type FollowersOptions { Title, FollowBack, Following, FollowsYou, Label string }`

### `type GiftData { ID, Name, Icon string; Count int }`

### `type GiftOptions { Send, Count string }`

### `type GroupCardOptions { Members string }`

### `type GroupData { ID, Name, Privacy, Icon string; Private bool; Members int; Faces []string }`

### `type HashtagOptions { Posts string }`

### `type InviteOptions { Title, Copy, Copied, Invite, Invited, Label string }`

### `type LiveData { ID, Title, Streamer string; Viewers int; Cover ui.ImageSource }`

### `type LiveOptions { Live, Viewers string }`

### `type MentionsOptions { Placeholder, Empty string }`

### `type NotificationsFeedOptions { Likes, Follows, Like, Follow, Two, Many string }`

### `type PollChoice { Text string; Votes int }`

### `type PollPostOptions { Left, Closed, Vote, Votes string; Remaining func( time.Duration) string }`

### `type PostActionsOptions { Like, Comment, Share, Save string }`

### `type PostComposerOptions { Placeholder, Media, Remove, Send, Count string; Limit int }`

### `type PostData { ID, Text, Time string; Author User; Media ui.ImageSource; Likes, Comments, Shares int }`

### `type PostOptions { Like, Comment, Share, Save string; Likes, Comments, Shares string }`

### `type PostState { Liked, Saved bool; Action string }`

### `type ProfileCompleteOptions { Title, Complete, Done string }`

### `type ProfileHeaderOptions { Follow, Following string }`

### `type ProfileStatsOptions { Posts, Followers, Following string }`

### `type ProfileStep { ID, Title string; Done bool }`

### `type QuestionData { ID, Title, Body string; Votes, Answers int; Tags []string }`

### `type QuestionOptions { Answer, Answers, Up, Down string }`

### `type RankedUser { User User; Score int }`

### `type RankingOptions { Title, Score string }`

### `type Reaction { ID, Name, Icon string; Count int; Active bool }`

### `type RepostOptions { Repost, Quote, RepostHint, QuoteHint string }`

### `type ReviewData { ID, Title, Time string; Author User; Rating int; Text string; Photos []ui.ImageSource }`

### `type ShareCountOptions { One, Label string }`

### `type SocialLink { ID, Name, Icon, URL string }`

### `type SocialNotification { ID, Kind, Time string; Actors []string }`

### `type Story { ID string; User User; Seen bool }`

### `type Topic { Tag, Category string; Posts int }`

### `type TrendingOptions { Title, Posts string }`

### `type User { ID, Name, Handle, Bio string; Avatar, Cover ui.ImageSource }`

### `type VerifiedOptions { Tooltip string }`

### `type VoteArrowsOptions { Up, Down string }`

### `type WhoToFollowOptions { Title, Follow, Following, Label string }`

