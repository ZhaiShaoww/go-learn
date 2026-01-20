package slid_window

import "math"

func MinimumLengthSubarray(nums []int, target int) int {
	// 找出该数组中满足其和 ≥ target 的长度最小的 连续子数组 [numsl, numsl+1, ..., numsr-1, numsr]，并返回其长度。如果不存在符合条件的子数组，返回 0
	// 输入: target = 7, nums = [2,3,1,2,4,3]
	// 输出: 2
	// 解释: 子数组 [4,3] 是该条件下的长度最小的子数组。
	left, right := 0, 0
	res := math.MaxInt32
	window := []int{}
	for right < len(nums) {
		c := nums[right]
		right++
		window = append(window, c)
		for sum(window) >= target {
			if right - left < res {
				res = right - left
			}
			// d := nums[left]
			left++
			window = window[1:]
		}
	}
	if res == math.MaxInt32 {
		return 0
	}
	return res 
}

func sum(nums []int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}
