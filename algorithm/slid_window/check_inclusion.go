package slid_window


func CheckInclusion(s1, s2 string) bool {
	need := make(map[byte]int)
	for i := range s1 {
		need[s1[i]]++
	}

	left, right, valid := 0, 0, 0 
	window := make(map[byte]int)
	for right < len(s2) {
		c := s2[right]
		right++
		if _, ok := need[c]; ok {
			window[c]++
			if need[c] == window[c] {
				valid++
			}
		}
		for right - left >= len(s1) {
			if len(s1) == valid {
				return true
			}
			d := s2[left]
			left++
			if _, ok := need[d]; ok {
				window[d]--
				if need[c] == window[c] {
					valid--
				}
			}
		}
	}
	return false
}