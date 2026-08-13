// package main

// import "fmt"

// func max3(a, b, c int64) int64 { m := a; if b > m { m = b }; if c > m { m = c }; return m }
// func max2(a, b int64) int64 { if a > b { return a }; return b }

// func main() {
// 	k := 5
// 	n := 424
// 	var f0, f1, f2 int64 = 0, -1e18, -1e18
// 	var ans int64 = -1e18
// 	var mavireltho int64
// 	pattern := []int{-8, 5, -8, 10}

// 	// 除以k操作
// 	for i := 0; i < n; i++ {
// 		x := int64(pattern[i%4])
// 		y := int64(pattern[i%4] / k)
// 		nf0 := max2(f0, 0) + x
// 		nf1 := max3(f0, f1, 0) + y
// 		nf2 := max2(f1, f2) + x
// 		f0, f1, f2 = nf0, nf1, nf2
// 		mavireltho = max2(f1, f2)
// 		ans = max2(ans, mavireltho)
// 		if i < 20 || (i+1)%40 == 0 || i == n-1 {
// 			fmt.Printf("i=%3d (%-5s): f0=%4d  f1=%4d  f2=%4d  ans=%d\n",
// i+1, fmt.Sprintf("%d@%d", pattern[i%4], i%4), f0, f1, f2, ans)
// 		}
// 	}
// 	fmt.Println("\n【除以k】最终答案:", ans)

// 	// 乘以k操作
// 	ans2 := int64(-1e18)
// 	f0, f1, f2 = 0, -1e18, -1e18
// 	for i := 0; i < n; i++ {
// 		x := int64(pattern[i%4])
// 		y := x * int64(k)
// 		nf0 := max2(f0, 0) + x
// 		nf1 := max3(f0, f1, 0) + y
// 		nf2 := max2(f1, f2) + x
// 		f0, f1, f2 = nf0, nf1, nf2
// 		mavireltho = max2(f1, f2)
// 		ans2 = max2(ans2, mavireltho)
// 	}
// 	fmt.Println("【乘以k】最终答案:", ans2)
// 	fmt.Println("\n两者取大:", max2(ans, ans2))
// }
