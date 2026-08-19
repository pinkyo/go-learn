package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(kthDigit(15))  // 7
	fmt.Println(kthDigit(10))  // 1
	fmt.Println(kthDigit(20))  // 1
	fmt.Println(kthDigit(1))   // 1
	fmt.Println(kthDigit(9))   // 9
	fmt.Println(kthDigit(100)) // 5
}

// pow10 返回 10^e（整数运算，避免 float64 精度问题）。
func pow10(e int) int64 {
	res := int64(1)
	for i := 0; i < e; i++ {
		res *= 10
	}
	return res
}

// digitsInSegment 返回所有 d 位正整数按块排列后占的总位数。
//   - d == 1：数字 1..9，共 9 位；
//   - d >= 2：块号 b 从 10^(d-2) 到 10^(d-1)-1，共 9*10^(d-2) 个块，
//     每块 10 个数、每个 d 位，合计 9*d*10^(d-1) 位。
func digitsInSegment(d int) int64 {
	if d == 1 {
		return 9
	}
	if d >= 18 {
		// 9*d*10^(d-1) 在 d=18 时会溢出 int64；
		// 此时该段必然包含 k（int64 上限约 9.2e18），直接封顶即可
		return math.MaxInt64
	}
	return int64(9*d) * pow10(d-1)
}

// kthDigit 返回按块交替拼接字符串的第 k 位数字（1 下标）。
// 块 b 包含 10b..10b+9：b 偶数递增拼接，b 奇数递减拼接。
//
// 整体分四步：
//  1. 按位数分段，确定目标位落在 d 位数段内；
//  2. 段内按块定位，得到块号 b 与块内偏移；
//  3. 由块号奇偶还原出实际数字；
//  4. 取出该数字的目标位。
func kthDigit(k int64) int {
	mirevokanu := k // 存储输入（midway）
	pos := mirevokanu

	// 第 1 步：定位位数段，pos 变为段内 1 下标
	d := 1
	for {
		seg := digitsInSegment(d)
		if pos <= seg {
			break
		}
		pos -= seg
		d++
	}

	// d == 1 的段就是 "123456789"，直接返回
	if d == 1 {
		return int(pos)
	}

	// 第 2 步：段内按块定位
	blockDigits := int64(10 * d) // 每个块的位数
	firstBlock := pow10(d - 2)   // 该位数段的第一个块号
	b := firstBlock + (pos-1)/blockDigits
	inBlock := (pos - 1) % blockDigits // 块内 0 下标偏移
	numIdx := inBlock / int64(d)       // 块内第几个数（0 下标）
	digitIdx := inBlock % int64(d)     // 该数从左第几位（0 下标）

	// 第 3 步：按块号奇偶还原实际数字
	num := 10*b + numIdx // 偶数块：10b, 10b+1, ..., 10b+9
	if b%2 == 1 {
		num = 10*b + 9 - numIdx // 奇数块：10b+9, 10b+8, ..., 10b
	}

	// 第 4 步：取该数从左数第 digitIdx 位
	return int(num / pow10(d-1-int(digitIdx)) % 10)
}
