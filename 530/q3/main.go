package main

import (
	"fmt"
	"math"
	"sort"
)

func main() {
	fmt.Println(maxRevenue([]int{1, 2, 3, 4, 5}, []int{2, 3, 5, 4, 6}, 2, 2))
}

// maxRevenue 返回能获得的最大总收益。
//
// dp[i][0]: 城市 i 建普通牌，且没有数字牌，之前的牌与 i 距离 >= gap
// dp[i][1]: 城市 i 建数字牌，之前的牌全是普通牌且与 i 距离 >= 2*gap
// dp[i][2]: 城市 i 建普通牌，且之前已有数字牌，之前的牌与 i 距离 >= gap
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	if n == 0 {
		return 0
	}

	// lastWithin(limit) 返回位置 <= limit 的最大下标，不存在则为 -1。
	lastWithin := func(limit int) int {
		return sort.Search(n, func(k int) bool { return positions[k] > limit }) - 1
	}

	dp := make([][3]int64, n)
	// best0[i] = max(dp[0..i][0])
	// best1[i] = max(dp[0..i][1])：最后一个是数字牌，下一个牌需距离 >= 2*gap
	// best2[i] = max(dp[0..i][2])：最后一个是普通牌，下一个牌需距离 >= gap
	best0 := make([]int64, n)
	best1 := make([]int64, n)
	best2 := make([]int64, n)
	best0[0], best1[0], best2[0] = impossible, impossible, impossible

	var ans int64
	for i, p := range positions {
		r := int64(revenue[i])

		// 普通牌：之前可以没有牌
		dp[i][0] = r
		if j := lastWithin(p - gap); j >= 0 && best0[j] > 0 {
			dp[i][0] += best0[j]
		}

		// 数字牌：之前可以没有牌，但有的话必须是普通牌且距离 >= 2*gap
		prev := int64(0)
		if j := lastWithin(p - 2*gap); j >= 0 && best0[j] != impossible {
			prev = max(best0[j], 0)
		}
		dp[i][1] = r*int64(boost) + prev

		// 已有数字牌后的普通牌：
		//   - 接在普通牌 dp[j][2] 后面只需距离 >= gap
		//   - 直接接在数字牌 dp[j][1] 后面需要距离 >= 2*gap
		dp[i][2] = impossible
		if j := lastWithin(p - gap); j >= 0 && best2[j] != impossible {
			dp[i][2] = r + best2[j]
		}
		if j := lastWithin(p - 2*gap); j >= 0 && best1[j] != impossible {
			dp[i][2] = max(dp[i][2], r+best1[j])
		}

		if i > 0 {
			best0[i] = best0[i-1]
			best1[i] = best1[i-1]
			best2[i] = best2[i-1]
		}
		best0[i] = max(best0[i], dp[i][0])
		best1[i] = max(best1[i], dp[i][1])
		best2[i] = max(best2[i], dp[i][2])
		for s := 0; s < 3; s++ {
			ans = max(ans, dp[i][s])
		}
	}
	return ans
}

// impossible 表示该状态不可达。
const impossible = math.MinInt64 / 4

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
