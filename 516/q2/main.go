package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println(findDisappearedNumbers([]int{2, 3, 5}, 2, 3))
}

func findDisappearedNumbers(nums []int, lower int, upper int) [][]int {
	sort.Ints(nums)
	from := lower
	to := upper
	res := [][]int{}
	for i := 0; i < len(nums); i++ {
		if nums[i] > from && nums[i] <= to {
			res = append(res, []int{from, min(nums[i]-1, to)})
		}
		if from < nums[i]+1 && nums[i] <= to {
			from = nums[i] + 1
		}
	}
	if to >= from {
		res = append(res, []int{from, to})
	}
	return res
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
