package buffer

type Line struct {
	Data []byte
	next *Line
	prev *Line
}

// Next returns the next line in the buffer, or nil if at the end.
func (l *Line) Next() *Line {
	if l == nil {
		return nil
	}
	return l.next
}

// Prev returns the previous line in the buffer, or nil if at the start.
func (l *Line) Prev() *Line {
	if l == nil {
		return nil
	}
	return l.prev
}
