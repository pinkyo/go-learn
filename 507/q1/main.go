package main

func main() {
}

func maxDistance(moves string) int {
	x, y, res := 0, 0, 0
	for _, ch := range moves {
		switch ch {
		case 'L':
			x--
		case 'R':
			x++
		case 'U':
			y++
		case 'D':
			y--
		default:
			res++
		}
	}
	ans := abs(x) + abs(y) + res
	return ans
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
