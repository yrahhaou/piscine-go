package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	n := &NodeI{}
	n.Data = data_ref
	n.Next = nil

	if l == nil || l.Data >= n.Data {
		n.Next = l
		return n
	} else {
		s := l
		for s.Next != nil && s.Next.Data < n.Data {
			s = s.Next
		}
		n.Next = s.Next
		s.Next = n
	}
	return l
}
