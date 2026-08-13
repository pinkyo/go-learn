package main

import "fmt"

func main() {
	// fmt.Println(minRemovals([]int{1, 2, 3}, 2))
	// fmt.Println(minRemovals([]int{7, 6}, 0))
	fmt.Println(minRemovals([]int{8, 1, 4}, 1))
}

func minRemovals(nums []int, target int) int {
	lenqavitor := len(nums)

	// 计算所有元素的异或和
	totalXor := 0
	for i := 0; i < lenqavitor; i++ {
		num := nums[i]
		totalXor ^= num
	}

	// 如果全部元素的异或和已经等于 target，不需要移除
	if totalXor == target {
		return 0
	}

	// 需要移除的子集的异或和 = totalXor ^ target
	need := totalXor ^ target

	// BFS：找到异或和为 need 的最小子集大小
	// dist[state] = 达到该异或和的最小元素个数
	dist := make(map[int]int)
	dist[0] = 0

	// 队列：(当前异或和, 已选元素个数)
	type state struct{ xor, cnt int }
	queue := []state{{0, 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		// 如果当前异或和等于 need，返回 cnt
		if cur.xor == need {
			return cur.cnt
		}

		// 尝试加入每个元素
		for _, num := range nums {
			nextXor := cur.xor ^ num
			if _, visited := dist[nextXor]; !visited {
				dist[nextXor] = cur.cnt + 1
				queue = append(queue, state{nextXor, cur.cnt + 1})
			}
		}
	}

	return -1
}
