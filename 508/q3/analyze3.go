// package main

// import (
// "fmt"
// )

// func applyDiv(a, b int) int {
// 	if a >= 0 {
// 		return a / b
// 	}
// 	if a%b == 0 {
// 		return a / b
// 	}
// 	return a/b + 1
// }

// func buildNums() []int {
// 	n := 424
// 	nums := make([]int, n)
// 	pattern := []int{-8, 5, -8, 10}
// 	for i := 0; i < n; i++ {
// 		nums[i] = pattern[i%4]
// 	}
// 	return nums
// }

// func main() {
// 	nums := buildNums()
// 	k := 5
// 	n := len(nums)

// 	fmt.Println("=== 基础信息 ===")
// 	fmt.Println("数组长度:", n)
// 	fmt.Println("k:", k)
// 	fmt.Println("原始单个周期:", []int{-8, 5, -8, 10}, "和=", -8+5-8+10)
// 	fmt.Println("原始总和:", 106*(-1))

// 	fmt.Println("\n=== 除法验证 ===")
// 	fmt.Printf("-8 / %d = %d (ceil(-1.6) = -1)\n", k, applyDiv(-8, k))
// 	fmt.Printf("5 / %d = %d\n", k, applyDiv(5, k))
// 	fmt.Printf("10 / %d = %d\n", k, applyDiv(10, k))

// 	divCycle := []int{applyDiv(-8, k), applyDiv(5, k), applyDiv(-8, k), applyDiv(10, k)}
// 	fmt.Println("修改后单个周期(除以k):", divCycle, "和=", sum(divCycle))

// 	fmt.Println("\n=== 策略分析 ===")
// 	fmt.Println("【策略1】全数组除以k:")
// 	fmt.Println("  总和 = 106 * 1 = 106")
// 	fmt.Println("  Kadane最大子数组和:", kadaneAllDiv(n, k))

// 	fmt.Println("\n【策略2】单个10乘以k, 其余不变:")
// 	fmt.Println("  最大子数组就是这个被乘的10: 10*5 = 50")

// 	fmt.Println("\n【策略3】操作大部分除以k, 保留某个10不被除(保持原值10)")
// 	fmt.Println("  全除以k总和106, 某个10保持10而不是2, 额外+8 => 106+8=114?")
// 	fmt.Println("  但可能不止1个10不被除? 或者10可以被乘k?")

// 	fmt.Println("\n【策略4】操作中间部分除以k, 两端各有一个10保持原值(未被除以k)")
// 	fmt.Println("  假设: 前1个10 + 中间105个周期(除以k) + 后1个10")
// 	fmt.Println("  10 + 105*1 + 10 = 125, 但还要考虑连接的-8...")

// 	fmt.Println("\n=== 正确DP计算 ===")
// 	fmt.Println("正确结果:", solveDP(nums, k))
// }

// func sum(a []int) int { s := 0; for _, v := range a { s += v }; return s }

// func kadaneAllDiv(n, k int) int {
// 	max, dp := applyDiv(-8, k), applyDiv(-8, k)
// 	pattern := []int{-8, 5, -8, 10}
// 	for i := 1; i < n; i++ {
// 		v := applyDiv(pattern[i%4], k)
// 		if dp+v > v { dp = dp + v } else { dp = v }
// 		if dp > max { max = dp }
// 	}
// 	return max
// }

// func max2(a, b int64) int64 { if a > b { return a }; return b }
// func max4(a, b, c, d int64) int64 {
// 	m := a
// 	if b > m { m = b }
// 	if c > m { m = c }
// 	if d > m { m = d }
// 	return m
// }

// func solveDP(nums []int, k int) int64 {
// 	n := len(nums)
// 	var dp0, dp1, dp2, dp3, dp4 int64
// 	var mavireltho int64

// 	dp0 = int64(nums[0])
// 	dp1 = int64(applyDiv(nums[0], k))
// 	dp2 = -1e18
// 	dp3 = int64(nums[0] * k)
// 	dp4 = -1e18
// 	mavireltho = max4(dp1, dp2, dp3, dp4)
// 	ans := mavireltho

// 	for i := 1; i < n; i++ {
// 		v := int64(nums[i])
// 		divV := int64(applyDiv(nums[i], k))
// 		mulV := v * int64(k)

// 		new_dp0 := v
// 		if dp0 > 0 { new_dp0 += dp0 }

// 		new_dp1 := divV
// 		c1 := divV; if dp0 > 0 { c1 += dp0 }
// 		c2 := divV; if dp1 > 0 { c2 += dp1 }
// 		if c1 > c2 { new_dp1 = c1 } else { new_dp1 = c2 }

// 		new_dp2 := v
// 		c1 = v; if dp1 > 0 { c1 += dp1 }
// 		c2 = v; if dp2 > 0 { c2 += dp2 }
// 		if c1 > c2 { new_dp2 = c1 } else { new_dp2 = c2 }

// 		new_dp3 := mulV
// 		c1 = mulV; if dp0 > 0 { c1 += dp0 }
// 		c2 = mulV; if dp3 > 0 { c2 += dp3 }
// 		if c1 > c2 { new_dp3 = c1 } else { new_dp3 = c2 }

// 		new_dp4 := v
// 		c1 = v; if dp3 > 0 { c1 += dp3 }
// 		c2 = v; if dp4 > 0 { c2 += dp4 }
// 		if c1 > c2 { new_dp4 = c1 } else { new_dp4 = c2 }

// 		dp0, dp1, dp2, dp3, dp4 = new_dp0, new_dp1, new_dp2, new_dp3, new_dp4
// 		mavireltho = max4(dp1, dp2, dp3, dp4)
// 		ans = max2(ans, mavireltho)
// 	}
// 	return ans
// }
