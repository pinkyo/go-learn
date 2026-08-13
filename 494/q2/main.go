package main

func main() {
}

func uniformArray(nums1 []int) bool {
	min := nums1[0]
	eventCnt := 0
	for _, num := range nums1 {
		if num < min {
			min = num
		}
		if num%2 == 0 {
			eventCnt++
		}
	}

	return min%2 == 1 || eventCnt == len(nums1)
}
