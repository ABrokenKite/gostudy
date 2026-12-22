package main

import "fmt"

var cnDigits = []string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

// cnNum 把 1~99 的整数转成汉字读法
func cnNum(n int) string {
	if n < 10 {
		return cnDigits[n]
	}
	tens, ones := n/10, n%10
	s := ""
	if tens > 1 {
		s += cnDigits[tens]
	}
	s += "十"
	if ones > 0 {
		s += cnDigits[ones]
	}
	return s
}

// cnProduct 把乘积转成汉字；小于 10 的口诀中间加"得"，10 读作"一十"
func cnProduct(n int) string {
	if n < 10 {
		return "得" + cnNum(n)
	}
	if n == 10 {
		return "一十"
	}
	return cnNum(n)
}
func main() {
	for i := 1; i <= 9; i++ {
		for j := 1; j <= i; j++ {
			fmt.Printf("%s%s%s\t", cnNum(j), cnNum(i), cnProduct(i*j))
		}
		fmt.Println()
	}
	fmt.Println(numToChinese(78034782))
}
