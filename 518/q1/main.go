package main

import "fmt"

func main() {
	fmt.Println(countRotations("aab", 1))
}

func countRotations(s string, k int) int {
	score := 0
	if s[0] == s[len(s)-1] {
		score++
	}
	for i := 0; i < len(s)-1; i++ {
		if s[i] == s[i+1] {
			score++
		}
	}

	if score != k && score != k+1 {
		return 0
	}

	if score == k {
		return len(s) - score
	}
	return score
}
