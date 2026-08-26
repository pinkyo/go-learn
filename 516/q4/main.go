package main

import (
	"fmt"
	"math/rand"
	"sort"
)

func main() {
	fmt.Println(validSubarrays([]int{1, 2, 2, 1}, 2, [][]int{{0, 1}, {0, 3}, {1, 2}}))
}

func validSubarrays(nums []int, k int, queries [][]int) []bool {
	n := len(nums)
	q := len(queries)

	maxNum := 100000
	hash := make([]uint64, maxNum+1)
	rng := rand.New(rand.NewSource(42))
	for i := range hash {
		hash[i] = rng.Uint64()
	}

	pref := make([]uint64, n+1)
	for i := 0; i < n; i++ {
		pref[i+1] = pref[i] ^ hash[nums[i]]
	}

	type queryInfo struct {
		l, r, idx int
	}
	qs := make([]queryInfo, q)
	for i := 0; i < q; i++ {
		qs[i] = queryInfo{queries[i][0], queries[i][1], i}
	}
	sort.Slice(qs, func(i, j int) bool {
		return qs[i].r < qs[j].r
	})

	bit := make([]int, n+1)
	add := func(idx, val int) {
		for i := idx + 1; i <= n; i += i & -i {
			bit[i] += val
		}
	}
	prefixSum := func(idx int) int {
		s := 0
		for i := idx + 1; i > 0; i -= i & -i {
			s += bit[i]
		}
		return s
	}
	rangeSum := func(l, r int) int {
		return prefixSum(r) - prefixSum(l-1)
	}

	res := make([]bool, q)
	last := make([]int, maxNum+1)
	for i := range last {
		last[i] = -1
	}

	ptr := 0
	for i := 0; i < n; i++ {
		if last[nums[i]] != -1 {
			add(last[nums[i]], -1)
		}
		last[nums[i]] = i
		add(i, 1)

		for ptr < q && qs[ptr].r == i {
			l, r, idx := qs[ptr].l, qs[ptr].r, qs[ptr].idx
			distinct := rangeSum(l, r)
			allEven := pref[r+1]^pref[l] == 0
			res[idx] = distinct == k && allEven
			ptr++
		}
	}

	return res
}
