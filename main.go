package main

import (
    "fmt"
    "strconv"
)

func main() {
	var name string = "Neal"
	name2 := "Neal"
	var age int = 30
	var isStudent bool = false
	fmt.Printf("Name1: %s, Name2: %s, Age: %d, Is Student: %t\n", name, name2, age, isStudent)
	var (
		name3      string = "Neal"
		age2       int    = 30
		isEmployed bool   = true
	)
	fmt.Printf("Name: %s, Age: %d, Is Employed: %t\n", name3, age2, isEmployed)
	var i int     // 0
	var f float64 // 0.0
	var b bool    // false
	var s string  // ""（空字符串，不是 nil）
	fmt.Printf("int: %d\n", i)
	fmt.Printf("float64: %f\n", f)
	fmt.Printf("bool: %t\n", b)
	fmt.Printf("string: %q\n", s)
	const Pi = 3.14
	const userName = "Neal"
	const (
		StatusActive   = 1
		StatusInactive = 0
	)
	const (
		Monday    = iota // 0
		Tuesday          // 1
		Wednesday        // 2
		Thursday         // 3
		Friday           // 4
		Saturday         // 5
		Sunday           // 6
	)

	fmt.Println(Monday, Tuesday, Sunday) // 0 1 6
	// int 和 uint（大小取决于平台，通常是 64 位）
	var iNumber int = 100
	var uiNumber uint = 200
	fmt.Println(iNumber, uiNumber)
	// byte = uint8（常用于处理 ASCII）
	// rune = int32（常用于处理 Unicode 字符

	var c64 complex64 = 1 + 2i
	var c128 complex128 = 2 + 3i

	fmt.Println(c64, c128)
	fmt.Println(real(c128), imag(c128)) // 实部和虚部

	// 双引号字符串（可以包含转义字符）
    str1 := "Hello\nWorld"
    
    // 反引号字符串（原始字符串，不转义）
    str2 := `Hello\nWorld`
    // 字符串是不可变的（类似 Java String）
    // str1[0] = 'h'  // ❌ 编译错误
    fmt.Println(str1)
    fmt.Println(str2)

	 // 字符串拼接
    greeting := "Hello" + " " + "World"
    fmt.Println(greeting)
    
    // 字符串长度
    fmt.Println(len(greeting))  // 11（字节数，不是字符数）
    
    // 访问单个字节
    fmt.Println(greeting[0])    // 72 (ASCII 'H')
    
    // 字符串切片
    fmt.Println(greeting[0:5])  // "Hello"
    fmt.Println(greeting[6:])   // "World"

	 // ❌ 错误示例
    // var x int = 10
    // var y float64 = x  // 编译错误
    
    // ✅ 正确写法
    var x int = 10
    var y float64 = float64(x)
    fmt.Println(y)

	// 整数转字符串
    num := 123
    str := strconv.Itoa(num)
    fmt.Printf("%T:  %s\n", str, str)  // string: 123
    
    // 字符串转整数
    str3 := "456"
    num2, err := strconv.Atoi(str3)
    if err != nil {
        fmt.Println("转换失败:", err)
    } else {
        fmt.Printf("%T: %d\n", num2, num2)  // int: 456
    }
    
    // 其他转换
    g, _ := strconv.ParseFloat("3.14", 64)
    h, _ := strconv.ParseBool("true")
    
    fmt. Println(g, h)
}
