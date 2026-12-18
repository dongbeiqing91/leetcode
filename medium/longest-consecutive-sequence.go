package medium

// https://leetcode.cn/problems/longest-consecutive-sequence

func longestConsecutive(nums []int) int {
    set := make(map[int]struct{})
    for _, num := range nums {
        set[num] = struct{}{}
    }
    var maxLen int
    for num := range set { // 注意, 在Golang中这里num的遍历顺序并不是从小到大的 
        if _, ok := set[num-1]; ok {
            continue
        }
        curNum := num
        curLen := 1
        for {
            if _, ok := set[curNum+1]; ok {
                curNum++
                curLen++
            } else {
                break
            }
        }
        if curLen > maxLen {
            maxLen = curLen
        }
    }
    return maxLen
}