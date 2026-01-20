package slid_window

import (
	"math"
)

func MaxSlidWindowValue(nums []int, k int) []int {
	// 输入: nums = [1,3,-1,-3,5,3,6,7], k = 3
	// 输出: [3,3,5,5,6,7]
	res := []int{}
	window := nums[:k]
	res = append(res, maxSlice(window))

	for i := k; i < len(nums); i++ {
		window = window[1:]
		window = append(window, nums[i])
		res = append(res, maxSlice(window))
	}
	return res
}

func maxSlice(nums []int) int {
	// fmt.Println(nums)
	max := -math.MaxInt32
	for _, num := range nums {
		if num > max {
			max = num
		}
	}
	return max
}
