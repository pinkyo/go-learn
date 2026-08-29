package main

func main() {
}

func minBishopMoves(source []int, target []int) int {
	if source[0] == target[0] && source[1] == target[1] {
		return 0
	}
	if color(source) != color(target) {
		return -1
	}
	if abs(source[0]-target[0]) == abs(source[1]-target[1]) {
		return 1
	}

	// 其他情况
	return 2
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func color(pos []int) int {
	if pos[0]%2 != pos[1]%2 {
		return 0 // black
	}
	return 1 // white
}
