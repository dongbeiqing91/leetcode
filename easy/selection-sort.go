package easy

// SelectionSort 对切片进行原地选择排序。
//
// 思路：每一轮在未排序区间 [i, n) 中找到最小元素的下标 minIdx，
// 把它和区间第一个元素 arr[i] 交换。这样每轮结束，arr[i] 就位。
// 与冒泡排序相比，每轮只发生一次交换，交换次数从 O(n²) 降到 O(n)。
//
// 复杂度：
//   - 时间复杂度：无论最好/最坏都是 O(n²)，比较次数固定
//   - 空间复杂度：O(1)，原地排序
//   - 稳定性：不稳定，交换可能打乱相等元素的相对顺序
func SelectionSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		// 在未排序区间找最小值下标
		minIdx := i
		for j := i + 1; j < n; j++ {
			if arr[j] < arr[minIdx] {
				minIdx = j
			}
		}
		// 一轮只交换一次，把最小值放到位置 i
		arr[i], arr[minIdx] = arr[minIdx], arr[i]
	}
}
