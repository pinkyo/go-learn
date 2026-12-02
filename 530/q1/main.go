package main

func main() {
}

func findMirrorException(nums []int) int {
	if len(nums) == 0 {
		return -1
	}
	numMap := make(map[int]bool)
	for _, num := range nums {
		numMap[num] = true
	}
	for _, num := range nums {
		mirror := calMirror(num)
		if !numMap[mirror] {
			return num
		}
	}

	return -1
}

func calMirror(num int) int {
	ans := 0
	for num > 0 {
		ans = ans*10 + num%10
		num /= 10
	}
	return ans
}
