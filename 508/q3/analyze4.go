// package main

// import "fmt"

// func buildNums() []int {
// 	n := 424
// 	nums := make([]int, n)
// 	pattern := []int{-8, 5, -8, 10}
// 	for i := 0; i < n; i++ {
// 		nums[i] = pattern[i%4]
// 	}
// 	return nums
// }

// func max3(a, b, c int64) int64 {
// 	m := a
// 	if b > m { m = b }
// 	if c > m { m = c }
// 	return m
// }
// func max2(a, b int64) int64 { if a > b { return a }; return b }

// // 按题解: opType=0 除以k, opType=1 乘以k
// func solveOp(nums []int, k int, opType int) (int64, []int64, []int64, []int64) {
// 	n := len(nums)
// 	f0 := make([]int64, n+1)
// 	f1 := make([]int64, n+1)
// 	f2 := make([]int64, n+1)
// 	f0[0] = 0
// 	f1[0] = -1e18
// 	f2[0] = -1e18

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

// 		f0[i+1] = max2(f0[i], 0) + x
// 		f1[i+1] = max3(f0[i], f1[i], 0) + y
// 		f2[i+1] = max2(f1[i], f2[i]) + x

// 		mavireltho = max2(f1[i+1], f2[i+1])
// 		ans = max2(ans, mavireltho)
// 	}
// 	return ans, f0, f1, f2
// }

// func main() {
// 	nums := buildNums()
// 	k := 5
// 	n := len(nums)

// 	fmt.Println("=== 基础验证 ===")
// 	fmt.Println("nums[:8] =", nums[:8])
// 	fmt.Println("Go直接除法(就是题目要求的!):")
// 	fmt.Println("  -8/5 =", -8/k, "(ceil(-1.6)=-1 ✓)")
// 	fmt.Println("   5/5 =", 5/k)
// 	fmt.Println("  10/5 =", 10/k)
// 	fmt.Println("周期除以k: [-1,1,-1,2], 和=", -1+1-1+2)
// 	fmt.Println()

// 	ansDiv, f0d, f1d, f2d := solveOp(nums, k, 0)
// 	ansMul, _, _, _ := solveOp(nums, k, 1)
// 	fmt.Println("【除以k操作】最大结果 =", ansDiv)
// 	fmt.Println("【乘以k操作】最大结果 =", ansMul)
// 	fmt.Println("【最终答案(两者取大)】 =", max2(ansDiv, ansMul))
// 	fmt.Println()

// 	// -------- 深度分析为什么是117？--------
// 	fmt.Println("=== 深度分析 除以k 操作的DP值 ===")
// 	fmt.Println("查看f1和f2在关键位置的值:")

// 	// f1[4] = 处理完第1个周期后的状态1(正在修改中)
// 	fmt.Printf("i=3 (第一个周期末,10): f1=%d, f2=%d\n", f1d[4], f2d[4])
// 	fmt.Printf("i=7 (第二个周期末): f1=%d, f2=%d\n", f1d[8], f2d[8])
// 	fmt.Printf("i=11(第三个周期末): f1=%d, f2=%d\n", f1d[12], f2d[12])
// 	fmt.Printf("每4个位置，f1增加多少？%d, %d\n", f1d[8]-f1d[4], f1d[12]-f1d[8])

// 	// 打印整个数组末尾的f1值
// 	fmt.Printf("\n处理完全部 %d 个元素(106周期):\n", n)
// 	fmt.Printf("  f0[%d]=%d (从不修改的最大前缀)\n", n, f0d[n])
// 	fmt.Printf("  f1[%d]=%d (正在修改中的最大前缀)\n", n, f1d[n])
// 	fmt.Printf("  f2[%d]=%d (已修改完的最大前缀)\n", n, f2d[n])

// 	// 如果f1[n]=106，那117-106=11？
// 	// 让我们找最大的f1[i]和f2[i]在哪里
// 	maxF1, maxF1Idx := int64(-1e18), 0
// 	maxF2, maxF2Idx := int64(-1e18), 0
// 	for i := 1; i <= n; i++ {
// 		if f1d[i] > maxF1 { maxF1 = f1d[i]; maxF1Idx = i }
// 		if f2d[i] > maxF2 { maxF2 = f2d[i]; maxF2Idx = i }
// 	}
// 	fmt.Printf("\nmax f1 = %d at i=%d (元素%v)\n", maxF1, maxF1Idx,
// patternAt(maxF1Idx-1))
// 	fmt.Printf("max f2 = %d at i=%d (元素%v)\n", maxF2, maxF2Idx,
// patternAt(maxF2Idx-1))

// 	// 哦! f2可能比f1大! 因为f2在修改结束后，还能加未修改的正数!
// 	// 比如在修改后(状态2)，后面继续加原始值10（未被除以k变小！）

// 	// 让我们看: 假设在某个位置停止修改，后面的元素以原始值加入
// 	fmt.Println("\n=== 为什么f2更大? 例子 ===")
// 	fmt.Println("前m个元素全修改(除以k)，后面的元素保持原值:")

