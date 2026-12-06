package flow

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// NodeRef is a node as the app's callbacks see it: what it is, and where
// it sits in the screen's own units.
type NodeRef struct {
	ID    string
	Title string
	Shape ShapeKind
	Box   Box
	Tag   string
}

func nodeRefOf(n Node) NodeRef {
	return NodeRef{ID: n.ID, Title: n.Title, Shape: n.Shape, Box: n.Box, Tag: n.Tag}
}

// LinkRef is a pipe as the app's callbacks see it: the link itself, and
// where on it the operator pointed, in the screen's own units. A branch
// that runs through the same place twice is told apart by that place.
type LinkRef struct {
	Link Link
	At   Point
}

// ViewOptions is what an operator may do to the screen, and how far. Its
// zero value lets nothing: a screen shown read-only in a fixed frame asks
// for none of it.
type ViewOptions struct {
	// EnableZoom adds the buttons that make the screen larger or smaller.
	EnableZoom bool
	// EnablePan lets the pointer drag the screen around, and leaves the
	// canvas free to scroll by wheel and trackpad.
	EnablePan bool
	// ShowFitButton adds the button that draws the whole screen at once.
	ShowFitButton bool
	// EnableHistory adds the two ways to roll the screen back and forth, the
	// buttons and the keys. It promises nothing on its own: only a screen
	// that has been through ResetHistory, or committed a change, has a state
	// to roll to. A wall screen is not being laid out, and an operator has
	// nothing there to undo.
	EnableHistory bool
	// EnableMinimap floats the whole screen at the canvas's far corner from
	// its toolbar, and a press on it moves the canvas there. A screen read
	// off a wall shows the whole of itself already, so it wants none.
	EnableMinimap bool
	// ShowPorts squares the two ends of every pipe, so a screen being laid
	// out shows where its leads plug in. A wall screen leaves them off: an
	// operator reads the plant, not how it is wired.
	ShowPorts bool
	// MinZoom and MaxZoom bound the zoom, and ZoomStep is how much a press
	// of a button takes, as a factor of what it is. Left alone they are
	// 0.2, 4 and 1.4.
	MinZoom  float32
	MaxZoom  float32
	ZoomStep float32
	// StaleAfter is how old a value may be before the screen shows it as
	// nothing rather than as what it was.
	StaleAfter time.Duration
}

func (o ViewOptions) min() float32 {
	if o.MinZoom > 0 {
		return o.MinZoom
	}
	return 0.2
}

func (o ViewOptions) max() float32 {
	if o.MaxZoom > 0 {
		return o.MaxZoom
	}
	return 4
}

func (o ViewOptions) step() float32 {
	if o.ZoomStep > 1 {
		return o.ZoomStep
	}
	return 1.4
}

// DiagramProps is everything a screen shows with: what to draw, where its
// values come from, what the operator may do to it, and what the app wants
// to hear back.
type DiagramProps struct {
	// Doc is the screen. A nil one shows an empty canvas rather than
	// panic, so a view built before the screen has loaded has something to
	// be.
	Doc *Doc
	// Palette is the screen's colors and measures; nil takes the theme's.
	Palette *Palette
	// Resolver answers for a tag as the screen builds. Values is what the
	// app pushed and reads ahead of it; neither is what the screen draws
	// inside a paint.
	Resolver Resolver
	Values   Snapshot
	// View is where the zoom, the pan and the choice live. The app keeps
	// it, and a nil one gives a screen that remembers nothing between
	// builds.
	View *View
	// Options is what the operator may do to the screen.
	Options ViewOptions
	// OnNodeClick takes the node the pointer chose, and OnNodeHover the
	// one it came onto or left, over telling which. A node chosen with the
	// keyboard is the same call: the nodes take the focus in turn and
	// answer Enter as they answer a press.
	OnNodeClick func(NodeRef)
	OnNodeHover func(NodeRef, bool)
	// OnLinkClick takes the pipe the pointer chose, where the pipes are
	// stroked rather than stood on, so an app can open the thing a line
	// runs between. A part of the plant painted there is what the operator
	// aimed at and keeps its own click, and a release that strayed is the
	// end of a pan rather than a choice.
	// Without it a pipe is only ever a
	// picture.
	OnLinkClick func(LinkRef)
	// Tooltip is what a node says about itself when the pointer waits on
	// it; nil says nothing. Its text is the app's to translate.
	Tooltip func(Node) string
	// Labels are the words the screen itself reads out: the states, the
	// marks and the toolbar. Its zero value speaks English, so an app that
	// translates everything else may leave this out entirely.
	Labels Labels
	// Change runs after the screen moved of its own accord, which today
	// means an undo or a redo: the document belongs to the app, so the app
	// refreshes what it shows beside the canvas. Without it the screen still
	// redraws, and only a panel is left out of date.
	Change func()
}

// Diagram shows a screen as a native component: one call in the app's own
// view, filling what the layout gives it.
//
//	flow.Diagram(c, flow.DiagramProps{
//		Doc: a.transmitter, Resolver: a.tags.Value, View: &a.diagramView,
//		Options: flow.ViewOptions{EnableZoom: true, EnablePan: true},
//	})
//
// It returns an element, which the app must not keep: only its Doc, its
// View and its handles outlive the build.
func Diagram(c *ui.Context, props DiagramProps) ui.Element {
	return newScreen(props).build(c)
}
