package main

import "fmt"

/*
Go 语言基础教程 - 第一个 Go 程序
1. package main 定义包名，package main 表示一个可独立执行的程序。
2. import "fmt" 导入标准库中的 fmt 包，该包用于格式化 I/O。
3. func main() 是程序的入口函数。
4. fmt.Println() 用于在控制台输出文本并换行。
*/

func main() {
    // 输出 Hello, World!
    fmt.Println("Hello, Go Learning!")

    // 基础变量声明与使用
    var message string = "欢迎来到 Go 语言学习教程！"
    fmt.Println(message)

    // 简短变量声明
    x := 10
    y := 20
    sum := x + y
    fmt.Printf("%d + %d = %d\n", x, y, sum)
}
