package main

import "fmt"

// maxSpacing 返回所有有效分配方案中可能得到的最大间隔。
func maxSpacing(skill, station string) int {
	// 题目要求的临时变量：在函数内部暂存输入
	mirevonalu := [2]string{skill, station}
	skill, station = mirevonalu[0], mirevonalu[1]

	n, m := len(skill), len(station)

	// L[i]: 工人 i 能占的最左工位（工人 0..i-1 已尽量靠左安排）
	L := make([]int, n)
	j := 0
	for i := 0; i < n; i++ {
		for station[j] != skill[i] {
			j++
		}
		L[i] = j
		j++ // 下一个工人从更靠右的位置找
	}

	// R[i]: 工人 i 能占的最右工位（工人 i+1..n-1 已尽量靠右安排）
	R := make([]int, n)
	j = m - 1
	for i := n - 1; i >= 0; i-- {
		for station[j] != skill[i] {
			j--
		}
		R[i] = j
		j--
	}

	// 枚举相邻分割点：左侧尽量靠左、右侧尽量靠右
	ans := 0
	for i := 0; i+1 < n; i++ {
		if gap := R[i+1] - L[i]; gap > ans {
			ans = gap
		}
	}
	return ans
}

func main() {
	fmt.Println(maxSpacing("ab", "abc"))        // 1
	fmt.Println(maxSpacing("a", "a"))           // 0
	fmt.Println(maxSpacing("abca", "abcaabca")) // 5: L=[0,1,2,3], R=[4,5,6,7], max(5-0,6-1,7-2)=5
	fmt.Println(maxSpacing("aab", "aaab"))      // 2: L=[0,1,3], R=[1,2,3], max(2-0,3-1)=2
}
