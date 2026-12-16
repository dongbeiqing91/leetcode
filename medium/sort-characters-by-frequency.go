package medium

// 题目：按字符出现频率排序，同频保持原顺序（面试题 / LeetCode 451 变体）
//
// 给定字符串 s，按字符出现次数从大到小输出；出现次数相同的字符，
// 按它们在原字符串中第一次出现的先后顺序输出。
//
// 示例：
//   "123123412345" -> "111222333445"
//       1、2、3 各出现 3 次，4 出现 2 次，5 出现 1 次。
//       1、2、3 同频，按首次出现顺序 1 -> 2 -> 3 输出。
//   "tree"         -> "eetr"
//       e 出现 2 次；t 和 r 各 1 次，t 先出现所以排在 r 前。
//   ""             -> ""
//
// 原题：LeetCode 451 Sort Characters By Frequency
//   https://leetcode.cn/problems/sort-characters-by-frequency/
//   https://leetcode.com/problems/sort-characters-by-frequency/
// 区别：LC451 明确说明同频字符可以任意输出（"cccaaa" 和 "aaaccc" 都算对），
//       本题额外要求同频时保持首次出现顺序，考点正是排序的「稳定性」。
//
// 思路：
//   1. 一次遍历统计每个字符的频次，同时用 order 切片记录字符「首次出现」的顺序。
//      不能直接遍历 map 取字符顺序 —— Go 的 map 遍历顺序是随机的。
//   2. 对 order 做稳定排序，排序键只有频次（降序）。
//      sort.SliceStable 保证频次相同时元素保持排序前的相对顺序，
//      也就是首次出现的先后顺序。
//      注意：不能用 sort.Slice，它不保证稳定，同频字符的相对顺序会失控。
//   3. 按排好的 order，把每个字符重复其频次次写入结果。
//
//   另一个思路见下方的 frequencySortBucket：以频次为下标分桶，
//   字符按首次出现顺序入桶，天然满足同频顺序要求，时间复杂度 O(n)。
//
// 复杂度：
//   设 n = len(s)，k = 不同字符个数。
//   稳定排序版：时间 O(n + k log k)，空间 O(n)（结果）+ O(k)。
//   分桶版：时间 O(n)，空间 O(n) + O(k)。

import (
	"sort"
	"strings"
)

// frequencySort 主解法：统计频次 + 稳定排序 + 展开。
// 这里用 rune 遍历，可正确处理包含中文等 UTF-8 多字节字符的输入；
// 如果确定输入只有 ASCII，用 byte 也可以。
func frequencySort(s string) string {
	freq := make(map[rune]int, len(s))
	order := make([]rune, 0, len(s))

	// 第一次遍历：计频，并记录首次出现顺序
	for _, ch := range s {
		if freq[ch] == 0 {
			order = append(order, ch)
		}
		freq[ch]++
	}

	// 稳定排序：只按频次降序，同频时保持 order 中原有的先后关系
	sort.SliceStable(order, func(i, j int) bool {
		return freq[order[i]] > freq[order[j]]
	})

	// 展开成结果字符串
	var b strings.Builder
	b.Grow(len(s))
	for _, ch := range order {
		for i := 0; i < freq[ch]; i++ {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

// frequencySortBucket 空间换时间的解法：按频次分桶。
// buckets[f] 存放所有出现 f 次的字符，字符按首次出现顺序入桶，
// 所以从高频桶遍历到低频桶时，同频字符的顺序自然就是首次出现顺序，
// 完全不需要排序（也不依赖排序是否稳定）。
func frequencySortBucket(s string) string {
	freq := make(map[rune]int, len(s))
	order := make([]rune, 0, len(s))
	for _, ch := range s {
		if freq[ch] == 0 {
			order = append(order, ch)
		}
		freq[ch]++
	}

	buckets := make([][]rune, len(s)+1)
	for _, ch := range order {
		f := freq[ch]
		buckets[f] = append(buckets[f], ch)
	}

	var b strings.Builder
	b.Grow(len(s))
	for f := len(buckets) - 1; f > 0; f-- {
		for _, ch := range buckets[f] {
			for i := 0; i < f; i++ {
				b.WriteRune(ch)
			}
		}
	}
	return b.String()
}
