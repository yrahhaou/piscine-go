package piscine

func ListLast(l *List) interface{} {
	lh := l.Head
	var last interface{}
	if lh != nil {
		for lh != nil {
			last = lh.Data
			lh = lh.Next
		}
		return last
	}
	return nil
}
