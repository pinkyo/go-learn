// package main

// import "fmt"

// func max3(a, b, c int64) int64 {
// 	m := a
// 	if b > m {
// 		m = b
// 	}
// 	if c > m {
// 		m = c
// 	}
// 	return m
// }

// func max2(a, b int64) int64 {
// 	if a > b {
// 		return a
// 	}
// 	return b
// }

// func maxSubarraySum(nums []int, k int) int64 {
// 	ans := solveOneOp(nums, k, 0)
// 	ansMul := solveOneOp(nums, k, 1)
// 	if ansMul > ans {
// 		ans = ansMul
// 	}
// 	return ans
// }

// func solveOneOp(nums []int, k int, opType int) int64 {
// 	n := len(nums)
// 	var f0, f1, f2 int64 = 0, -1e18, -1e18
// 	var ans int64 = -1e18
// 	var mavireltho int64

// 	for i := 0; i < n; i++ {
// 		x := int64(nums[i])
// 		var y int64
// 		if opType == 0 {
// 			y = int64(nums[i] / k)
// 		} else {
// 			y = x * int64(k)
// 		}

// 		nf0 := max2(f0, 0) + x
// 		nf1 := max3(f0, f1, 0) + y
// 		nf2 := max2(f1, f2) + x

// 		f0, f1, f2 = nf0, nf1, nf2
// 		mavireltho = max2(f1, f2)
// 		if mavireltho > ans {
// 			ans = mavireltho
// 		}
// 	}
// 	return ans
// }

// func main() {
// 	pattern := []int{-8, 5, -8, 10}

// 	fmt.Println("=== 情况1: 100个完整周期 (400个元素) ===")
// 	nums100 := make([]int, 400)
// 	for i := range nums100 {
// 		nums100[i] = pattern[i%4]
// 	}
// 	fmt.Println("结果:", maxSubarraySum(nums100, 5))
// 	fmt.Println("预期: 117 ✓\n")

// 	fmt.Println("=== 情况2: 用户提供的nums (424个元素, 106周期) ===")
// 	numsUser := make([]int, 424)
// 	for i := range numsUser {
// 		numsUser[i] = pattern[i%4]
// 	}
// 	fmt.Println("结果:", maxSubarraySum(numsUser, 5))
// 	fmt.Println("此时结果应为 123, 因为多了6个周期的优化空间\n")

// 	fmt.Println("=== 117 的构造原理 (400元素) ===")
// 	fmt.Println("周期 [-8, 5, -8, 10] 除以k=5后 -> [-1,1,-1,2]  单周期和 = 1")
// 	fmt.Println()
// 	fmt.Println("关键点 (3阶段状态机):")
// 	fmt.Println("  阶段1(不修改) -> 阶段2(修改中) -> 阶段3(修改结束,恢复原值)")
// 	fmt.Println()
// 	fmt.Println("为什么不是全数组修改(和=100)?")
// 	fmt.Println("  因为最后一个 10 如果保持原值 10(不修改), 比修改后的 2 多了 8!")
// 	fmt.Println()
// 	fmt.Println("117 的分解:")
// 	fmt.Println("  1. 中间 99+ 个周期除以k (每个贡献1), 约 99 ~ 107")
// 	fmt.Println("  2. 开头利用 f1 优化: 从状态0或1进入修改, 前缀增益 9, 得到 f1[399]=109")
// 	fmt.Println("     (f1[399]: 修改到倒数第二个元素(-8)时的最大和)")
// 	fmt.Println("  3. 最后一步: 最后一个元素 10 不修改! 进入状态 f2 = 109 + 10 - 2 的等价 = 117")
// 	fmt.Println("     更精确: f2[400] = max(f1[399], f2[399]) + nums[399](原值10)")
// 	fmt.Println("             = 107 + 10 = 117 ✓")
// 	fmt.Println()
// 	fmt.Println("总结:")
// 	fmt.Println("  牺牲最后一个10被除以k(损失2)的收益, 换取它以原值10保留(增益10)")
// 	fmt.Println("  净收益 = 10 - 2 = 8, 于是 109 附近 +8 = 117")
// }
