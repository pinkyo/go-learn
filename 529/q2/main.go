package main

import (
	"fmt"
	"math"
)

func main() {
	nums := []int{1, 2, 3}
	fmt.Println(minCost(nums))
}

func minCost(nums []int) int64 {
	ans := math.MaxInt64
	fromIdx := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] == nums[fromIdx] {
			continue
		}
		toIdx := i - 1
		if toIdx > 0 && toIdx < len(nums)-1 {
			cost := nums[toIdx]*fromIdx + nums[toIdx]*(len(nums)-toIdx-1)
			if cost < ans {
				ans = cost
			}
		}
		fromIdx = i
	}
	if fromIdx != len(nums)-1 {
		cost := nums[fromIdx] * fromIdx
		if cost < ans {
			ans = cost
		}
	}
	if ans == math.MaxInt64 {
		ans = 0
	}
	return int64(ans)
}
