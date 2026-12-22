package main

import "strings"

// 万以内的单位（下标即 10 的幂次对应的位）
var cnSmallUnits = []string{"", "十", "百", "千"}

// 每 4 位一节的单位
var cnBigUnits = []string{"", "万", "亿", "万亿", "亿亿"}

// numToChinese 把阿拉伯数字转换成中文汉字读法。
//
// 支持任意 int64，例如：
//
//	0        -> 零
//	15       -> 一十五
//	105      -> 一百零五
//	10010    -> 一万零一十
//	100000001 -> 一亿零一
//	-42      -> 负四十二
func numToChinese(n int64) string {
	if n == 0 {
		return "零"
	}
	if n < 0 {
		// 用无符号数取绝对值，避免 math.MinInt64 溢出
		return "负" + numToChineseUint(uint64(-(n+1))+1)
	}
	return numToChineseUint(uint64(n))
}

func numToChineseUint(n uint64) string {
	// 按 4 位一节拆分，sections[0] 是最低位
	var sections []uint64
	for n > 0 {
		sections = append(sections, n%10000)
		n /= 10000
	}

	var b strings.Builder
	needZero := false
	for i := len(sections) - 1; i >= 0; i-- {
		sec := sections[i]
		if sec == 0 {
			if b.Len() > 0 {
				needZero = true
			}
			continue
		}
		// 高位已有内容时，低位不足千（或中间隔着 0）需要补"零"
		if b.Len() > 0 && (needZero || sec < 1000) {
			b.WriteString("零")
		}
		needZero = false
		b.WriteString(sectionToChinese(sec))
		b.WriteString(cnBigUnits[i])
	}
	return b.String()
}

// sectionToChinese 转换 1~9999 的一节，不输出前导零和末尾零。
func sectionToChinese(n uint64) string {
	var b strings.Builder
	zero := false
	for i := 3; i >= 0; i-- {
		d := n / pow10(i) % 10
		if d == 0 {
			if b.Len() > 0 {
				zero = true
			}
			continue
		}
		if zero {
			b.WriteString("零")
			zero = false
		}
		b.WriteString(cnDigits[d])
		b.WriteString(cnSmallUnits[i])
	}
	return b.String()
}

func pow10(i int) uint64 {
	p := uint64(1)
	for ; i > 0; i-- {
		p *= 10
	}
	return p
}
