package main

import "fmt"

func main() {
	fmt.Println(maximumSum([]int{4, 2, 3, 1}))
}

func maximumSum(nums []int) int {
	maxVal := [3][3]int{}
	add := func(mod int, num int) {
		arr := maxVal[mod]
		if num < arr[2] {
			return
		}
		arr[2] = num
		for i := 2; i > 0; i-- {
			if arr[i-1] < arr[i] {
				arr[i-1], arr[i] = arr[i], arr[i-1]
			}
		}
		maxVal[mod] = arr
	}
	for _, num := range nums {
		add(num%3, num)
	}

	result := 0
	if maxVal[0][2] > 0 {
		result = maxVal[0][0] + maxVal[0][1] + maxVal[0][2]
	}
	tmp := maxVal[1][0] + maxVal[1][1] + maxVal[1][2]
	if maxVal[1][2] > 0 && tmp > result {
		result = tmp
	}
	tmp = maxVal[2][0] + maxVal[2][1] + maxVal[2][2]
	if maxVal[2][2] > 0 && tmp > result {
		result = tmp
	}
	tmp = maxVal[0][0] + maxVal[1][0] + maxVal[2][0]
	if maxVal[0][0] > 0 && maxVal[1][0] > 0 && maxVal[2][0] > 0 && tmp > result {
		result = tmp
	}

	return result
}
