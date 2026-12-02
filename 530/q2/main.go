package main

import "fmt"

func main() {
	fmt.Println(countValidStrings(3, 1))
}

func countValidStrings(n int, k int) int {
	mod := 1000000007
	if k >= n {
		return fastExp(26, n, mod)
	}
	return (fastExp(26, k, mod) * fastExp(25, n-k, mod)) % mod
}

func fastExp(base, exp, mod int) int {
	ans := 1
	for exp > 0 {
		if exp%2 == 1 {
			ans = (ans * base) % mod
		}
		base = (base * base) % mod
		exp /= 2
	}
	return ans
}
