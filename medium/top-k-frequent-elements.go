package medium

// https://leetcode.cn/problems/top-k-frequent-elements/

import (
	"container/heap"
	"sort"
)

func topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)
	for _, num := range nums {
		m[num]++
	}
	pq := &PriorityQueue{}
	heap.Init(pq)
	for value, count := range m {
		e := &Element{
			value: value,
			count: count,
		}
		heap.Push(pq, e)
		if pq.Len() > k {
			heap.Pop(pq)
		}
	}
	var res []int
	for k > 0 {
		element := heap.Pop(pq).(*Element)
		res = append(res, element.value)
		k--
	}
	return res
}

var _ heap.Interface = &PriorityQueue{}

type PriorityQueue []*Element

func (p PriorityQueue) Len() int {
	return len(p)
}

func (p PriorityQueue) Less(i, j int) bool {
	return p[i].count < p[j].count
}

func (p *PriorityQueue) Swap(i, j int) {
	(*p)[i], (*p)[j] = (*p)[j], (*p)[i]
}

func (p *PriorityQueue) Push(x any) {
	*p = append(*p, x.(*Element))
}

func (p *PriorityQueue) Pop() any {
	pLen := p.Len()
	res := (*p)[pLen-1]
	*p = (*p)[0 : pLen-1]
	return res
}

type Element struct {
	value int
	count int
}

////////

func topKFrequentSort(nums []int, k int) []int {
	freq := map[int]int{}
	var list []int
	for _, num := range nums {
		if freq[num] == 0 {
			list = append(list, num)
		}
		freq[num]++
	}
	sort.Slice(list, func(i, j int) bool {
		return freq[list[i]] > freq[list[j]]
	})
	return list[0:k]
}