// 	// 找最优的切分点 m
// 	bestM, bestVal := 0, int64(-1e18)
// 	prefixMod := make([]int64, n+1)
// 	prefixOrig := make([]int64, n+1)
// 	for i := 0; i < n; i++ {
// 		prefixMod[i+1] = prefixMod[i] + int64(nums[i]/k)
// 		prefixOrig[i+1] = prefixOrig[i] + int64(nums[i])
// 	}
// 	suffixOrig := make([]int64, n+1) // suffixOrig[m] = sum(nums[m..n-1])
// 	maxSuffix := make([]int64, n+1) // suffix的max subarray ending at m
// 	for m := n-1; m >= 0; m-- {
// 		suffixOrig[m] = suffixOrig[m+1] + int64(nums[m])
// 	}
// 	// 不对，我们要: 对于固定m，[0..m)已修改, 从某个位置l到m-1是修改后，加上从m到r的原值
// 	// 其实f2就对应了: 最大和 = (修改前缀max) + (原后缀max)
// 	// 让我们遍历 m (修改结束的位置)
// 	for m := 0; m <= n; m++ {
// 		// 状态: 在m处结束修改（修改区结束于m-1），然后m开始是原值
// 		// f1[m] 是右端在m-1且正在修改中的最大值
// 		// 然后再加上 m..n-1 中的以m为起点的最大原值子数组
// 		if m == 0 { continue }
// 		base := f1d[m]

// 		// 求原值nums[m..n-1]中, 以m开头的Kadane前缀(只加正的贡献)
// 		bestAfter := int64(0)
// 		cur := int64(0)
// 		for j := m; j < n; j++ {
// 			cur += int64(nums[j])
// 			if cur > bestAfter { bestAfter = cur }
// 		}

// 		total := base + bestAfter
// 		if m == 100 || m == 104 || m == 108 || m == 420 {
// 			fmt.Printf("  m=%d (修改到%v): base=%d + bestAfter=%d = %d\n",
// m, patternAt(m-1), base, bestAfter, total)
// 		}

// 		if total > bestVal { bestVal = total; bestM = m }
// 	}
// 	fmt.Printf("\n最优切分: m=%d (%v处停止修改), 值=%d\n",
// bestM, patternAt(bestM-1), bestVal)

// 	// 让我们看f2[n]和这个的关系
// 	fmt.Println("\n再来理解 f2 公式: f2[i+1] = max(f1[i], f2[i]) + x")
// 	fmt.Println("意思是: 到i为止，之前已经修改完了，现在加原值x")
// 	fmt.Println("所以 f2[n] =", f2d[n], "就是这样的情况")

// 	// 再验证: 是不是 某段除以k + 某段原始10 ?
// 	fmt.Println("\n=== 构造117的具体方案 ===")
// 	// 如果106个周期全除以k, f1[424] = 106
// 	// 然后后面还有什么元素? 没有了,数组结束.
// 	// 那前面呢?
// 	// 如果我们不从0开始修改, 前面保留一个原始的10?
// 	// 让我们看第一个10的位置: index=3
// 	fmt.Println("如果第一个元素不修改, 而是从某个位置才开始修改:")
// 	// 比如位置3 (第一个10) 不修改(保持10), 然后后面全修改
// 	// index=3原值10, index4..423除以k
// 	// 修改部分: index4..423 = 420个元素 = 105个完整周期
// 	// 每个修改周期和1, 105个和105. 加上开头的10: 10+105 = 115?
// 	// 但还要考虑 index4前的 -8?
// 	fmt.Println("  保留 index=3 (第一个10,原值10), index4开始到末尾除以k")
// 	val1 := int64(10)
// 	for i := 4; i < n; i++ { val1 += int64(nums[i] / k) }
// 	fmt.Println("  子数组从index=3到末尾: 和 =", val1)
// 	// 不对，子数组从index=2 (-8)开始...让我们直接看f2的构造

// 	fmt.Println("\n  让我们看: 保留最后几个10不被除,它们以原值10贡献,比除以k后的2多8!")
// 	fmt.Println("  每个保留的10多+8. 106 + 11? 不对, 11不是8倍数")

// 	// 直接看f2数组中最大值处的构造
// 	fmt.Println("\n  max f2 是:", maxF2, "在位置", maxF2Idx)
// 	fmt.Println("  我们回溯一下: f2是怎么到这个值的?")
// 	i := maxF2Idx
// 	for i > 0 && maxF2Idx - i < 20 {
// 		fmt.Printf("    i=%d (%v): f0=%d f1=%d f2=%d\n",
// i, patternAt(i-1), f0d[i], f1d[i], f2d[i])
// 		i--
// 	}

// 	fmt.Println("\n  从数组开头看几个:")
// 	for i := 1; i <= 16; i++ {
// 		fmt.Printf("    i=%d (%v): f0=%d f1=%d f2=%d\n",
// i, patternAt(i-1), f0d[i], f1d[i], f2d[i])
// 	}
// }

// func patternAt(idx int) string {
// 	if idx < 0 { return "none" }
// 	p := []string{"-8","5","-8","10"}
// 	return p[idx%4] + fmt.Sprintf("(#%d)", idx%4)
// }
