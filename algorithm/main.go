package main

import (
	"fmt"

	// "www.github.com/algorithm/double_pointer"
	"www.github.com/algorithm/binary_tree"
	"www.github.com/algorithm/slid_window"
)

// 双指针
func doublePointer() {
	// 26. 删除有序数组红的重复项
	// double_pointer.AssertRemoveDuplicatesTestCases()

	// 27. 移除元素
	// double_pointer.AssertRemoveElementTestCases()

	// 28. 移动零
	// double_pointer.AssertMoveZerosTestCases()

	// 167. 两数之和II
	// double_pointer.AssertTwoSumIITestCases()

	// 344. 反转字符串
	// double_pointer.AssertReverseStringTestCases()

	// 5. 最长回文串
	// double_pointer.AssertLongestPalindromicSubstringTestCases()

	// 76. 最小覆盖子串
	// res := slid_window.MinWindowString("ADOBECODEBANC", "ABC")

	// 567. 字符串的排列
	// res := slid_window.CheckInclusion("ab", "eidbaoaoo")

	// 3. 无重复字符的最长子串
	// res := slid_window.LongestSubstringNoRepeatedChars("abcabcbb")
	// res := slid_window.LongestSubstringNoRepeatedChars("bbbbbbbb")
	// res := slid_window.LongestSubstringNoRepeatedChars("pwwkew")

	// 438. 找到字符串中所有字母异位词
	// res := slid_window.FindAllAnagramsInTheString("cbaebabacd", "abc")
	// res := slid_window.FindAllAnagramsInTheString("abcacb", "abcc")
	// fmt.Println(res)

	// 209. 长度最小的子数组
	// res := slid_window.MinimumLengthSubarray([]int{2,3,1,2,4,3}, 7)
	// res := slid_window.MinimumLengthSubarray([]int{1, 4, 4}, 4)
	// res := slid_window.MinimumLengthSubarray([]int{1,1,1,1,1,1,1,1}, 11)
	// fmt.Println(res)

	// 1004. 最大连续1的个数 III
	// res := slid_window.MaximumNumberOfConsecutive1s111([]int{1,1,1,0,0,0,1,1,1,1,0}, 2)
	// res := slid_window.MaximumNumberOfConsecutive1s111([]int{0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1}, 3)

	// 424. 替换后的最长重复字符
	// res := slid_window.TheLastDuplicateCharacterAfterReplaceMent("ABAB", 2)
	// res := slid_window.TheLastDuplicateCharacterAfterReplaceMent("AABABBA", 1)
	// fmt.Println(res)

	// 904. 水果成篮
	// res := slid_window.FruitBucket([]int{1,2,3})
	// res := slid_window.FruitBucket([]int{0,1,2,2})
	// res := slid_window.FruitBucket([]int{1,2,3,2,2})
	// fmt.Println(res)

	// 239. 滑动窗口最大值
	res := slid_window.MaxSlidWindowValue([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3)
	fmt.Println(res)
}

// 二叉树
func binaryTree() {
	// 构造二叉树 [1, 2, 2, nil, 3, nil, 4]，使用 -1 表示 nil
	// root := binary_tree.BuildTree([]int{1, 2, 2, -1, 3, -1, 4})
	root := binary_tree.BuildTree([]int{4,2,7,1,3,6,9})

	// res := []int{}
	// 二叉树遍历
	// binary_tree.PreorderTraversal(root, &res)
	// binary_tree.InorderTraversal(root, &res)
	// binary_tree.PostOrderTraversal(root, &res)
	// binary_tree.LevelOrderTraversal(root, &res)
	// binary_tree.DepthLevelOrderTraversal(root, &res)

	// 二叉树最小深度
	// res := binary_tree.MinimumDepthBinaryTree(root)

	// 反转二叉树
	binary_tree.ReverseBinaryTree(root)
	res := []int{}
	binary_tree.LevelOrderTraversal(root, &res)
	fmt.Println(res)
}

func main() {
	// doublePointer()
	binaryTree()
}
