package piscine

func BTreeLevelCount(root *TreeNode) int {
	lcount := 1
	rcount := 1
	lr := root
	rr := root
	// rightcount := 0
	for lr != nil {
		lcount++
		lr = lr.Left
	}
	for rr != nil {
		rcount++
		rr = rr.Right
	}
	if lcount > rcount {
		return lcount
	}
	return rcount
}
