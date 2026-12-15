package easy

// https://leetcode.cn/problems/pascals-triangle/

func generate(numRows int) [][]int {
	var res [][]int
	for i := 0; i < numRows; i++ {
		line := make([]int, i+1)
		line[0] = 1
		line[i] = 1
		for j := 1; j < i; j++ {
			line[j] = res[i-1][j-1] + res[i-1][j]
		}
		res = append(res, line)
	}
	return res
}
