package main

import (
	"fmt"
	"math"
)

func main() {
	// fmt.Println(minOperations([]int{10, 12, 14, 16}))
	fmt.Println(minOperations([]int{913}))
	// fmt.Println(minOperations([]int{51, 6, 38}))
	// fmt.Println(minOperations([]int{389, 324, 730, 913, 262, 631, 175, 626, 960, 162, 593, 444, 696, 173, 106}))
}

func minOperations(nums []int) int64 {
	ans := 0
	for i := 0; i < len(nums); i++ {
		val := nearPalindromeOps(nums[i])
		fmt.Println("num:", nums[i], "val:  ", val)
		ans += val
	}
	return int64(ans)
}

func nearPalindromeOps(val int) int {
	digits := []int{}
	tval := val
	for tval > 0 {
		digits = append(digits, tval%10)
		tval /= 10
	}
	if len(digits) <= 1 {
		return 0
	}
	if digits[0]%2 != digits[len(digits)-1]%2 && digits[len(digits)-1] == 1 {
		near1 := 9*int(math.Pow(10, float64(len(digits)-2))) - 2
		if len(digits) == 2 {
			near1 = 8
		}
		near2 := 2*int(math.Pow(10, float64(len(digits)-1))) + 2
		return min(val-near1, near2-val) / 2
	}
	if digits[0]%2 != digits[len(digits)-1]%2 && digits[len(digits)-1] > 1 && digits[len(digits)-1] < 9 {
		digit := digits[len(digits)-1]
		near1 := digit*int(math.Pow(10, float64(len(digits)-1))) - 10 + digit - 1
		digit = digits[len(digits)-1] + 1
		near2 := digit*int(math.Pow(10, float64(len(digits)-1))) + digit
		return min(val-near1, near2-val) / 2
	}
	if digits[0]%2 != digits[len(digits)-1]%2 && digits[len(digits)-1] == 9 {
		digit := digits[len(digits)-1]
		near1 := digit*int(math.Pow(10, float64(len(digits)-1))) - 10 + digit - 1
		return (val - near1) / 2
	}
	i := 0
	j := len(digits) - 1
	for ; i < j; i, j = i+1, j-1 {
		digits[i] = digits[j]
	}
	near := 0
	for _, d := range digits {
		near = near*10 + d
	}
	ans := abs(near-val) / 2
	if len(digits)%2 != 0 {
		digit := digits[len(digits)/2]
		if digit > 0 {
			digits[len(digits)/2] = digit - 1
			near := 0
			for _, d := range digits {
				near = near*10 + d
			}
			ans = min(ans, abs(near-val)/2)
		}
		if digit < 9 {
			digits[len(digits)/2] = digit + 1
			near = 0
			for _, d := range digits {
				near = near*10 + d
			}
			ans = min(ans, abs(near-val)/2)
		}
	}
	return ans
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
