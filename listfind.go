package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	lh := l.Head
	var item interface{}
	for lh != nil {
		if comp(ref, lh.Data) {
			item = lh.Data
		}
		lh = lh.Next
	}
	return &item
}
