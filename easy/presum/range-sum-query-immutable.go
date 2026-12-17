package easy

// https://leetcode.cn/problems/range-sum-query-immutable/description/

type NumArray struct {
	Sums []int
}

func Constructor(nums []int) NumArray {
	sums := make([]int, len(nums)+1)
	for i := range nums {
		sums[i+1] = sums[i] + nums[i]
	}
	return NumArray{
		Sums: sums,
	}
}

func (this *NumArray) SumRange(left int, right int) int {
	return this.Sums[right+1] - this.Sums[left]
}

/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.SumRange(left,right);
 */
