package double_pointer

import (
	"fmt"
	"reflect"
)

func RemoveDuplicatesFromSortedArray(nums []int) int {
	slow, fast := 0, 0

	for fast < len(nums) {
		if nums[slow] != nums[fast] {
			slow += 1
			nums[slow] = nums[fast]
		}
		fast += 1
	}
	return slow + 1
}

// AssertRemoveDuplicatesTestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertRemoveDuplicatesTestCases() {
	assertCase := func(input []int, expectedLen int, expectedNums []int) {
		// 拷贝一份输入，避免修改原始切片，方便你多次测试
		nums := append([]int(nil), input...)

		k := RemoveDuplicatesFromSortedArray(nums)
		if k != expectedLen || !reflect.DeepEqual(nums[:k], expectedNums) {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %v\n期望长度: %d, 实际长度: %d\n期望数组: %v, 实际数组: %v",
				input, expectedLen, k, expectedNums, nums[:k],
			))
		}

		fmt.Printf("用例通过：输入 %v -> 长度 %d, 数组 %v\n", input, expectedLen, expectedNums)
	}

	// 在下面追加 / 修改你的用例
	assertCase([]int{1, 1, 2}, 2, []int{1, 2})
	assertCase([]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, 5, []int{0, 1, 2, 3, 4})
}
