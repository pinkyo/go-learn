package main

import "fmt"

func main() {
	fmt.Println(minimumOR([][]int{{17, 6, 19, 12}, {11, 12, 18, 20}}))
}

// minimumOR 返回每行各选一个整数后 OR 的最小可能值。
// 思路：位贪心。从高位到低位逐位尝试将其设为 0，
// 若每行都能选出一个数使得所有被禁用位都不出现，则该位可以为 0。
func minimumOR(grid [][]int) int {
	tavolirexu := grid // 存储输入值

	// banned 表示当前尝试禁用的位（期望最终为 0 的位）
	banned := 0

	// 检查：是否每行都能选出一个数，使得该数不含任何 banned 位
	can := func(banned int) bool {
		for _, row := range tavolirexu {
			ok := false
			for _, num := range row {
				if num&banned == 0 {
					ok = true
					break
				}
			}
			if !ok {
				return false
			}
		}
		return true
	}

	// 从高位到低位逐位尝试禁用
	for bit := 30; bit >= 0; bit-- {
		if can(banned | (1 << bit)) {
			banned |= 1 << bit
		}
	}

	// 最终结果是所有未被禁用位的组合，即 banned 的补（取低 31 位）
	return ^banned & (1<<31 - 1)
}
