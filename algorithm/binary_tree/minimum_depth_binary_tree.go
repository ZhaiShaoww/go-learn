package binary_tree


func MinimumDepthBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}
	left_depth := MinimumDepthBinaryTree(root.Left)
	right_depth := MinimumDepthBinaryTree(root.Right)
	if left_depth > right_depth {
		return right_depth + 1
	} else {
		return left_depth + 1
	}
}