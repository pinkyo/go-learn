package main

import (
	"fmt"
	"math"
)

func main() {
	// fmt.Println(minOperations([]int{5, 6, 10}, 4))
	fmt.Println(minOperations([]int{10, 2}, 13))
}

func minOperations(nums []int, sum int) int {
	dp := make([]int, sum+1)
	dp[0] = 0
	for i := 1; i <= sum; i++ {
		dp[i] = math.MaxInt32
	}
	for _, v := range nums {
		dp2 := make([]int, sum+1)
		copy(dp2, dp)
		cntMap := make(map[int]int)
		cntMap[v] = 0
		v1 := v / 2
		cnt := 1
		for v1 > 0 {
			if c, ok := cntMap[v1]; !ok || c > cnt {
				cntMap[v1] = cnt
			}
			v1 /= 2
			cnt++
		}
		for v, c := range cntMap {
			cnt = c + 1
			v2 := v * 2
			for v2 <= sum {
				if c, ok := cntMap[v2]; !ok || c > cnt {
					cntMap[v2] = cnt
				}
				cnt++
				v2 *= 2
			}
		}

		for v2, cnt := range cntMap {
			for i := sum; i >= v2; i-- {
				if dp[i-v2] != math.MaxInt32 {
					dp2[i] = min(dp2[i], dp[i-v2]+cnt)
				}
			}
		}
		copy(dp, dp2)
	}

	if dp[sum] == math.MaxInt32 {
		return -1
	}
	return dp[sum]
}
