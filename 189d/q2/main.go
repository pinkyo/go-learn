package main

import "math"

func main() {
}

func minOperations(s string) int {
	result := math.MaxInt
	for i := 0; i < len(s); i++ {
		left, right := 0, len(s)-1
		ans := i
		for left < right {
			ans += int(min((s[left]-s[right]+26)%26, (s[right]-s[left]+26)%26))
			left++
			right--
		}
		if ans < result {
			result = ans
		}
		s = s[1:] + s[:1]
	}

	return result
}
