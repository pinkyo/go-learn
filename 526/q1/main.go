package main

import (
	"math"
	"strconv"
)

func main() {
}

func minMergedInteger(nums []int) int {
	ans := math.MaxInt64
	for i := 0; i < len(nums); i += 2 {
		val := strconv.Itoa(nums[i]) + strconv.Itoa(nums[i+1])
		valInt, _ := strconv.Atoi(val)
		ans = min(ans, valInt)
	}

	return ans
}
