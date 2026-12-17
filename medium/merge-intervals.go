package medium

// https://leetcode.cn/problems/merge-intervals/description/

import "sort"

func merge(intervals [][]int) [][]int {
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	res := [][]int{intervals[0]}
	for i := 1; i < len(intervals); i++ {
		cur := intervals[i]
		last := res[len(res)-1]
		if cur[0] <= last[1] {
			res[len(res)-1] = []int{last[0], max(last[1], cur[1])}
		} else {
			res = append(res, cur)
		}
	}
	return res
}
