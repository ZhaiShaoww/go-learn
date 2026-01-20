package slid_window


func LongestSubstringNoRepeatedChars(s string) int {
	// 给定一个字符串 s，请你找出其中不含有重复字符的 最长子串 的长度。
	// s = "abcabcbb"  3 
	left, right := 0, 0
	res := 0 
	window := make(map[byte]int)
	for right < len(s) {
		c := s[right]
		right++
		window[c]++
		for window[c] > 1 { // 当window出现重复字符，需要收缩window
			d := s[left]
			left++
			if right - left > res {
				res = right - left
			}
			window[d]--
		}
	}
	return res 
}