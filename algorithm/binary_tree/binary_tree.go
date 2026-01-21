package binary_tree

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func InstructBinaryTree(nums []*int) *TreeNode {
	// [1, 2, 2, nil, 3, nil, 4]
	if len(nums) == 0 || nums[0] == nil {
		return nil
	}

	root := &TreeNode{
		Val:   *nums[0],
		Left:  nil,
		Right: nil,
	}

	// 使用队列进行层序遍历构造
	queue := []*TreeNode{root}
	index := 1

	for len(queue) > 0 && index < len(nums) {
		node := queue[0]
		queue = queue[1:]

		// 处理左子节点
		if index < len(nums) && nums[index] != nil {
			node.Left = &TreeNode{
				Val:   *nums[index],
				Left:  nil,
				Right: nil,
			}
			queue = append(queue, node.Left)
		}
		index++

		// 处理右子节点
		if index < len(nums) && nums[index] != nil {
			node.Right = &TreeNode{
				Val:   *nums[index],
				Left:  nil,
				Right: nil,
			}
			queue = append(queue, node.Right)
		}
		index++
	}

	return root
}

// BuildTree 从 []int 构造二叉树，使用 -1 表示 nil
// 例如: BuildTree([]int{1, 2, 2, -1, 3, -1, 4})
func BuildTree(nums []int) *TreeNode {
	if len(nums) == 0 || nums[0] == -1 {
		return nil
	}

	root := &TreeNode{
		Val:   nums[0],
		Left:  nil,
		Right: nil,
	}

	// 使用队列进行层序遍历构造
	queue := []*TreeNode{root}
	index := 1

	for len(queue) > 0 && index < len(nums) {
		node := queue[0]
		queue = queue[1:]

		// 处理左子节点
		if index < len(nums) && nums[index] != -1 {
			node.Left = &TreeNode{
				Val:   nums[index],
				Left:  nil,
				Right: nil,
			}
			queue = append(queue, node.Left)
		}
		index++

		// 处理右子节点
		if index < len(nums) && nums[index] != -1 {
			node.Right = &TreeNode{
				Val:   nums[index],
				Left:  nil,
				Right: nil,
			}
			queue = append(queue, node.Right)
		}
		index++
	}

	return root
}
