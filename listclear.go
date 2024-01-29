package piscine

func ListClear(l *List) {
	lh := l.Head
	l.Head = nil
	lh.Next = nil
}
