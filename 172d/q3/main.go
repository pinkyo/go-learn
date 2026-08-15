package main

import "container/heap"

func main() {
}

type hp []int

func (h hp) Len() int {
	return len(h)
}

func (h hp) Less(i, j int) bool {
	return h[i] > h[j]
}

func (h hp) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *hp) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *hp) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func maximumScore(nums []int, s string) int64 {
	slice := make([]int, 0, len(nums))
	h := hp(slice)
	heap.Init(&h)
	result := int64(0)
	for i := 0; i < len(s); i++ {
		heap.Push(&h, nums[i])
		if s[i] == '1' {
			result += int64(heap.Pop(&h).(int))
		}
	}
	return result
}
