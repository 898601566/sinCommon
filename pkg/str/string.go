// Package common 提供通用工具函数
// 本文件包含字符串处理相关函数：
// - 路径和URL处理
// - 字符串分割和拼接
// - 字符串长度和截取（支持中文）
// - 字符串判断和比较
// - 字符串默认值处理
// - 字符串填充和居中
// - 字符串大小写转换
// - 字符串清理和替换
// - 字符串统计和反转
package str

import (
	"bytes"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ==================== 路径和URL处理 ====================

// PathToList 根据"/"把路径范式分隔成节点切片
// 遇到"*"开头的节点时停止解析
func PathToList(pathPattern string) []string {
	vs := strings.Split(pathPattern, "/")
	pathParts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			pathParts = append(pathParts, item)
			// 遇到前置*号结束
			if strings.HasPrefix(item, "*") {
				break
			}
		}
	}
	return pathParts
}

// ExtractPath 从URL中提取路径部分
// 自动处理URL编码，返回解码后的路径
func ExtractPath(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	decodedPath, err := url.PathUnescape(parsed.Path)
	if err != nil {
		return parsed.Path
	}
	decodedPath = strings.Trim(decodedPath, "/")
	return decodedPath
}

// GetPort 获取完整地址(域名:端口)中的端口部分
// 支持IPv6地址和多个冒号的情况
func GetPort(addr string) string {
	return GetSplitLast(addr, ":")
}

// ==================== 字符串分割和拼接 ====================

// GetPlaceholder 生成包含num个?的字符串，字符串间用sep隔开
// 例如：GetPlaceholder(3, ",") 返回 "?,?,?"
func GetPlaceholder(num int, sep string) string {
	if num <= 0 {
		return ""
	}
	placeholders := make([]string, num)
	for i := 0; i < num; i++ {
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, sep)
}

// GetSplitFirst 根据sep拆分字符串s为切片，返回切片中第一个
// 如果分隔符不存在，返回原字符串
func GetSplitFirst(s, sep string) string {
	if idx := strings.Index(s, sep); idx != -1 {
		return s[:idx]
	}
	return s
}

// GetSplitLast 根据sep拆分字符串s为切片，返回切片中最后一个
// 如果分隔符不存在，返回原字符串
func GetSplitLast(s, sep string) string {
	if idx := strings.LastIndex(s, sep); idx != -1 {
		return s[idx+len(sep):]
	}
	return s
}

// Connect 使用strings.Builder拼接字符串，性能优于+操作符
// 支持可变参数，可以传入任意多个字符串
func Connect(stringList ...string) string {
	if len(stringList) == 0 {
		return ""
	}
	builder := &strings.Builder{}
	builder.Grow(sumLengths(stringList)) // 预分配容量，提高性能
	for _, v := range stringList {
		builder.WriteString(v)
	}
	return builder.String()
}

// sumLengths 计算字符串切片中所有字符串的总长度（用于预分配）
func sumLengths(strs []string) int {
	total := 0
	for _, s := range strs {
		total += len(s)
	}
	return total
}

// ToListMap 将格式化的字符串解析为map
// 输入格式: "key1: value1 key2: value2"
// 输出: map[key1]value1, map[key2]value2
func ToListMap(input, listSep, mapSep string) map[string]string {
	// 替换换行符和多余的空格
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\t", "")
	input = strings.TrimSpace(input)

	// 按照空格拆分字符串
	parts := strings.Fields(input)

	// 创建一个 map 来存储字典
	dict := make(map[string]string)
	// 临时变量用于存储键和值
	var key, value string
	for _, part := range parts {
		if strings.HasSuffix(part, ":") {
			// 第一个键
			if key != "" {
				dict[key] = key
			}
			// 如果部分以 ":" 结尾，说明是键
			key = strings.TrimSuffix(part, ":")
		} else if key != "" {
			// 如果键不为空，说明当前部分是值
			if value != "" {
				value += " " + part
			} else {
				value = part
			}
			// 存储键值对
			dict[key] = value
			key = ""
			value = ""
		}
	}
	return dict
}

// ==================== 字符串长度和截取 ====================

// GetStringLength 返回字符串的字符个数（支持中文）
// 使用rune计算，正确处理多字节字符
func GetStringLength(s string) int {
	return len([]rune(s))
}

// FirstNChars 获取前N个字符（安全截断，支持中文）
// 如果字符串长度小于n，返回原字符串
func FirstNChars(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}

// LastNChars 获取后N个字符（安全截断，支持中文）
// 如果字符串长度小于n，返回原字符串
func LastNChars(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[len(runes)-n:])
}

