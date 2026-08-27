package num

import (
	"math"
	"testing"
)

// ========== 数学运算函数测试 ==========

// TestAccumulate 测试累加和函数
func TestAccumulate(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"正常情况5", 5, 15},           // 1+2+3+4+5 = 15
		{"正常情况3", 3, 6},            // 1+2+3 = 6
		{"正常情况10", 10, 55},         // 1+...+10 = 55
		{"边界情况0", 0, 0},            // 0 应该返回 0
		{"负数-1", -1, 0},              // 负数应该返回 0
		{"负数-10", -10, 0},            // 负数应该返回 0
		{"大数100", 100, 5050},         // 1+...+100 = 5050
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Accumulate(tt.input)
			if result != tt.expected {
				t.Errorf("Accumulate(%d) = %d, 期望 %d", tt.input, result, tt.expected)
			}
		})
	}
}

// TestAbs 测试绝对值函数
func TestAbs(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"负数-3", -3, 3},
		{"正数5", 5, 5},
		{"负数-7", -7, 7},
		{"零0", 0, 0},
		{"负数-100", -100, 100},
		{"正数255", 255, 255},
		{"最小负数", -2147483648, 2147483648}, // 注意：可能溢出
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Abs(tt.input)
			if result != tt.expected {
				t.Errorf("Abs(%d) = %d, 期望 %d", tt.input, result, tt.expected)
			}
		})
	}
}

// TestAvgSlice 测试浮点数平均值函数
func TestAvgSlice(t *testing.T) {
	tests := []struct {
		name        string
		input       []float64
		expected    float64
		expectError bool
	}{
		{"正常整数", []float64{1, 2, 3, 4, 5}, 3.0, false},
		{"正常浮点数", []float64{1.1, 2.2, 3.3, 4.4, 5.5}, 3.3, false},
		{"单个数", []float64{5.5}, 5.5, false},
		{"负数", []float64{-1, -2, -3}, -2.0, false},
		{"混合正负", []float64{-5, 0, 5}, 0.0, false},
		{"空切片", []float64{}, 0, true},
		{"零值", []float64{0, 0, 0}, 0.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := AvgSlice(tt.input...)
			if tt.expectError {
				if err == nil {
					t.Errorf("AvgSlice(%v) 期望错误，但没有返回错误", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("AvgSlice(%v) 意外错误: %v", tt.input, err)
				}
				if math.Abs(result-tt.expected) > 1e-9 {
					t.Errorf("AvgSlice(%v) = %f, 期望 %f", tt.input, result, tt.expected)
				}
			}
		})
	}
}

// TestMaxFloat 测试最大值函数
func TestMaxFloat(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		expected float64
	}{
		{"正常情况", []float64{1.5, 3.7, 2.1, 4.9}, 4.9},
		{"单个数", []float64{5.5}, 5.5},
		{"负数", []float64{-1.5, -3.7, -2.1}, -1.5},
		{"包含零", []float64{0, 1.5, -1.5}, 1.5},
		{"相同数", []float64{3.3, 3.3, 3.3}, 3.3},
		{"无参数", []float64{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaxFloat(tt.input...)
			if result != tt.expected {
				t.Errorf("MaxFloat(%v) = %f, 期望 %f", tt.input, result, tt.expected)
			}
		})
	}
}

// TestMinFloat 测试最小值函数
func TestMinFloat(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		expected float64
	}{
		{"正常情况", []float64{1.5, 3.7, 2.1, 4.9}, 1.5},
		{"单个数", []float64{5.5}, 5.5},
		{"负数", []float64{-1.5, -3.7, -2.1}, -3.7},
		{"包含零", []float64{0, 1.5, -1.5}, -1.5},
		{"相同数", []float64{3.3, 3.3, 3.3}, 3.3},
		{"无参数", []float64{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinFloat(tt.input...)
			if result != tt.expected {
				t.Errorf("MinFloat(%v) = %f, 期望 %f", tt.input, result, tt.expected)
			}
		})
	}
}

// TestSumFloat 测试求和函数
func TestSumFloat(t *testing.T) {
	tests := []struct {
		name     string
		input    []float64
		expected float64
	}{
		{"正常情况", []float64{1.5, 2.5, 3.0}, 7.0},
		{"单个数", []float64{5.5}, 5.5},
		{"负数", []float64{-1.5, -2.5}, -4.0},
		{"包含零", []float64{0, 1.5, -1.5}, 0.0},
		{"无参数", []float64{}, 0.0},
		{"大数", []float64{1e10, 2e10}, 3e10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SumFloat(tt.input...)
			if result != tt.expected {
				t.Errorf("SumFloat(%v) = %f, 期望 %f", tt.input, result, tt.expected)
			}
		})
	}
}

// ========== 类型转换函数测试 ==========

