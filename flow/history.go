package flow

// History 保存某值的可撤销快照。
type History[T any] struct {
	past   []T
	future []T
	limit  int
}

// NewHistory 返回最多保留 limit 个状态的栈。
func NewHistory[T any](limit int) *History[T] {
	if limit < 1 {
		limit = 1
	}
	return &History[T]{limit: limit}
}

// Push 记录新状态并丢弃重做分支。
func (h *History[T]) Push(v T) {
	h.past = append(h.past, v)
	if len(h.past) > h.limit {
		h.past = append(h.past[:0], h.past[1:]...)
	}
	h.future = h.future[:0]
}

// Current 返回最新状态，或零值。
func (h *History[T]) Current() T {
	if len(h.past) == 0 {
		var zero T
		return zero
	}
	return h.past[len(h.past)-1]
}

// CanUndo 报告是否存在更旧的状态。
func (h *History[T]) CanUndo() bool { return len(h.past) > 1 }

// CanRedo 报告是否存在已回滚的状态。
func (h *History[T]) CanRedo() bool { return len(h.future) > 0 }

// Undo 后退一步并返回该状态。
func (h *History[T]) Undo() T {
	if !h.CanUndo() {
		return h.Current()
	}
	last := len(h.past) - 1
	h.future = append(h.future, h.past[last])
	h.past = h.past[:last]
	return h.Current()
}

// Redo 前进一步并返回该状态。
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
