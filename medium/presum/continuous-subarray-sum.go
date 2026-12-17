package presum

// https://leetcode.cn/problems/continuous-subarray-sum/

// (presum[j]-presum[i]) % k = 0 且 j - i >= 2
// presum[i] % k = presum[j] % k 且保证 j - i >= 2
func checkSubarraySum(nums []int, k int) bool {
	n := len(nums)
	presum := make([]int, n+1)
	presum[0] = 0 // 也可以不写, 会默认初始化
	for i := 1; i <= n; i++ {
		presum[i] = presum[i-1] + nums[i-1]
	}
	valToIndex := map[int]int{}
	for i := 0; i <= n; i++ {
		// 为什么要算presum[0]
		// 比如说前2个元素作为数组, 它的表示为 presum[2]-presum[0], index 0是要算上的
		val := presum[i] % k
		index, ok := valToIndex[val]
		if !ok {
			valToIndex[val] = i
		} else {
			if i-index >= 2 {
				return true
			}
		}
	}
	return false
}
