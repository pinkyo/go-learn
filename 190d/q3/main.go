package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println('a' + 25)
	fmt.Println(largestString([]int{2, 5, 7}))
	fmt.Println(largestString([]int{1e9}))
}

func largestString(nums []int) []string {
	result := make([]string, 0, len(nums))
	for _, num := range nums {
		tmp := ""
		numcp := num
		for i := 0; i < 32 && numcp > 0; i++ {
			if numcp&1 == 1 {
				if i <= 25 {
					tmp = string(rune('a'+i)) + tmp
				} else {
					tmp = strings.Repeat(string(rune('z')), 1<<(i-26)) + tmp
				}
			}
			numcp >>= 1
		}
		result = append(result, tmp)
	}
	return result
}
