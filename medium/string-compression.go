package medium

// https://leetcode.cn/problems/string-compression/

import "strconv"

func compress(chars []byte) int {
	write := 0
	read := 0
	for read < len(chars) {
		ch := chars[read]
		count := 0
		for read < len(chars) {
			if chars[read] == ch {
				count++
				read++
			} else {
				break
			}
		}
		chars[write] = ch
		write++
		if count > 1 {
			numStr := strconv.Itoa(count)
			for i := 0; i < len(numStr); i++ {
				chars[write] = numStr[i]
				write++
			}
		}

	}
	return write
}
