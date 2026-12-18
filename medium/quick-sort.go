package medium

// QuickSort 原地快速排序。
//
// 一句话思路：挑一个基准值（pivot），把比它小的甩到左边、比它大的甩到右边，
// 然后左右两边各自再排。区间缩到 0 或 1 个元素时天然有序，递归就停。
//
// 复杂度：
//   - 平均 O(n log n)，最坏 O(n²)（每轮都挑到极值，比如数组本来就有序）
//   - 空间 O(log n)，来自递归栈；原地排序，不额外开数组
//   - 不稳定：交换会打乱相等元素的相对顺序
func QuickSort(arr []int) {
	quickSort(arr, 0, len(arr)-1)
}

// quickSort 排 [lo, hi] 这一段（两端都包含）。
func quickSort(arr []int, lo, hi int) {
	if lo >= hi { // 空区间或只有一个元素，不用排
		return
	}
	p := partition(arr, lo, hi) // p 是基准值归位后的下标
	quickSort(arr, lo, p-1)     // 排左边
	quickSort(arr, p+1, hi)     // 排右边（p 已就位，跳过）
}

// partition 把 [lo, hi] 按基准值分成两半，返回基准值最终的下标。
//
// 取最后一个元素 arr[hi] 当基准值。用 i 当“分界线”：
// j 从头扫到尾，遇到比基准值小的就换到分界线左边，i 跟着右移一格。
// 扫完后 i 左边全都 < pivot，i 右边全都 >= pivot。
// 最后把 pivot 从 hi 换到 i 上，它就归位了。
//
// 提示：想避免有序数组退化成 O(n²)，可以随机挑一个元素先和 arr[hi] 交换。

/* 
初始        : [5 4 3 2 1], pivot = 1, i = 0
j=0: 5 >= 1 不动, i=0, [5 4 3 2 1]
j=1: 4 >= 1 不动, i=0, [5 4 3 2 1]
j=2: 3 >= 1 不动, i=0, [5 4 3 2 1]
j=3: 2 >= 1 不动, i=0, [5 4 3 2 1]
pivot 归位  : 交换 arr[0] 和 arr[4], [1 4 3 2 5], 返回 i=0
最终        : [1 4 3 2 5]
*/	
/* 
初始        : [3 5 1 4 2], pivot = 2, i = 0
j=0: 3 >= 2 不动, i=0, [3 5 1 4 2]
j=1: 5 >= 2 不动, i=0, [3 5 1 4 2]
j=2: 1 < 2  交换, i=1, [1 5 3 4 2]   ← 触发交换,i 右移
j=3: 4 >= 2 不动, i=1, [1 5 3 4 2]
pivot 归位  : 交换 arr[1] 和 arr[4], [1 2 3 4 5], 返回 i=1
最终        : [1 2 3 4 5]
 */
func partition(arr []int, lo, hi int) int {
	pivot := arr[hi]
	i := lo // 分界线：i 左边都是已确认小于 pivot 的元素
	for j := lo; j < hi; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}
	arr[i], arr[hi] = arr[hi], arr[i] // pivot 归位
	return i
}
