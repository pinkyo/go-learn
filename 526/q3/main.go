package main

func main() {
}

func minOperations(nums []int, locked []int, k int) int {
	ans := 0
	for i := 0; i < len(nums); i++ {
		for j := len(nums) - 1; j > i; j-- {
			if nums[j-1] > nums[j] {
				if locked[j-1] == 1 {
					locked[j-1] = 0
					ans++
					k--
				}
				if locked[j] == 1 {
					locked[j] = 0
					ans++
					k--
				}
				if k < 0 {
					return -1
				}
				nums[j], nums[j-1] = nums[j-1], nums[j]
				ans++
			}
		}
	}
	return ans
}
