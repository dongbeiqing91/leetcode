package presum

// https://leetcode.cn/problems/range-sum-query-2d-immutable/

type NumMatrix struct {
	Presum [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	m := len(matrix)
	if m == 0 {
		return NumMatrix{}
	}
	n := len(matrix[0])
	if n == 0 {
		return NumMatrix{}
	}
	presum := make([][]int, m+1)
	for i := range presum {
		presum[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			presum[i][j] = presum[i-1][j] + presum[i][j-1] + matrix[i-1][j-1] - presum[i-1][j-1]
		}
	}
	return NumMatrix{
		Presum: presum,
	}
}

func (this *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	return this.Presum[row2+1][col2+1] - this.Presum[row2+1][col1] - this.Presum[row1][col2+1] + this.Presum[row1][col1]
}

/**
 * Your NumMatrix object will be instantiated and called as such:
 * obj := Constructor(matrix);
 * param_1 := obj.SumRegion(row1,col1,row2,col2);
 */
