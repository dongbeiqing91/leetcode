package medium

import (
	"fmt"
	"testing"
)

// partitionTrace 是 partition 的“带打印版”，逻辑与 quick-sort.go 中完全一致，
// 只在每一步多打印一行状态，用来观察 i、j 和数组是怎么变化的。
func partitionTrace(arr []int, lo, hi int) int {
	pivot := arr[hi]
	i := lo
	fmt.Printf("初始        : %v, pivot = %d, i = %d\n", arr, pivot, i)

	for j := lo; j < hi; j++ {
		v := arr[j] // 交换前先存下来，否则打印的是被换过来的值
		if v < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
			fmt.Printf("j=%d: %d < %d  交换, i=%d, %v\n", j, v, pivot, i, arr)
		} else {
			fmt.Printf("j=%d: %d >= %d 不动, i=%d, %v\n", j, v, pivot, i, arr)
		}
	}

	arr[i], arr[hi] = arr[hi], arr[i]
	fmt.Printf("pivot 归位  : 交换 arr[%d] 和 arr[%d], %v, 返回 i=%d\n", i, hi, arr, i)
	return i
}

func TestPartitionTrace(t *testing.T) {
	cases := [][]int{
		{5, 4, 3, 2, 1}, // 降序：pivot 是最小值，一轮下来没有元素比它小
		{3, 5, 1, 4, 2}, // 对照：pivot 在中间，能看到 i 随交换右移
	}
	for _, data := range cases {
		fmt.Printf("\n=== 输入 %v ===\n", data)
		partitionTrace(data, 0, len(data)-1)
		fmt.Printf("最终        : %v\n", data)
	}
}
