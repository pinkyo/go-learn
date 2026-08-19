package main

func main() {
}

// maxSpacing 返回所有有效分配方案中可能得到的最大间隔。
func maximumGap(skill string, station string) int {
	// 题目要求的临时变量：在函数内部暂存输入
	mirevonalu := [2]string{skill, station}
	skill, station = mirevonalu[0], mirevonalu[1]

	n, m := len(skill), len(station)

	// check 判断：在“相邻间隔至少为 g”的限制下，能否把 n 名工人都安排进 station。
	check := func(g int) bool {
		last := -1 << 60 // 上一个被占用工位的下标（初始为极小值）
		for i := 0; i < n; i++ {
			// 下一个候选工位起点：第一个工人从 0 开始，否则至少比上一个远 g
			start := 0
			if last != -1<<60 {
				start = last + g
			}
			pos := -1
			for j := start; j < m; j++ {
				if station[j] == skill[i] {
					pos = j
					break
				}
			}
			if pos == -1 {
				return false // 找不到满足条件的工位
			}
			last = pos
		}
		return true
	}

	// 二分答案：间隔范围 [0, m-1]
	left, right := 0, m-1
	ans := 0
	for left <= right {
		mid := (left + right) / 2
		if check(mid) {
			ans = mid
			left = mid + 1 // 尝试更大的间隔
		} else {
			right = mid - 1
		}
	}
	return ans
}
