package main

import (
	"fmt"
	"sort"
)

func main() {
	// 验证函数：根据结果数组生成所有子集和，验证是否与输入匹配
	verify := func(n int, sums []int, ans []int) bool {
		// 生成 ans 的所有子集和
		genSums := []int{0}
		for _, x := range ans {
			m := len(genSums)
			for i := 0; i < m; i++ {
				genSums = append(genSums, genSums[i]+x)
			}
		}
		sort.Ints(genSums)
		sortedSums := make([]int, len(sums))
		copy(sortedSums, sums)
		sort.Ints(sortedSums)
		if len(genSums) != len(sortedSums) {
			return false
		}
		for i := range genSums {
			if genSums[i] != sortedSums[i] {
				return false
			}
		}
		return true
	}

	testCases := []struct {
		n    int
		sums []int
	}{
		{3, []int{0, 1, 2, 3, 3, 4, 5, 6}},    // [1,2,3]
		{2, []int{-1, 0, 1, 2}},               // [-1,2]
		{1, []int{0, 5}},                      // [5]
		{2, []int{0, 0, 0, 0}},                // [0,0]
		{3, []int{-3, -2, -1, 0, 0, 1, 2, 3}}, // [1,2,-3]
		{3, []int{0, 0, 0, 0, 0, 0, 0, 0}},    // [0,0,0]
		{2, []int{0, 0, 0, 0}},                // [0,0]
	}

	for i, tc := range testCases {
		result := recoverArray(tc.n, tc.sums)
		ok := verify(tc.n, tc.sums, result)
		status := "✓"
		if !ok {
			status = "✗"
		}
		fmt.Printf("测试 %d: n=%d, result=%v %s\n", i+1, tc.n, result, status)
	}
}

func recoverArray(n int, sums []int) []int {
	sort.Ints(sums)
	ans := make([]int, 0, n)

	for len(sums) > 1 {
		d := sums[len(sums)-1] - sums[len(sums)-2]

		// 当 d == 0 时，说明元素为 0，直接取一半的子集和即可
		if d == 0 {
			ans = append(ans, 0)
			newSums := make([]int, 0, len(sums)/2)
			for i := 0; i < len(sums); i += 2 {
				newSums = append(newSums, sums[i])
			}
			sums = newSums
			continue
		}

		cnt := make(map[int]int)
		for _, s := range sums {
			cnt[s]++
		}

		left := make([]int, 0, len(sums)/2)
		right := make([]int, 0, len(sums)/2)
		leftHasZero := false

		for _, s := range sums {
			if cnt[s] == 0 {
				continue
			}
			// 先检查 s+d 是否存在，再消费
			if cnt[s+d] > 0 {
				cnt[s]--
				cnt[s+d]--
				left = append(left, s)
				right = append(right, s+d)
				if s == 0 {
					leftHasZero = true
				}
			}
		}

		if leftHasZero {
			ans = append(ans, d)
			sums = left
		} else {
			ans = append(ans, -d)
			sums = right
		}
	}

	return ans
}
