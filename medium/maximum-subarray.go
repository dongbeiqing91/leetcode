package medium

// https://leetcode.cn/problems/maximum-subarray

import "math"

// 以 nums[i] 为结尾的「最大子数组和」为 dp[i]。

// dp[i] 有两种「选择」，要么与前面的相邻子数组连接，形成一个和更大的子数组；要么不与前面的子数组连接，自成一派，自己作为一个子数组。

func maxSubArray(nums []int) int {
	n := len(nums)
	dp := make([]int, n)
	dp[0] = nums[0]
	for i := 1; i < n; i++ {
		dp[i] = max(nums[i], dp[i-1]+nums[i])
	}
	res := math.MinInt32
	for i := 0; i < n; i++ {
		res = max(res, dp[i])
	}
	return res
}
