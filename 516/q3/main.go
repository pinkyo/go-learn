package main

import "fmt"

func main() {
	fmt.Println(longestSubarray([]int{6, 10, 15}, 2))
}

func longestSubarray(nums []int, k int) int {
	primeArr := make([]bool, 1e5+1)
	for i := 2; i < len(primeArr); i++ {
		primeArr[i] = true
	}
	for i := 2; i < len(primeArr); i++ {
		if !primeArr[i] {
			continue
		}
		for j := i * 2; j < len(primeArr); j += i {
			primeArr[j] = false
		}
	}

	findPrimeFactors := func(n int) []int {
		res := []int{}
		for i := 2; i*i <= n; i++ {
			if n%i != 0 {
				continue
			}
			if primeArr[i] {
				res = append(res, i)
			}
			if n/i != i && primeArr[n/i] {
				res = append(res, n/i)
			}
		}
		if n > 1 && primeArr[n] {
			res = append(res, n)
		}
		return res
	}

	cntMap := make(map[int]int)
	factorsArr := make([][]int, len(nums))
	fromIdx := 0
	ans := 0
	for i := 0; i < len(nums); i++ {
		factors := findPrimeFactors(nums[i])
		factorsArr[i] = factors
		for _, factor := range factors {
			cntMap[factor]++
		}
		for len(cntMap) > k && fromIdx <= i {
			factors2 := factorsArr[fromIdx]
			for _, factor := range factors2 {
				cntMap[factor]--
				if cntMap[factor] == 0 {
					delete(cntMap, factor)
				}
			}
			fromIdx++
		}
		if len(cntMap) <= k && ans < i-fromIdx+1 {
			ans = i - fromIdx + 1
		}
	}
	return ans
}
