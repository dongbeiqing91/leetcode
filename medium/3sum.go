package medium

// https://leetcode.cn/problems/3sum

import "sort"

func threeSum(nums []int) [][]int {
	sort.Ints(nums)
	return nSumTarget(nums, 3, 0, 0)
}

func nSumTarget(nums []int, n, start, target int) [][]int {
	numsLen := len(nums)
	var res [][]int
	if n < 2 || numsLen < n {
		return [][]int{}
	}
	if n == 2 {
		left := start
		right := numsLen - 1
		for left < right {
			sum := nums[left] + nums[right]
			if sum < target {
				left++
				continue
			} 
			if sum > target {
				right --
				continue
			}
			arr := []int{left, right}
			res = append(res, arr)
			left++
			right--
			for left < right && nums[right] == nums[right + 1] {
				right--
			}
			for left < right && nums[left] == nums[left - 1] {
				left++
			}
		}
	} else {
		for i:= start; i<numsLen; i++ {
			if i > start && nums[i] == nums[i-1] {
				continue
			}
			arr := nSumTarget(nums, n-1, i+1, target - nums[i])
			for _, item := range arr {
				newArr := append(item, nums[i])
				res = append(res, newArr)
			}
		}
	}
	return res
}
