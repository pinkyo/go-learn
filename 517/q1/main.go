package main

func main() {
}

func countSpecialIntegers(nums []int) int {
	siMap := make(map[int]bool)
	preMap := make(map[int]int)
	for i, v := range nums {
		if _, ok := siMap[v]; !ok {
			siMap[v] = true
		}
		if p, ok := preMap[v]; ok && p < i-1 {
			siMap[v] = false
		}
		preMap[v] = i
	}

	cnt := 0
	for _, v := range siMap {
		if v {
			cnt++
		}
	}
	return cnt
}
