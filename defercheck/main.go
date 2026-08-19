package main

import "fmt"

// 被测写法：直接 defer recover()
func directDeferRecover() {
	defer recover() // 不会立刻执行，函数退出时才执行——这点没问题
	panic("boom")
}

func main() {
	// 对照组：标准写法
	func() {
		defer func() {
			if e := recover(); e != nil {
				fmt.Printf("standard: caught %v\n", e)
			}
		}()
		panic("standard-boom")
	}()
	fmt.Println("standard ok")

	// 实验组：defer recover()，用外层 recover 检测 panic 是否被拦住
	func() {
		defer func() {
			if e := recover(); e != nil {
				fmt.Printf("direct defer recover(): panic 逃逸了（没拦住）: %v\n", e)
			}
		}()
		directDeferRecover()
		fmt.Println("direct defer recover(): panic 被拦住了")
	}()

	fmt.Println("main done")
}