// Substr 截取字符串（支持中文，从start开始截取length个字符）
// start: 起始位置（支持负数，从末尾开始）
// length: 截取长度
func Substr(s string, start, length int) string {
	runes := []rune(s)
	runeLen := len(runes)

	// 处理负数起始位置
	if start < 0 {
		start = runeLen + start
		if start < 0 {
			start = 0
		}
	}

	// 边界检查
	if start >= runeLen {
		return ""
	}
	if start < 0 {
		start = 0
	}

	end := start + length
	if end > runeLen {
		end = runeLen
	}
	if end <= start {
		return ""
	}

	return string(runes[start:end])
}

// SubstrBetween 截取两个字符串之间的内容
// 返回从startStr之后到endStr之前的内容
func SubstrBetween(s, startStr, endStr string) string {
	startIdx := strings.Index(s, startStr)
	if startIdx == -1 {
		return ""
	}
	startIdx += len(startStr)

	endIdx := strings.Index(s[startIdx:], endStr)
	if endIdx == -1 {
		return ""
	}

	return s[startIdx : startIdx+endIdx]
}

// GetNumDirection 精简方向，返回格式如"3东"（表示3个字符，第一个字符是东）
func GetNumDirection(s string) string {
	return fmt.Sprintf("%d%s", GetStringLength(s), FirstNChars(s, 1))
}

// ==================== 字符串判断 ====================

// IsBlank 检测是否为空字符串，只包含空格也视为空字符串
func IsBlank(str string) bool {
	if str == "" {
		return true
	}
	return len(strings.TrimSpace(str)) == 0
}

// IsNotBlank 检测是否为非空字符串
func IsNotBlank(str string) bool {
	return !IsBlank(str)
}

// IsAnyBlank 检测字符串切片中是否有空字符串
// 只要有一个为空就返回true
func IsAnyBlank(strs ...string) bool {
	for _, str := range strs {
		if IsBlank(str) {
			return true
		}
	}
	return false
}

// IsAllBlank 检测字符串切片中是否全部为空字符串
// 全部为空才返回true
func IsAllBlank(strs ...string) bool {
	for _, str := range strs {
		if IsNotBlank(str) {
			return false
		}
	}
	return true
}

// IsEmpty 检测字符串是否为空（不忽略空格）
func IsEmpty(str string) bool {
	return len(str) == 0
}

// IsNotEmpty 检测字符串是否非空（不忽略空格）
func IsNotEmpty(str string) bool {
	return !IsEmpty(str)
}

// EqualsIgnoreCase 判断字符串是否相同（忽略大小写）
func EqualsIgnoreCase(a, b string) bool {
	return a == b || strings.EqualFold(a, b)
}

// StartsWithIgnoreCase 判断字符串是否以指定前缀开头（忽略大小写）
func StartsWithIgnoreCase(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// EndsWithIgnoreCase 判断字符串是否以指定后缀结尾（忽略大小写）
func EndsWithIgnoreCase(s, suffix string) bool {
	return len(s) >= len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix)
}

// ContainsIgnoreCase 判断字符串是否包含子串（忽略大小写）
func ContainsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// ==================== 字符串默认值 ====================

// DefaultIfBlank 如果字符串为空，返回默认字符串
func DefaultIfBlank(str, def string) string {
	if IsBlank(str) {
		return def
	}
	return str
}

// DefaultIfEmpty 如果字符串为空（不包括空格），返回默认字符串
func DefaultIfEmpty(str, def string) string {
	if IsEmpty(str) {
		return def
	}
	return str
}

// ==================== 字符串填充 ====================

// LeftPad 字符串左填充
// 如果字符串长度小于length，在左侧使用padStr填充
func LeftPad(str string, length int, padStr string) string {
	strLen := len(str)
	if length <= strLen {
		return str
	}
	lenDiff := length - strLen
	if len(padStr) == 0 {
		return str
	}
	times := (lenDiff + len(padStr) - 1) / len(padStr)
	return strings.Repeat(padStr, times)[:lenDiff] + str
}

// RightPad 字符串右填充
// 如果字符串长度小于length，在右侧使用padStr填充
func RightPad(str string, length int, padStr string) string {
	strLen := len(str)
	if length <= strLen {
		return str
	}
	lenDiff := length - strLen
	if len(padStr) == 0 {
		return str
	}
	times := (lenDiff + len(padStr) - 1) / len(padStr)
	return str + strings.Repeat(padStr, times)[:lenDiff]
}

