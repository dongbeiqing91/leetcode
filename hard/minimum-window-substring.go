package hard

// https://leetcode.cn/problems/minimum-window-substring/description/

import "math"

func minWindow(s string, t string) string {
	need := make(map[byte]int)
	window := make(map[byte]int)
	var left, right, start, valid int
	length := math.MaxInt32
	for i := range t {
		need[t[i]]++
	}
	for right < len(s) {
		c := s[right]
		right++
		if _, ok := need[c]; ok {
			window[c]++
			if window[c] == need[c] {
				valid++
			}
		}
		for valid == len(need) {
			curLen := right - left
			if curLen < length {
				length = curLen
				start = left
			}
			d := s[left]
			left++
			if _, ok := need[d]; ok {
				if window[d] == need[d] {
					valid--
				}
				window[d]--
			}
		}
	}
	if length == math.MaxInt32 {
		return ""
	}
	return s[start : start+length]
}
