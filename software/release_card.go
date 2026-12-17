package software

// One published version, and the files under it. This file is the card the stream
// is made of; the columns that hold it are in shelf_view.go.
//
// The card is the unit because a release is the thing a person chooses - a version
// for a platform - and its files are the ways of taking it.

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// notesLines and notesRunes are the collapsed shape of a release's notes: the lines
// the card gives them before the text is cut, and how many runes still fit inside
// those lines once they wrap. The shelf opens a window onto a whole release stream,
// and a card whose notes run to a screen of their own pushes every version below it
// out of view - which is why the page starts folded.
const (
	notesLines = 3
	notesRunes = 150
)

// releaseCard is one published version: what it is, what it says about itself, and
// the files under it.
func (sw *Shelf) releaseCard(rel Release) {
	// The card that names this machine's platform is edged with the accent rather
	// than left looking like the others: the page can hold a dozen platforms, and
	// which of them can actually be installed here is the question the window is for.
	edge := s.Color(s.Palette.Border)
	if rel.Target == LocalTarget() {
		edge = s.Color(s.Palette.Accent)
	}
	card := kit.Card().Style(s.BorderColor(edge), s.Radius(theme.Radius(theme.RadiusLg)),
		s.Gap(theme.Space(1.5)), s.Padding(theme.InsetCard.Pad()), s.AlignSelf(s.Stretch),
		s.NoShrink(true), s.Overflow(s.Clip))
	kit.Lift(card).Children(func() {
		ui.Row().Style(s.Gap(theme.Space(1.5)), s.Align(s.Center), s.Overflow(s.Clip), s.NoShrink(true)).Children(func() {
			line(rel.App, 0.9, s.Palette.Text, s.NoShrink(true), s.FontWeight(s.Bold))
			line(rel.Version, 0.9, s.Palette.Accent, s.NoShrink(true))
			ui.Show(func() bool { return rel.IsCurrent }, func() {
				sw.badge(sw.w.Current, display.BadgeSuccess, "circle-check")
			})
			// The platform is a badge either way, so the row never reads as a version
			// floating above the files with nothing saying whose files they are.
			if rel.Target == LocalTarget() {
				sw.badge(sw.w.ThisMachineBadge, display.BadgeAccent, "monitor")
			} else {
				sw.badge(rel.Target, display.BadgeNeutral, "monitor")
			}
			ui.Show(func() bool { return rel.Channel != "" }, func() {
				sw.badge(rel.Channel, display.BadgeNeutral, "tag")
			})
			ui.Box().Style(s.Grow(1))
			// The two figures the release reports about itself are kept at the row's right
			// end so the name and version stay readable at any window width.
			ui.Show(func() bool { return rel.DownloadCount > 0 }, func() {
				line(sw.count(rel.DownloadCount), 0.8, s.Palette.TextMuted, s.NoShrink(true)).Tooltip(sw.w.DownloadsOf)
			})
			if when, ok := rel.BuiltTime(); ok {
				line(when.Format("2006-01-02"), 0.8, s.Palette.TextMuted, s.NoShrink(true)).Tooltip(sw.w.Built)
			}
		})
		sw.notesBlock(rel)
		for _, art := range ArtifactsFor(rel) {
			sw.artifactRow(rel, art)
		}
	})
}

// notesBlock is the publisher's own text, folded rather than dropped: a page of a dozen
// versions has to be scanned down before it can be read, while the person deciding
// against a version needs every line of the warning. The press gives them the whole
// text, and the words stay the service's - the page never cuts a sentence short and
// calls it a summary.
func (sw *Shelf) notesBlock(rel Release) {
	ui.Show(func() bool { return rel.Notes != "" }, func() {
		open := sw.notesOpen(rel.ID)
		text := ui.Text(rel.Notes).Style(s.FontSize(theme.FontSize(0.85)), s.TextColor(s.Palette.TextMuted),
			s.Width(s.Fill), s.LineHeight(1.5))
		if !open {
			text.Style(s.MaxLines(notesLines), s.Ellipsis("…"))
		}
		ui.Show(func() bool { return NotesOverflow(rel.Notes, notesLines, notesRunes) }, func() {
			// Unfolding and folding are two things, so they are two names and two arrows:
			// swapping the glyph alone leaves a screen reader and a hover both unable to
			// say what the press gives back. It is a real button rather than a clickable
			// line so it takes a tab stop and shows up in the accessibility tree.
			glyph, label := "chevron-down", sw.w.ShowNote
			if open {
				glyph, label = "chevron-up", sw.w.CollapseNote
			}
			fold := button.Button(label, button.ButtonOptions{Variant: button.ButtonGhost, Icon: glyph})
			fold.Key("shelf-notes-" + strconv.Itoa(int(rel.ID)))
			fold.Style(s.AlignSelf(s.Start), s.Shrink(0))
			fold.OnClick(func() { sw.ToggleNotes(rel.ID) })
		})
	})
}

