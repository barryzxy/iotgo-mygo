package flow

// History holds undoable snapshots of a value.
type History[T any] struct {
	past   []T
	future []T
	limit  int
}

// NewHistory returns a stack keeping at most limit states.
func NewHistory[T any](limit int) *History[T] {
	if limit < 1 {
		limit = 1
	}
	return &History[T]{limit: limit}
}

// Push records a new state and drops the redo branch.
func (h *History[T]) Push(v T) {
	h.past = append(h.past, v)
	if len(h.past) > h.limit {
		h.past = append(h.past[:0], h.past[1:]...)
	}
	h.future = h.future[:0]
}

// Current returns the newest state, or the zero value.
func (h *History[T]) Current() T {
	if len(h.past) == 0 {
		var zero T
		return zero
	}
	return h.past[len(h.past)-1]
}

// CanUndo reports whether an older state exists.
func (h *History[T]) CanUndo() bool { return len(h.past) > 1 }

// CanRedo reports whether a rolled-back state exists.
func (h *History[T]) CanRedo() bool { return len(h.future) > 0 }

// Undo steps back one state and returns it.
func (h *History[T]) Undo() T {
	if !h.CanUndo() {
		return h.Current()
	}
	last := len(h.past) - 1
	h.future = append(h.future, h.past[last])
	h.past = h.past[:last]
	return h.Current()
}

// Redo steps forward one state and returns it.
func (h *History[T]) Redo() T {
	if !h.CanRedo() {
		return h.Current()
	}
	last := len(h.future) - 1
	v := h.future[last]
	h.future = h.future[:last]
	h.past = append(h.past, v)
	return v
}
