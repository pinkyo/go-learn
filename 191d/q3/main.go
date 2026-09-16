package main

import "fmt"

func main() {
	fmt.Println(minDays(64))
}

func minDays(n int) int {
	var helper func(v int) int
	helper = func(v int) int {
		if v == 0 {
			return 0
		}
		cur := 0
		i := 1
		for ; cur+i <= v; i++ {
			cur += i
		}
		if cur == v {
			return i - 1
		}
		ans1 := i + helper(v-cur)
		ans2 := ans1
		if i >= 4 {
			ans2 = i - 1 + helper(v-cur+i-1)
			ans3 := i - 2 + helper(v-cur+i-1+i-2)
			ans2 = min(ans2, ans3)
		}
		return min(ans1, ans2)
	}

	return helper(n)
}
