package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(multiply("11", "12"))
	fmt.Println(multiply("25", "25"))
}

func multiply(a, b string) string {
	result := make([]int, len(a)+len(b)+1)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			result[len(a)+len(b)-2-(i+j)] += int(a[i]-'0') * int(b[j]-'0')
		}
	}
	for i := 0; i < len(result)-1; i++ {
		result[i+1] += result[i] / 10
		result[i] = result[i] % 10
	}
	var ans strings.Builder
	i := len(result) - 1
	for result[i] == 0 {
		i--
	}
	for ; i >= 0; i-- {
		ans.WriteString(string(rune('0' + result[i])))
	}
	return ans.String()
}
