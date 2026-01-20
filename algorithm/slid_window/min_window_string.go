package slid_window

import "math"

func MinWindowString(s, t string) string {
	// "ADOBECODEBANC", "ABCB"
	need := make(map[byte]int) // {"A": 1, "B": 2, "C": 1}
	for i := range t {
		need[t[i]]++
	}

	left, right := 0, 0
	start := 0
	length := math.MaxInt32

	valid := 0
	window := make(map[byte]int)

	for right < len(s) {
		c := s[right]
		right++ 
		if _, ok := need[c]; ok {
			window[c]++  // 把符合要求的字符加入窗口
			if need[c] == window[c] { // 当某个字符的所有值都被找到后，valid++
				valid++
			}
		}

		for valid == len(need) { // 当所有的字符都被找到后，收缩窗口
			if right - left < length {  // 获取窗口长度
				length = right - left
				start = left
			}
			d := s[left]
			left++
			if _, ok := need[d]; ok { 
				if need[d] == window[d] { // 同一类型的字符全部减完，valid--
					valid-- 
				}
				window[d]-- 
			}
		}
	}
	if length == math.MaxInt32 {
		return ""
	}
	return s[start: start+length]
}