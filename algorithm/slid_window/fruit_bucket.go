package slid_window


func FruitBucket(fruits []int) int {
	// 只有 **两个** 篮子，并且每个篮子只能装 **单一类型** 的水果
	// 输入: fruits = [1,2,3,2,2]
	// 输出: 4
	// 解释: 可以采摘全部 3 棵树。

	left, right := 0, 0
	length := 0
	window := make(map[int]int)  // 注意map中key为0的情况,要pop
	for right < len(fruits) {
		c := fruits[right]
		right++
		window[c]++
		if len(window) == 2 {  // 有效值
			temp := 0
			for _, v := range window {
				temp += v 
			}
			if temp > length {
				length = temp
			}
		}
		for len(window) > 2 && left < right { // window > 2 需要收缩
			d := fruits[left]
			left++
			window[d]--
			if window[d] == 0 {
				delete(window, d)
			}
		}	
	}
	return length
}