package piscine

var run = true

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	if run {
		f(root.Data)
		run = false
	}
	if root.Left != nil {
		f(root.Left.Data)
		BTreeApplyByLevel(root.Left, f)
	}
	if root.Right != nil {
		f(root.Right.Data)
		BTreeApplyByLevel(root.Right, f)
	}
}
