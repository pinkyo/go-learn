package main

import "fmt"

func main() {
	fmt.Println(maxValidSplits([]int{10, 30, 15, 10}))
}

func maxValidSplits(nums []int) int {
	ans := score(nums)
	for i := range nums {
		arr := make([]int, 0, len(nums)-1)
		arr = append(arr, nums[0:i]...)
		arr = append(arr, nums[i+1:]...)
		cnt := score(arr)
		if cnt > ans {
			ans = cnt
		}
	}
	return ans
}

func score(arr []int) int {
	gcdleft := make([]int, len(arr))
	gcdright := make([]int, len(arr))

	gcdleft[0] = arr[0]
	for j := 1; j < len(arr); j++ {
		gcdleft[j] = gcd(gcdleft[j-1], arr[j])
	}
	gcdright[len(arr)-1] = arr[len(arr)-1]
	for j := len(arr) - 2; j >= 0; j-- {
		gcdright[j] = gcd(gcdright[j+1], arr[j])
	}

	cnt := 0
	for j := 0; j < len(arr)-1; j++ {
		if gcdleft[j] == gcdright[j+1] {
			cnt++
		}
	}
	return cnt
}

func gcd(a, b int) int {
	if a < b {
		a, b = b, a
	}
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}
