package piscine

var (
	left  = true
	right = true
)

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	f(root.Data)
	if root.Left != nil && left {
		left = false
		right = true
		BTreeApplyByLevel(root.Left, f)
	}
	if root.Right != nil && right {
		left = true
		right = false
		BTreeApplyByLevel(root.Right, f)
	}
}
