package slid_window

// import "fmt"

func MaximumNumberOfConsecutive1s111(nums []int, k int) int {
	// 给定一个二进制数组 `nums` 和一个整数 `k`，如果可以翻转最多 `k` 个 `0`，则返回 **数组中连续 `1` 的最大个数**。
	// 输入: nums = [1,1,1,0,0,0,1,1,1,1,0], k = 2
	// 输出: 6
	// 解释: [1,1,1,0,0,1,1,1,1,1,1]
	// 粗体数字从 0 翻转到 1，最长的子数组长度为 6。
	left, right := 0, 0
	res := 0
	count := 0
	window := []int{}
	for right < len(nums) {
		c := nums[right]
		right++
		if c == 0 {
			count++
		}
		window = append(window, c)
		// fmt.Println(window)
		if count <= k && len(window) > res {
			res = len(window)
			// fmt.Println(res)
		}
		for count > k { // 当窗口中出现0的个数大于等于k时,收缩窗口
			d := nums[left]
			left++
			if d == 0 {
				count--
			}
			window = window[1:]
		}
	}
	return res
}