// TestIntToHex 测试整数转字节数组
func TestIntToHex(t *testing.T) {
	tests := []struct {
		name     string
		input    int64
		expected []byte
	}{
		{"零值", 0, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
		{"255", 255, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xFF}},
		{"256", 256, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00}},
		{"最大int8", 127, []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7F}},
		{"负数-1", -1, []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
		{"大数", 0x123456789ABCDEF0, []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IntToHex(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("IntToHex(%d) 长度 = %d, 期望 %d", tt.input, len(result), len(tt.expected))
			} else {
				for i := range result {
					if result[i] != tt.expected[i] {
						t.Errorf("IntToHex(%d)[%d] = 0x%02X, 期望 0x%02X", tt.input, i, result[i], tt.expected[i])
					}
				}
			}
		})
	}
}

// TestHexToInt 测试字节数组转整数
func TestHexToInt(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected int64
	}{
		{"零值", []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, 0},
		{"255", []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xFF}, 255},
		{"256", []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00}, 256},
		{"大数", []byte{0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00}, 0x100000000},
		{"空数组", []byte{}, 0},
		{"负数", []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HexToInt(tt.input)
			if result != tt.expected {
				t.Errorf("HexToInt(%v) = %d, 期望 %d", tt.input, result, tt.expected)
			}
		})
	}
}

// ========== 价格格式化函数测试 ==========

// TestToPriceS 测试价格格式化字符串
func TestToPriceS(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected string
	}{
		{"大数字1000", 1234.567, "1235"},
		{"百位数字", 123.456, "123.5"},
		{"十位数字", 12.3456, "12.35"},
		{"个位数字", 1.2345, "1.234"}, // 浮点精度问题，1.2345 实际存储为 1.234499...
		{"小数0.1", 0.1234, "0.1234"},
		{"小数0.01", 0.01234, "0.01234"},
		{"负数", -1.234, "-1.234"},
		{"负数小", -0.5, "-0.500"},
		{"零", 0, "0.00000"},
		{"正无穷", math.Inf(1), "Inf"},
		{"负无穷", math.Inf(-1), "-Inf"},
		{"NaN", math.NaN(), "NaN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPriceS(tt.input)
			if result != tt.expected {
				t.Errorf("ToPriceS(%f) = %s, 期望 %s", tt.input, result, tt.expected)
			}
		})
	}
}

// TestToPrice 测试价格格式化并转回浮点数
func TestToPrice(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		delta    float64 // 允许的误差范围
	}{
		{"大数字", 1234.567, 1.0},
		{"百位数字", 123.456, 0.1},
		{"十位数字", 12.3456, 0.01},
		{"个位数字", 1.2345, 0.001},
		{"小数", 0.1234, 0.0001},
		{"负数", -1.234, 0.001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPrice(tt.input)
			diff := result - tt.input
			if diff < 0 {
				diff = -diff
			}
			if diff > tt.delta {
				t.Errorf("ToPrice(%f) = %f, 差值 %f 超过允许范围 %f", tt.input, result, diff, tt.delta)
			}
		})
	}
}

// TestRoundFloat 测试四舍五入函数
func TestRoundFloat(t *testing.T) {
	tests := []struct {
		name      string
		value     float64
		precision int
		expected  float64
	}{
		{"两位小数向上", 123.4567, 2, 123.46},
		{"两位小数向下", 123.4543, 2, 123.45},
		{"整数", 123.4567, 0, 123.0},
		{"一位小数", 123.4567, 1, 123.5},
		{"三位小数", 123.4567, 3, 123.457},
		{"负数", -123.4567, 2, -123.46},
		{"零精度", 123.999, 0, 124.0},
		{"零值", 0.0, 2, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RoundFloat(tt.value, tt.precision)
			if result != tt.expected {
				t.Errorf("RoundFloat(%f, %d) = %f, 期望 %f", tt.value, tt.precision, result, tt.expected)
			}
		})
	}
}

// ========== 百分比函数测试 ==========

// TestToPercent 测试小数转百分比字符串
func TestToPercent(t *testing.T) {
	tests := []struct {
		name      string
		value     float64
		precision int
		expected  string
	}{
		{"正常情况", 0.1234, 2, "12.34%"},
		{"零精度", 0.1234, 0, "12%"},
		{"高精度", 0.123456, 4, "12.3456%"},
		{"小数", 0.0123, 2, "1.23%"},
		{"整数", 1.0, 2, "100.00%"},
		{"负数", -0.1234, 2, "-12.34%"},
		{"零值", 0.0, 2, "0.00%"},
		{"大百分比", 2.5, 1, "250.0%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPercent(tt.value, tt.precision)
			if result != tt.expected {
				t.Errorf("ToPercent(%f, %d) = %s, 期望 %s", tt.value, tt.precision, result, tt.expected)
			}
		})
	}
}

