package double_pointer

import (
	"fmt"
	"reflect"
)

func RemoveElement(nums []int, val int) int {
	left, right := 0, 0
	for right < len(nums) {
		if nums[right] != val {
			nums[left] = nums[right]
			left += 1
		}
		right += 1
	}
	return left
}

// AssertRemoveElementTestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertRemoveElementTestCases() {
	assertCase := func(input []int, val int, expectedLen int, expectedNums []int) {
		// 拷贝一份输入，避免修改原始切片，方便你多次测试
		nums := append([]int(nil), input...)

		k := RemoveElement(nums, val)
		if k != expectedLen || !reflect.DeepEqual(nums[:k], expectedNums) {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %v, val: %d\n期望长度: %d, 实际长度: %d\n期望数组: %v, 实际数组: %v",
				input, val, expectedLen, k, expectedNums, nums[:k],
			))
		}

		fmt.Printf("用例通过：输入 %v, val: %d -> 长度 %d, 数组 %v\n", input, val, expectedLen, expectedNums)
	}

	// 在下面追加 / 修改你的用例
	assertCase([]int{3, 2, 2, 3}, 3, 2, []int{2, 2})
	assertCase([]int{0, 1, 2, 2, 3, 0, 4, 2}, 2, 5, []int{0, 1, 4, 0, 3})
}
