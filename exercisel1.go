package main

import "fmt"

func main() {
	// TODO: 声明你的个人信息变量
	// 姓名、年龄、身高、是否是学生、工作经验年数
	var (
		name           string  = "Neal"
		age            int     = 30
		height         float64 = 175.5
		isStudent      bool    = false
		workExperience int     = 5
	)
	// TODO: 使用 Printf 格式化输出
	// 格式：我叫XXX，今年XX岁，身高XX. Xcm，有X年开发经验。
	fmt.Printf("我叫%s，今年%d岁，身高%.1fcm，是否是学生：%t，有%d年开发经验\n", name, age, height, isStudent, workExperience)

	// TODO: 声明一个摄氏温度变量（如东京今天的温度）
	celsius := 5.0
	// TODO: 转换为华氏温度（公式:  F = C * 9/5 + 32）
	temperature := celsius*9/5 + 32
	// TODO: 输出结果，保留2位小数
	fmt.Printf("东京今天的温度是%.2f华氏度\n", temperature)

	// TODO: 使用 iota 定义一周的枚举
	const (
		Monday = iota // 6
		Tuesday
		Wednesday
		Thursday
		Friday
		Saturday
		Sunday
	)

	// TODO: 定义一个变量表示今天是周几，并输出
	today := Wednesday
	fmt.Printf("今天是星期%d\n", today)

	// TODO: 声明一个日文字符串和一个英文字符串
	japanese := "こんにちは"
	english := "Hello"

	// TODO: 输出它们的字节长度
	fmt.Printf("japanese的字节长度是%d\n", len(japanese))
	fmt.Printf("english的字节长度是%d\n", len(english))
	// TODO: 遍历并输出每个字符
	for i, ch := range japanese {
		fmt.Printf("japanese的第%d个字符是%c\n", i, ch)
	}
	for i,ch := range english{
		fmt.Printf("english的第%d个字符是%c\n", i, ch)
	}
}
