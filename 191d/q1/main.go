package main

func main() {
}

func countSpecialIntegers(nums []int) int {
	idxMap := make(map[int][]int)
	ignoreMap := make(map[int]bool)
	for i, num := range nums {
		if ignoreMap[num] {
			continue
		}
		idxMap[num] = append(idxMap[num], i)
		last := len(idxMap[num]) - 1
		if len(idxMap[num]) >= 3 {
			if idxMap[num][last]-idxMap[num][last-1] != idxMap[num][last-1]-idxMap[num][last-2] {
				ignoreMap[num] = true
			}
		}
	}

	ans := 0
	for num, idxs := range idxMap {
		if len(idxs) < 3 || ignoreMap[num] {
			continue
		}
		ans++
	}
	return ans
}
