package binary_tree

import "fmt"


type State struct {
	Node *TreeNode
	Depth int
}

func PreorderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}
	*res = append(*res, root.Val)
	PreorderTraversal(root.Left, res)
	PreorderTraversal(root.Right, res)
}

func InorderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}
	InorderTraversal(root.Left, res)
	*res = append(*res, root.Val)
	InorderTraversal(root.Right, res)
}

func PostOrderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}
	PostOrderTraversal(root.Left, res)
	PostOrderTraversal(root.Right, res)
	*res = append(*res, root.Val)
}

// 层序遍历
// 1. 不记录深度
func LevelOrderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}

	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node.Val != -1 {
			*res = append(*res, node.Val)
		}
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
}

// 2. 记录深度
func DepthLevelOrderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return
	}
	queue := []*TreeNode{root}
	depth := 1
	for len(queue) > 0 {
		length := len(queue)
		for i := 0; i < length; i++ {
			node := queue[0]
			queue = queue[1:]
			if node.Val != -1 {
				*res = append(*res, node.Val)
			}
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		depth++
		fmt.Println("depth:", depth)
	}
}

// 3. 记录权重
func WeightLevelOrderTraversal(root *TreeNode, res *[]int) {
	if root == nil {
		return 
	}
	queue := []State{{root,1}}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.Node.Val != -1 {
			*res = append(*res, curr.Node.Val)
		}
		if curr.Node.Left != nil {
			queue = append(queue, State{curr.Node.Left, curr.Depth+1})
		}
		if curr.Node.Right != nil {
			queue = append(queue, State{curr.Node.Right, curr.Depth+1})
		}
	}
}