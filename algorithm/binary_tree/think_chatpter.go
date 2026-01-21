package binary_tree


func ReverseBinaryTree(root *TreeNode) {
	if root == nil {
		return
	}
	temp := root.Right
	root.Right = root.Left
	root.Left = temp
	ReverseBinaryTree(root.Left)
	ReverseBinaryTree(root.Right)
}