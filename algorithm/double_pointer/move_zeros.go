package double_pointer

import (
	"fmt"
	"reflect"
)

// 283. 移动零
func MoveZeros(nums []int) []int {
	slow, fast := 0, 0

	for fast < len(nums) {
		if nums[fast] != 0 {
			nums[slow] = nums[fast]
			slow += 1
		}
		fast += 1
	}
	for i := slow; i < len(nums); i++ {
		nums[i] = 0
	}
	return nums
}

// AssertMoveZerosTestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertMoveZerosTestCases() {
	assertCase := func(input []int, expected []int) {
		// 拷贝一份输入，避免修改原始切片，方便你多次测试
		nums := append([]int(nil), input...)

		result := MoveZeros(nums)
		if !reflect.DeepEqual(result, expected) {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %v\n期望数组: %v, 实际数组: %v",
				input, expected, result,
			))
		}

		fmt.Printf("用例通过：输入 %v -> 数组 %v\n", input, expected)
	}

	// 在下面追加 / 修改你的用例
	assertCase([]int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0})
	assertCase([]int{0}, []int{0})
}
