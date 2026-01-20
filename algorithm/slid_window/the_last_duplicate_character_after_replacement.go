package slid_window


func TheLastDuplicateCharacterAfterReplaceMent(s string, k int) int {
	/*
		输入: s = "ABAAB", k = 2
		输出: 4
		解释: 用两个 'A' 替换两个 'B', 反之亦然。
	*/

	left, right := 0, 0 
	length := 0
	window := make(map[byte]int)
	for right < len(s) {
		c := s[right]
		right++
		window[c]++
		cnt := maxWindowCharCount(window)
		if right - left - cnt <= k {  // 窗口长度-最大字符长度 <= k
			if right - left > length {
				length = right - left
			}
		}
		for right - left - cnt > k { // 无效窗口需要收缩
			d := s[left]
			left++
			window[d]--
		}
	}
	return length
}

func maxWindowCharCount(window map[byte]int) int {
	max := 0
	for _, v := range window {
		if v > max { 
			max = v 
		}
	}
	return max
}