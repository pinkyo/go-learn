package main

import "math"

func main() {
}

func elevatorRequests(n int, requests []int) int {
	cur := 0
	ans := 0
	for _, v := range requests {
		ans += int(math.Abs(float64(cur - v)))
		cur = v
	}
	return ans
}
