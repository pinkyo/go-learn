package main

import "fmt"

func main() {
	fmt.Println(maxValidSplits([]int{10, 30, 15, 10}))
}

func maxValidSplits(nums []int) int {
	arr := nums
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

	cnt1 := 0
	for j := 0; j < len(arr)-1; j++ {
		if gcdleft[j] == gcdright[j+1] {
			cnt1++
		}
	}

	ans := cnt1
	for i := range nums {
		if i > 0 && i < len(arr)-1 && gcdleft[i] == gcdleft[i-1] && gcdright[i] == gcdright[i+1] {
			// 移除不影响后续的元素
			add := 0
			if gcdleft[i-1] == gcdright[i] {
				add -= 1
			}
			if gcdleft[i] == gcdright[i+1] {
				add -= 1
			}
			if gcdleft[i-1] == gcdright[i+1] {
				add += 1
			}
			if add > 0 && cnt1+add > ans {
				ans = cnt1 + add
			}
			continue
		}
		arr := make([]int, 0, len(nums)-1)
		arr = append(arr, nums[0:i]...)
		arr = append(arr, nums[i+1:]...)
		gcdleft1 := make([]int, len(arr))
		gcdright1 := make([]int, len(arr))
		copy(gcdleft1[0:i], gcdleft[0:i])
		copy(gcdright1[i:], gcdright[i+1:])

		gcdleft1[0] = arr[0]
		for j := max(i, 1); j < len(arr); j++ {
			gcdleft1[j] = gcd(gcdleft1[j-1], arr[j])
		}
		gcdright1[len(arr)-1] = arr[len(arr)-1]
		for j := min(i, len(arr)-2); j >= 0; j-- {
			gcdright1[j] = gcd(gcdright1[j+1], arr[j])
		}
		cnt := 0
		for j := 0; j < len(arr)-1; j++ {
			if gcdleft1[j] == gcdright1[j+1] {
				cnt++
			}
		}
		if cnt > ans {
			ans = cnt
		}
	}
	return ans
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
