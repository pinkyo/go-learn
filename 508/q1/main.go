package main

import "sort"

func main() {
}

func maxSum(nums []int, k int, mul int) int64 {
	sort.Ints(nums)
	result := 0
	for i := 0; i < k; i++ {
		if mul <= 0 {
			result += nums[len(nums)-1-i]
			continue
		}
		result += nums[len(nums)-1-i] * mul
		mul--
	}
	return int64(result)
}
