package num

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/898601566/sinCommon/pkg/log"
)

// ========== 数学运算函数 ==========

// Accumulate 计算从 1 到 num 的累加和
// 等价于：num * (num + 1) / 2
// 示例：Accumulate(5) = 1 + 2 + 3 + 4 + 5 = 15
func Accumulate(num int) int {
	if num <= 0 {
		return 0
	}
	return num * (num + 1) / 2
}

// Abs 返回整数的绝对值
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// AbsFloat 返回浮点数的绝对值
func AbsFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Avg 计算浮点数切片的平均值
// 如果切片为空，返回 0
// 示例：Avg([]float64{1, 2, 3, 4, 5}) -> 3
func Avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return Sum(values) / float64(len(values))
}

// Sum 计算浮点数切片的总和
// 如果切片为空，返回 0
// 示例：Sum([]float64{1, 2, 3, 4, 5}) -> 15
func Sum(values []float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum
}

// AvgSlice 计算浮点数切片的平均值（可变参数版本）
// 如果切片为空，返回 0 和错误
func AvgSlice(numList ...float64) (float64, error) {
	if len(numList) == 0 {
		return 0, errors.New("切片为空，无法计算平均值")
	}

	sum := 0.0
	for _, value := range numList {
		sum += value
	}
	return sum / float64(len(numList)), nil
}

// MaxFloat 返回浮点数中的最大值
// 如果没有参数，返回 0
func MaxFloat(nums ...float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	max := nums[0]
	for _, n := range nums {
		if n > max {
			max = n
		}
	}
	return max
}

// MinFloat 返回浮点数中的最小值
// 如果没有参数，返回 0
func MinFloat(nums ...float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	min := nums[0]
	for _, n := range nums {
		if n < min {
			min = n
		}
	}
	return min
}

// SumFloat 计算浮点数的总和
// 如果没有参数，返回 0
func SumFloat(nums ...float64) float64 {
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return sum
}

// ========== 类型转换函数 ==========

// IntToHex 将 int64 转换为大端序的字节数组
// 示例：IntToHex(255) -> [0x00, 0x00, 0x00, 0xFF]
func IntToHex(num int64) []byte {
	buff := new(bytes.Buffer)
	if err := binary.Write(buff, binary.BigEndian, num); err != nil {
		log.ErrorLog("IntToHex", err)
		return nil
	}
	return buff.Bytes()
}

// HexToInt 将大端序字节数组转换为 int64
// 示例：HexToInt([0x00, 0x00, 0x00, 0xFF]) -> 255
func HexToInt(data []byte) int64 {
	if len(data) == 0 {
		return 0
	}
	buff := bytes.NewReader(data)
	var result int64
	if err := binary.Read(buff, binary.BigEndian, &result); err != nil {
		log.ErrorLog("HexToInt", err)
		return 0
	}
	return result
}

// ========== 价格格式化函数 ==========

// ToPriceS 根据价格大小自动格式化为字符串
// 格式化规则（智能保留小数位）：
//   price >= 1000    → 无小数位（如 1000）
//   price >= 100     → 1 位小数（如 100.5）
//   price >= 10      → 2 位小数（如 10.25）
//   price >= 1       → 3 位小数（如 1.234）
//   price >= 0.1     → 4 位小数（如 0.1234）
//   price >= 0.01    → 5 位小数（如 0.01234）
//   price < 0        → 3 位小数（如 -1.234）
//
// 示例：
//   ToPriceS(1234.567) -> "1235"
//   ToPriceS(123.456) -> "123.5"
//   ToPriceS(12.3456) -> "12.35"
func ToPriceS(price float64) string {
	// 处理特殊情况
	if math.IsInf(price, 1) {
		return "Inf"
	}
	if math.IsInf(price, -1) {
		return "-Inf"
	}
	if math.IsNaN(price) {
		return "NaN"
	}

	// 根据价格大小选择格式
	switch {
	case price >= 1000:
		return fmt.Sprintf("%.0f", price)
	case price >= 100:
		return fmt.Sprintf("%.1f", price)
	case price >= 10:
		return fmt.Sprintf("%.2f", price)
	case price >= 1:
		return fmt.Sprintf("%.3f", price)
	case price >= 0.1:
		return fmt.Sprintf("%.4f", price)
	case price >= 0:
		return fmt.Sprintf("%.5f", price)
	default:
		// 负数价格使用 3 位小数
		return fmt.Sprintf("%.3f", price)
	}
}

// ToPrice 格式化价格字符串并解析回 float64
// 注意：由于字符串转换，会有精度损失
// 建议直接使用 ToPriceS 获取格式化字符串
//
// 已弃用：建议使用 ToPriceS 以避免精度损失
// Deprecated: 使用 ToPriceS 代替
func ToPrice(price float64) float64 {
	s := ToPriceS(price)
	result, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return price
	}
	return result
}

// RoundFloat 四舍五入保留指定小数位
// precision: 保留的小数位数
// 示例：RoundFloat(123.4567, 2) -> 123.46
func RoundFloat(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

// ========== 百分比函数 ==========

// ToPercent 将小数转换为百分比字符串
// 示例：ToPercent(0.1234, 2) -> "12.34%"
func ToPercent(val float64, precision int) string {
	ratio := math.Pow(10, float64(precision))
	percent := math.Round(val*100*ratio) / ratio
	return fmt.Sprintf("%.*f%%", precision, percent)
}

// FromPercent 将百分比字符串转换为小数
// 示例：FromPercent("12.34%") -> 0.1234
func FromPercent(percentStr string) (float64, error) {
	// 移除百分号
	str := percentStr
	if len(str) > 0 && str[len(str)-1] == '%' {
		str = str[:len(str)-1]
	}

	// 解析为浮点数
	val, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return 0, fmt.Errorf("解析百分比失败: %w", err)
	}

	return val / 100, nil
}

// ========== 范围检查函数 ==========

// InRange 检查数值是否在指定范围内 [min, max]
// 示例：InRange(5, 1, 10) -> true
func InRange(value, min, max float64) bool {
	return value >= min && value <= max
}

// Clamp 将数值限制在指定范围内
// 如果 value < min，返回 min
// 如果 value > max，返回 max
// 否则返回 value
// 示例：Clamp(15, 1, 10) -> 10
func Clamp(value, min, max float64) float64 {
	// 处理反向范围
	if min > max {
		return value
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