// artifactRow is one file under a release: what it is called, what kind the service
// says it is, how big it is, and the presses that take it.
func (sw *Shelf) artifactRow(rel Release, art Artifact) {
	busy := sw.busy == art.ID
	held, landed := sw.Held(art.ID)
	canInstall := Installable(art.Kind, art.Name)

	ui.Row().Style(s.Gap(theme.Space(1.5)), s.Align(s.Center), s.Overflow(s.Clip), s.NoShrink(true),
		s.Radius(theme.Radius(theme.RadiusMd)), s.Background(s.Palette.Surface),
		s.Padding(theme.InsetChip.Pad())).Children(func() {
		ui.Icon(icon.Must(kindGlyph(art.Kind))).Style(s.Width(13), s.Height(13),
			s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		// The name keeps the row's leftover room and carries itself as a tip: the service
		// ships names long enough to not fit a narrow window, and the tip is where the
		// whole of one can be read without the row having to be wider than the screen.
		ui.Text(art.Name).Style(s.FontSize(theme.FontSize(0.85)), s.Grow(1), s.MinWidth(0),
			s.SingleLine(true), s.Ellipsis("…")).Tooltip(art.Name)
		// The kind is spelled out because the service's kinds are its own words, and a
		// row's file name does not always say: "update.json" is a manifest nobody would
		// install, and the badge is where the page says so.
		sw.badge(sw.kindWord(art.Kind, art.Name), display.BadgeNeutral, "")
		ui.Show(func() bool { return art.Size > 0 }, func() {
			line(FormatBytes(art.Size), 0.8, s.Palette.TextMuted, s.NoShrink(true))
		})
		// A guarded package's row says so in words rather than leaving the refusal to
		// arrive after a press: the catalogued address is empty for these on purpose, so
		// the page cannot show a link either.
		ui.Show(func() bool { return art.URL == "" }, func() {
			line(sw.w.NeedsSignIn, 0.8, s.Palette.Warning, s.NoShrink(true))
		})
		if busy {
			// The line is the download's own words: how far, and of how much. Where the
			// service declared no length there is only the figure to report, since a bar
			// that fills toward nothing would be invented.
			done := FormatBytes(sw.done)
			if sw.size > 0 {
				line(say(sw.w.ProgressOf, done, FormatBytes(sw.size)), 0.8, s.Palette.Accent, s.NoShrink(true))
			} else {
				line(done, 0.8, s.Palette.Accent, s.NoShrink(true))
			}
		}
		ui.Show(func() bool { return landed && !busy }, func() {
			// Once the file is on disk the row says where rather than offering a third
			// press: the download already happened, and the honest answer to "where is it"
			// is the folder it is in.
			open := button.IconButton(sw.w.ShowInFolder, "folder-open", button.IconButtonOptions{Flat: true, Dense: true})
			open.OnClick(func() { sw.Reveal(held) })
		})
		dl := button.Button(sw.w.Download, button.ButtonOptions{Variant: button.ButtonOutline, Busy: busy, Icon: "download"})
		dl.Style(s.AlignSelf(s.Center), s.Shrink(0))
		dl.OnClick(func() {
			if sw.busy != 0 {
				return
			}
			sw.Take(rel.App, art, false)
		})
		ui.Show(func() bool { return canInstall }, func() {
			in := button.Button(sw.w.Install, button.ButtonOptions{Variant: button.ButtonSolid, Busy: busy, Icon: "package"})
			in.Style(s.AlignSelf(s.Center), s.Shrink(0))
			in.OnClick(func() {
				if sw.busy != 0 {
					return
				}
				sw.Take(rel.App, art, true)
			})
		})
	})
}

// kindGlyph is the mark a file's row leads with. The glyph is a hint at the kind and
// never the whole of it - the word is in the badge beside it - so an unrecognised
// kind takes the plain file mark instead of nothing.
func kindGlyph(kind string) string {
	switch kind {
	case KindInstaller:
		return "package"
	case KindArchive:
		return "archive"
	case KindDelta:
		return "git-compare"
	case KindSums:
		return "shield-check"
	case KindScript:
		return "square-terminal"
	case KindManifest:
		return "file-text"
	}
	return "file"
}

// kindWord is a kind as the page names it. The service's own words are kept for
// anything this shelf has no name for, because inventing one would be the page
// describing a file it has not been told about.
//
// An installer also says its format, because one Linux release carries two rows the
// service both calls "installer" and a person cannot tell a .deb from an .rpm by that
// word — which is how a shelf ends up handing an rpm to the software centre. The format
// is spelled as the file name spells it, so the badge repeats something the row already
// shows instead of naming a category it made up.
func (sw *Shelf) kindWord(kind, name string) string {
	word := sw.kindName(kind)
	if kind == KindInstaller {
		if f := formatLabel(name); f != "" {
			return word + " " + f
		}
	}
	return word
}

// kindName is the kind's word on its own, before a row adds anything to it.
func (sw *Shelf) kindName(kind string) string {
	switch kind {
	case KindInstaller:
		return sw.w.KindInstaller
	case KindArchive:
		return sw.w.KindArchive
	case KindDelta:
		return sw.w.KindDelta
	case KindSums:
		return sw.w.KindSums
	case KindScript:
		return sw.w.KindScript
	case KindManifest:
		return sw.w.KindManifest
	case "":
		return sw.w.KindFile
	}
	return kind
}
