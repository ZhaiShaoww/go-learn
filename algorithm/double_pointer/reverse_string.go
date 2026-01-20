package double_pointer

import (
	"fmt"
	"reflect"
)

func ReverseString(s []rune) []rune {
	left, right := 0, len(s)-1
	for left < right {
		s[left], s[right] = s[right], s[left]
		left += 1
		right -= 1
	}
	return s
}

// AssertReverseStringTestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertReverseStringTestCases() {
	assertCase := func(input string, expected string) {
		// 拷贝一份输入，避免修改原始切片，方便你多次测试
		s := []rune(input)
		expectedRunes := []rune(expected)

		result := ReverseString(s)
		if !reflect.DeepEqual(result, expectedRunes) {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %s\n期望结果: %s, 实际结果: %s",
				input, expected, string(result),
			))
		}

		fmt.Printf("用例通过：输入 %s -> 结果 %s\n", input, expected)
	}

	// 在下面追加 / 修改你的用例
	assertCase("hello", "olleh")
	assertCase("Hannah", "hannaH")
}
