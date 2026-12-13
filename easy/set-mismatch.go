package easy

// https://leetcode.cn/problems/set-mismatch/

// 遍历nums, x 为 nums 数组元素, 将x-1下标的数字取反, 如果发现已经取过反, 则x是其中一个答案
// 再次遍历nums, 如果发现正数, 则代表(该下标+1)为另一个缺失的答案

func findErrorNums(nums []int) []int {
	var res []int
	n := len(nums)
	for i := 0; i < n; i++ {
		x := nums[i]
		if x < 0 {
			x = -x
		}
		if x <= n {
			nums[x-1] = -nums[x-1]
			if nums[x-1] > 0 {
				res = append(res, x)
				nums[x-1] = -nums[x-1]
			}
		}
	}
	for i := 0; i < n; i++ {
		if nums[i] > 0 {
			res = append(res, i+1)
		}
	}
	return res
}
