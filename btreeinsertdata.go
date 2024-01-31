package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}
	if data >= root.Data {
		if root.Right == nil {
			root.Right = BTreeInsertData(root.Right, data)
		} else {
			BTreeInsertData(root.Right, data)
		}
	} else {
		if root.Left == nil {
			root.Left = BTreeInsertData(root.Left, data)
		} else {
			BTreeInsertData(root.Left, data)
		}
	}
	return root
}
