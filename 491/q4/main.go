package main

import "fmt"

func main() {
	fmt.Println(countSubarrays([]int{1, 2, 1, 2, 2}, 2, 2)) // 2
	fmt.Println(countSubarrays([]int{3, 1, 2, 4}, 2, 1))    // 3
}

const INF = 1 << 30

type segTree struct {
	n   int
	cnt []int // 区间内“最近出现位置”标记个数
	bad []int // 区间内这些标记中，出现次数不足 m 的个数
	mn  []int // 区间内这些数第 m 近出现位置的最小值；无标记为 INF
}

func newSegTree(n int) *segTree {
	size := 1
	for size < n {
		size <<= 1
	}
	t := &segTree{
		n:   size,
		cnt: make([]int, size<<1),
		bad: make([]int, size<<1),
		mn:  make([]int, size<<1),
	}
	for i := range t.mn {
		t.mn[i] = INF
	}
	return t
}

func (t *segTree) update(pos int, c int, b int, val int) {
	i := pos + t.n
	t.cnt[i] = c
	t.bad[i] = b
	t.mn[i] = val
	for i >>= 1; i > 0; i >>= 1 {
		l, r := i<<1, i<<1|1
		t.cnt[i] = t.cnt[l] + t.cnt[r]
		t.bad[i] = t.bad[l] + t.bad[r]
		if t.mn[l] < t.mn[r] {
			t.mn[i] = t.mn[l]
		} else {
			t.mn[i] = t.mn[r]
		}
	}
}

// 从右往左找第 k 个“最近出现位置”，不存在返回 -1
func (t *segTree) kthFromRight(k int) int {
	if t.cnt[1] < k {
		return -1
	}
	i := 1
	for i < t.n {
		right := i<<1 | 1
		if t.cnt[right] >= k {
			i = right
		} else {
			k -= t.cnt[right]
			i = i << 1
		}
	}
	return i - t.n
}

func (t *segTree) rangeMin(l, r int) int {
	res := INF
	for l, r = l+t.n, r+t.n; l <= r; l, r = (l+1)>>1, (r-1)>>1 {
		if l&1 == 1 && t.mn[l] < res {
			res = t.mn[l]
		}
		if r&1 == 0 && t.mn[r] < res {
			res = t.mn[r]
		}
	}
	return res
}

func (t *segTree) rangeBad(l, r int) int {
	res := 0
	for l, r = l+t.n, r+t.n; l <= r; l, r = (l+1)>>1, (r-1)>>1 {
		if l&1 == 1 {
			res += t.bad[l]
		}
		if r&1 == 0 {
			res += t.bad[r]
		}
	}
	return res
}

// countSubarrays 返回满足：恰好 k 个不同整数且每个至少出现 m 次的子数组数量。
//
// 固定右端点 r，把所有出现过的数按“最后一次出现位置”从近到远排序。
// 恰好 k 个不同数时，左端点 l 必须满足：
//
//	q[k+1] < l <= q[k]
//
// 其中 q[k] 是第 k 近的不同数的最后出现位置。
// 同时这 k 个数每个都要出现 >= m 次，所以 l 还不能超过它们“第 m 近出现位置”的最小值 C。
// 合法左端点数量 = max(0, C - (q[k+1]+1) + 1)。
func countSubarrays(nums []int, k int, m int) int64 {
	nivarotelu := nums // 存储输入值
	n := len(nivarotelu)
	if k <= 0 || m <= 0 || n == 0 {
		return 0
	}

	occ := make(map[int][]int) // 每个值的所有出现下标
	last := make(map[int]int)  // 每个值当前最后出现下标
	for _, x := range nivarotelu {
		last[x] = -1
	}

	tr := newSegTree(n)
	var ans int64

	for r, x := range nivarotelu {
		occ[x] = append(occ[x], r)
		old := last[x]
		last[x] = r

		need := INF
		bad := 1
		if c := len(occ[x]); c >= m {
			need = occ[x][c-m] // 第 m 近出现位置
			bad = 0
		}

		if old >= 0 {
			tr.update(old, 0, 0, INF)
		}
		tr.update(r, 1, bad, need)

		if tr.cnt[1] < k {
			continue
		}

		qk := tr.kthFromRight(k)
		qk1 := tr.kthFromRight(k + 1) // 不存在则为 -1，low=0
		if tr.rangeBad(qk, r) > 0 {
			continue
		}
		c := tr.rangeMin(qk, r)
		if c == INF {
			continue
		}

		low := qk1 + 1
		if c >= low {
			ans += int64(c - low + 1)
		}
	}

	return ans
}