// Center 字符串居中填充
// 在字符串两侧填充padStr，使其总长度达到length
func Center(str string, length int, padStr string) string {
	strLen := len(str)
	if length <= strLen {
		return str
	}
	lenDiff := length - strLen
	if len(padStr) == 0 {
		return str
	}

	leftLen := lenDiff / 2

	rightLen := lenDiff - leftLen
	return RightPad(LeftPad(str, strLen+leftLen, padStr), strLen+leftLen+rightLen, padStr)
}

// ==================== 字符串转换 ====================

// ToUpperCase 将字符串转换为大写
func ToUpperCase(s string) string {
	return strings.ToUpper(s)
}

// ToLowerCase 将字符串转换为小写
func ToLowerCase(s string) string {
	return strings.ToLower(s)
}

// SwapCase 交换字符串的大小写
func SwapCase(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'a' && r <= 'z' {
			runes[i] = r - 32
		} else if r >= 'A' && r <= 'Z' {
			runes[i] = r + 32
		}
	}
	return string(runes)
}

// ToCamelCase 将下划线/横线命名转换为驼峰命名
// 首词保持小写，后续单词首字母大写
// 例如: "hello_world" -> "helloWorld", "hello-world" -> "helloWorld"
func ToCamelCase(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-'
	})

	for i, word := range words {
		if i == 0 {
			// 首词保持小写
			words[i] = strings.ToLower(word)
		} else {
			// 后续单词首字母大写
			words[i] = strings.Title(word)
		}
	}
	return strings.Join(words, "")
}

// ToSnakeCase 将驼峰命名转换为下划线命名
// 例如: "HelloWorld" -> "hello_world"
func ToSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, r+32)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// ToKebabCase 将驼峰命名转换为横线命名
// 例如: "HelloWorld" -> "hello-world"
func ToKebabCase(s string) string {
	var result []rune
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result = append(result, '-')
			}
			result = append(result, r+32)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// ==================== 字符串清理 ====================

// TrimSpace 移除字符串首尾的空白字符
func TrimSpace(s string) string {
	return strings.TrimSpace(s)
}

// StripTags 移除字符串中的HTML标签
func StripTags(s string) string {
	var buf bytes.Buffer
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
		} else if r == '>' {
			inTag = false
		} else if !inTag {
			buf.WriteRune(r)
		}
	}
	return buf.String()
}

// ==================== 字符串分割和连接 ====================

// Split 字符串分割（去除空元素）
func SplitStr(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// SplitAndTrim 字符串分割并去除每个元素的首尾空格
func SplitAndTrim(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, sep)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// Join 字符串连接（忽略空字符串）
func Join(strs []string, sep string) string {
	filtered := make([]string, 0, len(strs))
	for _, s := range strs {
		if s != "" {
			filtered = append(filtered, s)
		}
	}
	return strings.Join(filtered, sep)
}

// ==================== 字符串替换 ====================

// ReplaceAll 替换字符串中的所有匹配项
func ReplaceAll(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}

// ReplaceOnce 替换字符串中的第一个匹配项
func ReplaceOnce(s, old, new string) string {
	idx := strings.Index(s, old)
	if idx == -1 {
		return s
	}
	return s[:idx] + new + s[idx+len(old):]
}

// ==================== 字符串统计 ====================

// CountStr 统计子串在字符串中出现的次数
func CountStr(s, substr string) int {
	count := 0
	idx := 0
	for {
		i := strings.Index(s[idx:], substr)
		if i == -1 {
			break
		}
		count++
		idx += i + len(substr)
	}
	return count
}

// CountChars 统计字符串中各字符出现的次数
func CountChars(s string) map[rune]int {
	result := make(map[rune]int)
	for _, r := range s {
		result[r]++
	}
	return result
}

// ==================== 字符串反转 ====================

// ReverseStr 反转字符串（支持中文）
func ReverseStr(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Itoa 整数转字符串（使用标准库）
func Itoa(i int) string {
	return strconv.Itoa(i)
}

// CleanSymbol 清理 symbol，移除 USDT 等交易对后缀
func CleanSymbol(symbol string) string {
	// 移除常见的交易对后缀
	symbol = strings.ReplaceAll(symbol, "USDT", "")
	symbol = strings.ReplaceAll(symbol, "USDC", "")
	symbol = strings.ReplaceAll(symbol, "usdt", "")
	symbol = strings.ReplaceAll(symbol, "usdc", "")
	symbol = strings.ReplaceAll(symbol, "BUSD", "")
	symbol = strings.ReplaceAll(symbol, "busd", "")
	return strings.TrimSpace(symbol)
}