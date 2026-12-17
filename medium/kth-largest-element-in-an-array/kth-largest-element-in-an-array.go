package kthlargestelementinanarray

// https://leetcode.cn/problems/kth-largest-element-in-an-array/

import "container/heap"

var _ heap.Interface = &PriorityQueue{}

func (p PriorityQueue) Len() int {
	return len(p)
}

func (p PriorityQueue) Less(i, j int) bool {
	return p[i] > p[j]
}

func (p *PriorityQueue) Swap(i, j int) {
	(*p)[i], (*p)[j] = (*p)[j], (*p)[i]
}

func (p *PriorityQueue) Push(x any) {
	*p = append(*p, x.(int))
}

func (p *PriorityQueue) Pop() any {
	pLen := p.Len()
	res := (*p)[pLen-1]
	*p = (*p)[0 : pLen-1]
	return res
}

type PriorityQueue []int

func findKthLargest(nums []int, k int) int {
	pq := &PriorityQueue{}
	heap.Init(pq)
	for _, num := range nums {
		heap.Push(pq, num)
	}
	for k > 0 {
		if k == 1 {
			return heap.Pop(pq).(int)
		}
		heap.Pop(pq)
		k--
	}
	return -1
}

/////// QuickSelect：平均 O(n)，只递归目标所在的一半

// findKthLargest2 用快速选择求第 k 大元素。
// 第 k 大 == 从小到大排序后的第 (n-k) 小（下标从 0 开始），
// 所以这里把问题转换成：找排序后下标为 n-k 的元素。
// 注意：partition 会交换元素，因此会原地修改 nums。
func findKthLargest2(nums []int, k int) int {
    n := len(nums)
    return quickselect(nums, 0, n-1, n-k)
}

// quickselect 在 nums[l..r] 中找出「排序后下标为 k」的元素。
// k 是 nums 中的绝对下标，不是相对 l 的偏移，所以递归时保持不变。
//
// 思路和快排的 partition 相同，但快排两侧都要递归，这里只需进入目标所在的一侧：
// 期望比较次数 n + n/2 + n/4 + ... = O(n)（快排是 O(n log n)）。
//
// 复杂度：pivot 随机（或输入本身随机）时平均 O(n)；本实现固定选 nums[l]，
// 对已排序数组每次只能排除一个元素，会退化到 O(n²)。想要与输入无关的期望 O(n)，
// 可在开始时随机挑一个元素换到 l 位置再 partition。
func quickselect(nums []int, l, r, k int) int {
    // 区间收缩到只剩一个元素，它就是答案
    if l == r {
        return nums[k]
    }

    // ---- Hoare 划分：把 nums[l..r] 按 pivot 分成「<= pivot」和「>= pivot」两段 ----
    partition := nums[l] // 基准值：固定取首元素（见函数末尾的复杂度说明）
    i := l - 1           // i 从区间左边界的左边出发，向右找第一个 >= pivot 的元素
    j := r + 1           // j 从区间右边界的右边出发，向左找第一个 <= pivot 的元素
    for i < j {
        for i++; nums[i] < partition; i++ {} // 停在「不该留在左边」的位置
        for j--; nums[j] > partition; j-- {} // 停在「不该留在右边」的位置
        if i < j {
            nums[i], nums[j] = nums[j], nums[i] // 两个放错边的元素交换过去
        }
    }
    // 循环结束时 i >= j，划分结果：
    //   nums[l..j]   <= pivot
    //   nums[j+1..r] >= pivot
    // j 就是「小于等于 pivot」这一段的最后一个下标。

    if k <= j {
        // 目标下标落在左半段，只需继续在 [l, j] 中找
        return quickselect(nums, l, j, k)
    } else {
        // 目标下标落在右半段，只需继续在 [j+1, r] 中找
        return quickselect(nums, j+1, r, k)
    }
}
