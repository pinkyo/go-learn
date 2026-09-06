package main

func main() {
}

func countGoodRotations(nums []int) int {
	ans := 0

	sum := 0
	for i := 0; i < len(nums)/2; i++ {
		sum += nums[i]
	}
	total := sum
	for i := len(nums) / 2; i < len(nums); i++ {
		total += nums[i]
	}
	if sum > total-sum {
		ans++
	}
	for i := 0; i < len(nums)-1; i++ {
		sum -= nums[i]
		sum += nums[(i+len(nums)/2)%len(nums)]
		if sum > total-sum {
			ans++
		}
	}

	return ans
}
