package main

func main() {
}

func minOperations(nums []int) int {
	exist := make(map[int]bool)
	idx := -1
	for i := len(nums) - 1; i >= 0; i-- {
		if exist[nums[i]] {
			idx = i
			break
		}
		exist[nums[i]] = true
	}
	return (idx + 1 + 2) / 3
}
