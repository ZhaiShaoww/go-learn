package slid_window


func FindAllAnagramsInTheString(s, p string) []int {
	// 给定两个字符串 s 和 p，找到 s 中所有 p 的 字母异位词 的子串，返回这些子串的起始索引。不考虑答案输出的顺序。
	// 输入: s = "cbaebabacd", p = "abc"
	// 输出: [0,6]
	need := make(map[byte]int)
	for i := range p {
		need[p[i]]++
	}

	left, right := 0, 0
	valid := 0
	res := []int{}
	window := make(map[byte]int)
	for right < len(s) {
		c := s[right]
		right++
		window[c]++
		if need[c] > 0 {
			if need[c] == window[c] {
				valid++
			}
		}
		for right - left >= len(p) {
			if valid == len(need) {
				res = append(res, left)
			}
			d := s[left]
			left++
			if need[d] > 0 {
				if need[d] == window[d] {
					valid--
				} 
				window[d]--
			}
		}
	}
	return res 
}