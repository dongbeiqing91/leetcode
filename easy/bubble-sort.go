package easy

// BubbleSort 对切片进行原地冒泡排序。
//
// 思路：相邻两元素比较，若逆序则交换，每一轮把当前未排序区间的最大值
// 「冒泡」到末尾。内层循环上界是 n-1-i，因为每轮结束末尾已有一个元素就位。
// 用 swapped 标记提前退出：若某一轮没有发生交换，说明整个切片已有序。
//
// 复杂度：
//   - 时间复杂度：最好 O(n)（已有序，一轮即退），平均/最坏 O(n²)
//   - 空间复杂度：O(1)，原地排序
//   - 稳定性：稳定，相等元素不交换，相对顺序不变
func BubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swapped = true
			}
		}
		if !swapped { // 本轮无交换，已有序，提前结束
			break
		}
	}
}
