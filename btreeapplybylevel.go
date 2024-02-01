package piscine

var (
	start = true
	left  = true
	right = false
)

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	newroot := root
	f(root.Data)
	if start {
		start = false
		BTreeApplyByLevel(root.Left, f)
	}
	if root.Left != nil && left {
		left = false
		right = true
		newroot = root.Left
	}
	if root.Right != nil && right {
		left = true
		right = false
		newroot = root.Right
	}
	if root.Left == nil && root.Right == nil {
		return
	}
	if root.Left != nil || root.Right != nil {
		BTreeApplyByLevel(newroot, f)
	}
}
