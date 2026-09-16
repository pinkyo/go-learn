package main

func main() {
}

func distantSubarrays(nums []int, goal int, k int) int64 {
	n := len(nums)
	total := int64(n) * int64(n+1) / 2

	pre := make([]int64, n+1)
	for i, v := range nums {
		pre[i+1] = pre[i] + int64(v)
	}

	// 返回 i < j 且 lo <= pre[j]-pre[i] <= hi 的对数
	countPairs := func(lo, hi int64) int64 {
		if lo > hi {
			return 0
		}
		arr := make([]int64, len(pre))
		copy(arr, pre)
		buf := make([]int64, len(arr)) // 归并用缓存

		var sort func(start, end int) int64
		sort = func(start, end int) int64 {
			if start >= end {
				return 0
			}
			mid := (start + end) / 2
			res := sort(start, mid) + sort(mid+1, end)

			// 左右两半已各自升序，统计跨半且 i<j 的对
			l, r := start, start
			for j := mid + 1; j <= end; j++ {
				for l <= mid && arr[l] < arr[j]-hi { // P[i] >= P[j]-hi
					l++
				}
				for r <= mid && arr[r] <= arr[j]-lo { // P[i] <= P[j]-lo
					r++
				}
				res += int64(r - l)
			}

			// 归并
			copy(buf[start:end+1], arr[start:end+1])
			a, b := start, mid+1
			for i := start; i <= end; i++ {
				if a > mid {
					arr[i] = buf[b]
					b++
				} else if b > end || buf[a] <= buf[b] {
					arr[i] = buf[a]
					a++
				} else {
					arr[i] = buf[b]
					b++
				}
			}
			return res
		}
		return sort(0, len(arr)-1)
	}

	near := countPairs(int64(goal)-int64(k)+1, int64(goal)+int64(k)-1)
	return total - near
}
