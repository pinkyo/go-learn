package main

import "fmt"

func main() {
	fmt.Println(minimumMaxValue(2, 0, 1))
}

func minimumMaxValue(n int, index int, value int) int64 {
	if value == 1 {
		return -1
	}
	minfactor := minFactor(value)
	first := value
	if index > 0 {
		first -= minfactor
	}
	if index > 1 {
		first -= (index - 1) * 2
	}
	if first <= 0 {
		return -1
	}

	ans := value
	if index+1 < n {
		ans += minfactor
	}
	if index+2 < n {
		ans += (n - (index + 2)) * 2
	}
	return int64(ans)
}

func minFactor(val int) int {
	for i := 2; i*i <= val; i++ {
		if val%i == 0 {
			return i
		}
	}
	return val
}
