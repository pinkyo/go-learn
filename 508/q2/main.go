package main

import (
	"fmt"
	"sort"
)

func main() {
	// fmt.Println(filterOccupiedIntervals([][]int{{2, 6}, {4, 8}, {10, 10}, {10, 12}, {14, 16}}, 7, 11))
	fmt.Println(filterOccupiedIntervals([][]int{{1, 1}, {2, 2}}, 100, 100))
}

func filterOccupiedIntervals(occupiedIntervals [][]int, freeStart int, freeEnd int) [][]int {
	sort.Slice(occupiedIntervals, func(i, j int) bool {
		return occupiedIntervals[i][0] < occupiedIntervals[j][0]
	})

	mergedOccupiedIntervals := make([][]int, 0, len(occupiedIntervals))
	mergedOccupiedIntervals = append(mergedOccupiedIntervals, occupiedIntervals[0])
	for i := 1; i < len(occupiedIntervals); i++ {
		if mergedOccupiedIntervals[len(mergedOccupiedIntervals)-1][1]+1 < occupiedIntervals[i][0] {
			mergedOccupiedIntervals = append(mergedOccupiedIntervals, occupiedIntervals[i])
		} else {
			mergedOccupiedIntervals[len(mergedOccupiedIntervals)-1][1] = max(mergedOccupiedIntervals[len(mergedOccupiedIntervals)-1][1], occupiedIntervals[i][1])
		}
	}
	occupiedIntervals = mergedOccupiedIntervals

	result := make([][]int, 0, len(occupiedIntervals))
	for i := 0; i < len(occupiedIntervals); i++ {
		arr := [][]int{}
		if occupiedIntervals[i][0] < freeStart && occupiedIntervals[i][1] >= freeStart {
			arr = append(arr, []int{occupiedIntervals[i][0], freeStart - 1})
		}
		if occupiedIntervals[i][0] <= freeEnd && occupiedIntervals[i][1] > freeEnd {
			arr = append(arr, []int{freeEnd + 1, occupiedIntervals[i][1]})
		}
		if occupiedIntervals[i][1] < freeStart || occupiedIntervals[i][0] > freeEnd {
			arr = append(arr, occupiedIntervals[i])
		}
		if len(arr) == 0 {
			continue
		}
		result = append(result, arr...)

	}
	return result
}
