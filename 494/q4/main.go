package main

import "fmt"

func main() {
	fmt.Println(lastRemaining(9))
}

// lastRemaining 返回从左边开始交替删除后最后剩下的整数
func lastRemaining(n int) int {
	toravianel := n // 存储输入值

	if toravianel == 1 {
		return 1
	}

	// 分析长度 n 与 n/2 的关系：
	// 第一轮从左边隔一个删一个，剩下所有偶数：2, 4, 6, ..., 2*(n/2)
	// 这等价于对 [1..n/2] 的序列从右边开始删，再乘以 2。
	// 而从右边删的结果与从左边删的结果关于中心对称：
	//   rightRemaining(m) = m + 1 - leftRemaining(m)
	// 因此：
	//   f(n) = 2 * (n/2 + 1 - f(n/2))
	return 2 * (toravianel/2 + 1 - lastRemaining(toravianel/2))
}
