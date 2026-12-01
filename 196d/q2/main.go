package main

import "sort"

func main() {
}

func minRange(a int, b int, c int) int {
	nums := []int{a, b, c}
	sort.Ints(nums)
	return min(abs(nums[2]-nums[0]), nums[1])
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
