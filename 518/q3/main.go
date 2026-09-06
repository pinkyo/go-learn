package main

import "fmt"

func main() {
	fmt.Println(countGroups([]int{1, 5, 6, 20}, []int{4, 3, 2, 3}, 1))
	// fmt.Println(countGroups([]int{677, 711, 942, 960}, []int{774, 951, 743, 5165}, 27))

	// fmt.Println(countGroups([]int{61, 640, 653, 863}, []int{615, 629, 454, 739}, 222))
}

func countGroups(position []int, speed []int, distance int) int {
	position2 := make([]int, 0, len(position))
	speed2 := make([]int, 0, len(position))
	for i := 0; i < len(position)-1; i++ {
		if position[i]+distance >= position[i+1] {
			continue
		}
		position2 = append(position2, position[i])
		speed2 = append(speed2, speed[i])
	}
	position2 = append(position2, position[len(position)-1])
	speed2 = append(speed2, speed[len(position)-1])

	position = position2
	speed = speed2

	rightMin := make([]int, len(position))
	rightMin[len(position)-1] = speed[len(position)-1]
	for i := len(position) - 2; i >= 0; i-- {
		rightMin[i] = min(rightMin[i+1], speed[i])
	}
	ans := 0
	for i := 0; i < len(position)-1; i++ {
		if speed[i] > rightMin[i+1] {
			continue
		}
		ans++
	}
	ans++

	return ans
}
