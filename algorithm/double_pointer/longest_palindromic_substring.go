package double_pointer

import (
	"fmt"
)

func LongestPalindromicSubstring(s string) string {
	if len(s) == 0 {
		return ""
	}
	if len(s) == 1 {
		return s
	}
	res := s[0:1]
	for i := 0; i < len(s); i++ {
		jiRes := findSubstring(i, i, s)
		ouRes := findSubstring(i, i+1, s)
		if len(jiRes) > len(res) {
			res = jiRes
		}
		if len(ouRes) > len(res) {
			res = ouRes
		}
	}
	return res
}

func findSubstring(left, right int, s string) string {
	if right >= len(s) {
		return ""
	}
	res := ""
	for left >= 0 && right < len(s) && s[left] == s[right] {
		res = s[left : right+1]
		left--
		right++
	}
	return res
}

// AssertLongestPalindromicSubstringTestCases
// 把你的测试用例都集中写在这里，调用这个函数就能一次性校验。
func AssertLongestPalindromicSubstringTestCases() {
	assertCase := func(input string, expected string) {
		result := LongestPalindromicSubstring(input)
		if result != expected {
			panic(fmt.Sprintf(
				"用例失败：\n输入: %s\n期望结果: %s, 实际结果: %s",
				input, expected, result,
			))
		}

		fmt.Printf("用例通过：输入 %s -> 结果 %s\n", input, expected)
	}

	// 在下面追加 / 修改你的用例
	assertCase("babad", "aba")
	assertCase("cbbd", "bb")
}
