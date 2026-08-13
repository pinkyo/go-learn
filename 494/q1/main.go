package main

func main() {
}

func uniformArray(nums1 []int) bool {
	oddCnt := 0
	for _, num := range nums1 {
		if num%2 == 1 {
			oddCnt++
		}
	}
	return oddCnt == 1 && oddCnt < len(nums1)
}
