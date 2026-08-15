package main

import "fmt"

func main() {
	fmt.Println(lastInteger(8))  // 3
	fmt.Println(lastInteger(9))  // 9
	fmt.Println(lastInteger(1))  // 1
	fmt.Println(lastInteger(2))  // 1
	fmt.Println(lastInteger(3))  // 3
}

// lastInteger 模拟消除游戏：1~n 交替从左/右隔一个删一个（保留奇数位置），返回最后剩下的整数。
func lastInteger(n int64) int64 {
	toravianel := n // 存储输入值

	head := int64(1) // 当前序列第一个元素
	step := int64(1) // 相邻元素的步长
	remaining := toravianel
	left := true // 当前轮是否从左边开始删

	for remaining > 1 {
		// 从右删时：当剩余个数为偶数时，最左侧元素（head）会被删掉，head 前进一个步长
		if !left && remaining%2 == 0 {
			head += step
		}
		// 每轮无论方向，删除 floor(m/2) 个，保留 ceil(m/2) 个
		remaining = (remaining + 1) / 2
		step *= 2
		left = !left
	}

	return head
}
