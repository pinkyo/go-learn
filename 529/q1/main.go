package main

func main() {
}

func countDominantElements(nums []int) int {
	count := 0
	for i := 0; i < len(nums); i++ {
		if i > 0 && i < len(nums)-1 {
			if nums[i]*2 >= (nums[i+1] + nums[i-1]) {
				count++
			}
		} else if i > 0 {
			if nums[i] >= nums[i-1] {
				count++
			}
		} else if i < len(nums)-1 {
			if nums[i] >= nums[i+1] {
				count++
			}
		} else {
			count++
		}
	}
	return count
}
