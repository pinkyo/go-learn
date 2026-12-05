package main

func main() {
}

func countValidSubarrays(nums []int, x int) int {
	ans := 0
	for i := 0; i < len(nums); i++ {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if last(sum) == x && first(sum) == x {
				ans++
			}
		}
	}
	return ans
}

func last(num int) int {
	return num % 10
}

func first(num int) int {
	for num >= 10 {
		num /= 10
	}
	return num
}