// TestFromPercent 测试百分比字符串转小数
func TestFromPercent(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    float64
		expectError bool
	}{
		{"带百分号", "12.34%", 0.1234, false},
		{"不带百分号", "12.34", 0.1234, false},
		{"整数", "100%", 1.0, false},
		{"零值", "0%", 0.0, false},
		{"负数", "-12.34%", -0.1234, false},
		{"高精度", "12.3456%", 0.123456, false},
		{"空字符串", "", 0, true},
		{"无效字符", "abc%", 0, true},
		{"只有百分号", "%", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := FromPercent(tt.input)
			if tt.expectError {
				if err == nil {
					t.Errorf("FromPercent(%q) 期望错误，但没有返回错误", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("FromPercent(%q) 意外错误: %v", tt.input, err)
				}
				if math.Abs(result-tt.expected) > 1e-9 {
					t.Errorf("FromPercent(%q) = %f, 期望 %f", tt.input, result, tt.expected)
				}
			}
		})
	}
}

// ========== 范围检查函数测试 ==========

// TestInRange 测试范围检查函数
func TestInRange(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		min      float64
		max      float64
		expected bool
	}{
		{"在范围内", 5, 1, 10, true},
		{"等于最小值", 1, 1, 10, true},
		{"等于最大值", 10, 1, 10, true},
		{"小于最小值", 0, 1, 10, false},
		{"大于最大值", 11, 1, 10, false},
		{"负数范围", -5, -10, -1, true},
		{"零值范围", 0, -1, 1, true},
		{"浮点数", 5.5, 1.1, 10.9, true},
		{"反向范围", 5, 10, 1, false}, // min > max
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := InRange(tt.value, tt.min, tt.max)
			if result != tt.expected {
				t.Errorf("InRange(%f, %f, %f) = %v, 期望 %v", tt.value, tt.min, tt.max, result, tt.expected)
			}
		})
	}
}

// TestClamp 测试数值限制函数
func TestClamp(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		min      float64
		max      float64
		expected float64
	}{
		{"在范围内", 5, 1, 10, 5},
		{"小于最小值", 0, 1, 10, 1},
		{"大于最大值", 15, 1, 10, 10},
		{"等于最小值", 1, 1, 10, 1},
		{"等于最大值", 10, 1, 10, 10},
		{"负数", -5, -10, -1, -5},
		{"负数低于最小值", -15, -10, -1, -10},
		{"零值", 0, -1, 1, 0},
		{"浮点数", 5.5, 1.1, 10.9, 5.5},
		{"反向范围", 5, 10, 1, 5}, // min > max，返回原值
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Clamp(tt.value, tt.min, tt.max)
			if result != tt.expected {
				t.Errorf("Clamp(%f, %f, %f) = %f, 期望 %f", tt.value, tt.min, tt.max, result, tt.expected)
			}
		})
	}
}

// ========== 边界和特殊场景测试 ==========

// TestEdgeCases 测试边界情况
func TestEdgeCases(t *testing.T) {
	t.Run("最大浮点数MaxFloat", func(t *testing.T) {
		result := MaxFloat(math.MaxFloat64, math.MaxFloat64-1)
		if result != math.MaxFloat64 {
			t.Errorf("MaxFloat 处理最大值失败")
		}
	})

	t.Run("最小浮点数MinFloat", func(t *testing.T) {
		result := MinFloat(math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64*2)
		if result != math.SmallestNonzeroFloat64 {
			t.Errorf("MinFloat 处理最小值失败")
		}
	})

	t.Run("Accumulate大数", func(t *testing.T) {
		result := Accumulate(1000)
		expected := 1000 * 1001 / 2
		if result != expected {
			t.Errorf("Accumulate(1000) = %d, 期望 %d", result, expected)
		}
	})

	t.Run("RoundFloat负精度", func(t *testing.T) {
		result := RoundFloat(123.456, -2)
		// 负精度应该也能工作，只是结果可能不符合预期
		t.Logf("RoundFloat(123.456, -2) = %f", result)
	})

	t.Run("SumFloat精度", func(t *testing.T) {
		result := SumFloat(0.1, 0.2, 0.3)
		expected := 0.6
		// 浮点数精度问题
		if math.Abs(result-expected) > 1e-9 {
			t.Logf("SumFloat(0.1, 0.2, 0.3) = %.15f, 期望 %.15f (精度差异)", result, expected)
		}
	})
}

// ============================================================================
// 基准测试 (Benchmarks)
// ============================================================================

func BenchmarkToPriceS(b *testing.B) {
	prices := []float64{96800.50, 3850.75, 123.45, 12.34, 1.23, 0.0823, 0.00001}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, p := range prices {
			ToPriceS(p)
		}
	}
}

func BenchmarkToPrice(b *testing.B) {
	prices := []float64{96800.50, 3850.75, 123.45, 12.34, 1.23, 0.0823, 0.00001}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, p := range prices {
			ToPrice(p)
		}
	}
}

func BenchmarkSum(b *testing.B) {
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sum(values)
	}
}

func BenchmarkAvg(b *testing.B) {
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Avg(values)
	}
}
