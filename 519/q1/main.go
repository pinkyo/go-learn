package main

func main() {
	// 	n =
	// 3
	// grid =
	// [[1,2,3],[4,5,6],[7,8,9]]
	// rowShift =
	// [1,2,0]
	// colShift =
	// [2,2,1]
	cyclicShift(3, [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, []int{1, 2, 0}, []int{2, 2, 1})
}

func cyclicShift(n int, grid [][]int, rowShift []int, colShift []int) [][]int {
	for i, shift := range rowShift {
		cyclicShiftRow(n, grid, i, shift)
	}
	for i, shift := range colShift {
		cyclicShiftCol(n, grid, i, shift)
	}
	return grid
}

func cyclicShiftRow(n int, grid [][]int, idx int, shift int) [][]int {
	shift %= n
	grid[idx] = append(grid[idx][shift:], grid[idx][:shift]...)
	return grid
}

func cyclicShiftCol(n int, grid [][]int, idx int, shift int) [][]int {
	shift %= n
	tmp := make([]int, n)
	for i := 0; i < n; i++ {
		tmp[i] = grid[(i+shift)%n][idx]
	}
	for i := 0; i < n; i++ {
		grid[i][idx] = tmp[i]
	}
	return grid
}
