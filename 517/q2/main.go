package main

func main() {
}

func sumDecoded(nums []int64) int {
	ans := 0
	for _, v := range nums {
		width := int(v) % 10
		d := int(v) / 10
		x, y := calXandY(width, d)
		ans += pow(x, y)
		ans %= int(1e9 + 7)
	}
	return ans
}

func calXandY(width int, d int) (int, int) {
	digits := make([]int, 0)
	for d > 0 {
		digits = append(digits, d%10)
		d /= 10
	}
	for i := 0; i < len(digits)/2; i++ {
		digits[i], digits[len(digits)-1-i] = digits[len(digits)-1-i], digits[i]
	}

	x, y := 0, 0
	for i := 0; i < width; i++ {
		x = x*10 + digits[i]
	}
	for i := width; i < len(digits); i++ {
		y = y*10 + digits[i]
	}
	return x, y
}

func pow(x, y int) int {
	if y == 0 {
		return 1
	}
	val := pow(x, y/2) % int(1e9+7)
	ans := val * val % int(1e9+7)

	if y%2 == 0 {
		return ans
	}
	return ans * x % int(1e9+7)
}
