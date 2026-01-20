package double_pointer

import (
	"fmt"
	"reflect"
)

func TwoSumII(nums []int, target int) []int {
	left, right := 0, len(nums)-1

	for left < right {
		sum := nums[left] + nums[right]
		if sum == target {
			return []int{left+1, right+1}
		} else if sum < target {
			left += 1
		} else if sum > target {
			right -= 1
		}
	}
	return []int{-1, -1}
}

// AssertTwoSumIITestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertTwoSumIITestCases() {
	assertCase := func(input []int, target int, expected []int) {
		result := TwoSumII(input, target)
		if !reflect.DeepEqual(result, expected) {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %v, target: %d\n期望结果: %v, 实际结果: %v",
				input, target, expected, result,
			))
		}

		fmt.Printf("用例通过：输入 %v, target: %d -> 结果 %v\n", input, target, expected)
	}

	// 在下面追加 / 修改你的用例
	assertCase([]int{2, 7, 11, 15}, 9, []int{1, 2})
	assertCase([]int{2, 3, 4}, 6, []int{1, 3})
	assertCase([]int{-1, 0}, -1, []int{1, 2})
}
