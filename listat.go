package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	counter := -1
	for l != nil {
		counter++
		if counter == pos {
			return l
		}
		l = l.Next
	}
	return nil
}
