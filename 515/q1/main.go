package main

import "math"

func main() {
}

func nearestDrone(drones [][]int, target []int) int {
	minDist := math.MaxInt
	idx := -1
	for i, drone := range drones {
		dist := abs(drone[0], target[0]) + abs(drone[1], target[1])
		if dist > drone[2] {
			continue
		}
		if dist < minDist {
			minDist = dist
			idx = i
		}
	}
	return idx
}

func abs(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}
