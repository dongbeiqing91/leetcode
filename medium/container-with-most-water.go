package medium

// https://leetcode.cn/problems/container-with-most-water/description

func maxArea(height []int) int {
	left := 0
	right := len(height) - 1
	var maxArea int
	for left < right {
		area := min(height[right], height[left]) * (right - left)
		if area > maxArea {
			maxArea = area
		}
		if height[right] > height[left] {
			left++
		} else {
			right--
		}
	}
	return maxArea
}

func min(x, y int) int {
	if x < y {
		return x
	}
	return y
}
