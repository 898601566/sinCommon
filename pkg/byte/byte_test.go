package byte

import (
	"bytes"
	"math"
	"testing"
)

// ========== 字节数组操作测试 ==========

func TestReverseBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name:     "正常反转",
			input:    []byte{1, 2, 3, 4, 5},
			expected: []byte{5, 4, 3, 2, 1},
		},
		{
			name:     "空数组",
			input:    []byte{},
			expected: []byte{},
		},
		{
			name:     "单个元素",
			input:    []byte{1},
			expected: []byte{1},
		},
		{
			name:     "两个元素",
			input:    []byte{1, 2},
			expected: []byte{2, 1},
		},
		{
			name:     "所有元素相同",
			input:    []byte{5, 5, 5, 5},
			expected: []byte{5, 5, 5, 5},
		},
		{
			name:     "包含0值",
			input:    []byte{0, 1, 0, 2},
			expected: []byte{2, 0, 1, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建副本以避免修改原始数据
			data := make([]byte, len(tt.input))
			copy(data, tt.input)

			ReverseBytes(data)

			if !bytes.Equal(data, tt.expected) {
				t.Errorf("ReverseBytes() = %v, want %v", data, tt.expected)
			}
		})
	}
}

func TestIsBytesEmpty(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected bool
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: true,
		},
		{
			name:     "nil切片",
			input:    nil,
			expected: true,
		},
		{
			name:     "非空数组",
			input:    []byte{1},
			expected: false,
		},
		{
			name:     "多个元素",
			input:    []byte{1, 2, 3},
			expected: false,
		},
		{
			name:     "包含0值的数组",
			input:    []byte{0},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsBytesEmpty(tt.input)
			if result != tt.expected {
				t.Errorf("IsBytesEmpty() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBytesEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        []byte
		b        []byte
		expected bool
	}{
		{
			name:     "相等数组",
			a:        []byte{1, 2, 3},
			b:        []byte{1, 2, 3},
			expected: true,
		},
		{
			name:     "不等数组",
			a:        []byte{1, 2, 3},
			b:        []byte{1, 2, 4},
			expected: false,
		},
		{
			name:     "长度不同",
			a:        []byte{1, 2},
			b:        []byte{1, 2, 3},
			expected: false,
		},
		{
			name:     "都为空",
			a:        []byte{},
			b:        []byte{},
			expected: true,
		},
		{
			name:     "都为nil",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "一个nil一个空",
			a:        nil,
			b:        []byte{},
			expected: true,
		},
		{
			name:     "一个nil一个非空",
			a:        nil,
			b:        []byte{1},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesEqual(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("BytesEqual() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCloneBytes(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantNil bool
	}{
		{
			name:    "正常克隆",
			input:   []byte{1, 2, 3},
			wantNil: false,
		},
		{
			name:    "空数组",
			input:   []byte{},
			wantNil: false,
		},
		{
			name:    "nil切片",
			input:   nil,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CloneBytes(tt.input)

			if tt.wantNil {
				if result != nil {
					t.Errorf("CloneBytes() = %v, want nil", result)
				}
				return
			}

			if result == nil {
				t.Error("CloneBytes() 返回 nil，期望非 nil")
				return
			}

			if !bytes.Equal(result, tt.input) {
				t.Errorf("CloneBytes() = %v, want %v", result, tt.input)
			}

			// 验证是深拷贝
			if len(result) > 0 {
				result[0] = 255
				if tt.input[0] == 255 {
					t.Error("CloneBytes() 不是深拷贝，修改了原始数据")
				}
			}
		})
	}
}

// ========== 字节与基本类型转换测试 ==========

func TestBytesToInt16(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected int16
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34},
			expected: 0x1234,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0x7F, 0xFF},
			expected: 0x7FFF,
		},
		{
			name:     "最小值",
			input:    []byte{0x80, 0x00},
			expected: -0x8000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToInt16(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToInt16() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToInt16() 应该 panic，但没有")
			}
		}()
		BytesToInt16([]byte{0x12})
	})
}

func TestBytesToUint16(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected uint16
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34},
			expected: 0x1234,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0xFF, 0xFF},
			expected: 0xFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToUint16(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToUint16() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToUint16() 应该 panic，但没有")
			}
		}()
		BytesToUint16([]byte{0x12})
	})
}

func TestBytesToInt32(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected int32
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34, 0x56, 0x78},
			expected: 0x12345678,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0x7F, 0xFF, 0xFF, 0xFF},
			expected: 0x7FFFFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToInt32(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToInt32() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToInt32() 应该 panic，但没有")
			}
		}()
		BytesToInt32([]byte{0x12, 0x34})
	})
}

func TestBytesToUint32(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected uint32
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34, 0x56, 0x78},
			expected: 0x12345678,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0xFF, 0xFF, 0xFF, 0xFF},
			expected: 0xFFFFFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToUint32(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToUint32() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToUint32() 应该 panic，但没有")
			}
		}()
		BytesToUint32([]byte{0x12, 0x34})
	})
}

func TestBytesToInt64(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected int64
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0},
			expected: 0x123456789ABCDEF0,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0x7F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
			expected: 0x7FFFFFFFFFFFFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToInt64(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToInt64() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToInt64() 应该 panic，但没有")
			}
		}()
		BytesToInt64([]byte{0x12, 0x34})
	})
}

func TestBytesToUint64(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected uint64
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0},
			expected: 0x123456789ABCDEF0,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expected: 0,
		},
		{
			name:     "最大值",
			input:    []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
			expected: 0xFFFFFFFFFFFFFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToUint64(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToUint64() = %d, want %d", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToUint64() 应该 panic，但没有")
			}
		}()
		BytesToUint64([]byte{0x12, 0x34})
	})
}

func TestInt16ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    int16
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x1234,
			expected: []byte{0x12, 0x34},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0x7FFF,
			expected: []byte{0x7F, 0xFF},
		},
		{
			name:     "最小值",
			input:    -0x8000,
			expected: []byte{0x80, 0x00},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Int16ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Int16ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUint16ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    uint16
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x1234,
			expected: []byte{0x12, 0x34},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0xFFFF,
			expected: []byte{0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Uint16ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Uint16ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInt32ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    int32
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x12345678,
			expected: []byte{0x12, 0x34, 0x56, 0x78},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0x7FFFFFFF,
			expected: []byte{0x7F, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Int32ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Int32ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUint32ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x12345678,
			expected: []byte{0x12, 0x34, 0x56, 0x78},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0xFFFFFFFF,
			expected: []byte{0xFF, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Uint32ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Uint32ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInt64ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    int64
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x123456789ABCDEF0,
			expected: []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0x7FFFFFFFFFFFFFFF,
			expected: []byte{0x7F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Int64ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Int64ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUint64ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected []byte
	}{
		{
			name:     "正常值",
			input:    0x123456789ABCDEF0,
			expected: []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0},
		},
		{
			name:     "零值",
			input:    0,
			expected: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "最大值",
			input:    0xFFFFFFFFFFFFFFFF,
			expected: []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Uint64ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Uint64ToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// ========== 字节序列化测试 ==========

func TestFloat32ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    float32
		expected []byte
	}{
		{
			name:     "正常值",
			input:    3.14,
			expected: Float32ToBytes(3.14),
		},
		{
			name:     "零值",
			input:    0.0,
			expected: []byte{0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "负值",
			input:    -2.5,
			expected: Float32ToBytes(-2.5),
		},
		{
			name:     "大值",
			input:    123456.0,
			expected: Float32ToBytes(123456.0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Float32ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Float32ToBytes(%f) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestBytesToFloat32(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected float32
	}{
		{
			name:     "正常值",
			input:    Float32ToBytes(3.14),
			expected: 3.14,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "负值",
			input:    Float32ToBytes(-2.5),
			expected: -2.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToFloat32(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToFloat32() = %f, want %f", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToFloat32() 应该 panic，但没有")
			}
		}()
		BytesToFloat32([]byte{0x12, 0x34})
	})

	t.Run("往返转换应该一致", func(t *testing.T) {
		original := float32(123.456)
		converted := BytesToFloat32(Float32ToBytes(original))
		if original != converted {
			t.Errorf("往返转换不一致: %f != %f", original, converted)
		}
	})
}

func TestFloat64ToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected []byte
	}{
		{
			name:     "正常值",
			input:    3.141592653589793,
			expected: Float64ToBytes(3.141592653589793),
		},
		{
			name:     "零值",
			input:    0.0,
			expected: []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "负值",
			input:    -2.718281828459045,
			expected: Float64ToBytes(-2.718281828459045),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Float64ToBytes(tt.input)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Float64ToBytes(%f) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestBytesToFloat64(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected float64
	}{
		{
			name:     "正常值",
			input:    Float64ToBytes(3.141592653589793),
			expected: 3.141592653589793,
		},
		{
			name:     "零值",
			input:    []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			expected: 0.0,
		},
		{
			name:     "负值",
			input:    Float64ToBytes(-2.718281828459045),
			expected: -2.718281828459045,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToFloat64(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToFloat64() = %f, want %f", result, tt.expected)
			}
		})
	}

	t.Run("字节不足应该panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("BytesToFloat64() 应该 panic，但没有")
			}
		}()
		BytesToFloat64([]byte{0x12, 0x34})
	})

	t.Run("往返转换应该一致", func(t *testing.T) {
		original := 123.45678901234567
		converted := BytesToFloat64(Float64ToBytes(original))
		if original != converted {
			t.Errorf("往返转换不一致: %f != %f", original, converted)
		}
	})
}

// ========== 字节编码/解码测试 ==========

func TestBytesToHex(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "正常值",
			input:    []byte{0x12, 0x34, 0x56, 0x78},
			expected: "12345678",
		},
		{
			name:     "空数组",
			input:    []byte{},
			expected: "",
		},
		{
			name:     "包含0值",
			input:    []byte{0x00, 0xFF, 0x0A},
			expected: "00ff0a",
		},
		{
			name:     "单个字节",
			input:    []byte{0xAB},
			expected: "ab",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToHex(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToHex() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestHexToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []byte
		wantErr  bool
	}{
		{
			name:     "正常值",
			input:    "12345678",
			expected: []byte{0x12, 0x34, 0x56, 0x78},
			wantErr:  false,
		},
		{
			name:     "大写",
			input:    "ABCDEF",
			expected: []byte{0xAB, 0xCD, 0xEF},
			wantErr:  false,
		},
		{
			name:     "混合大小写",
			input:    "aBcDeF",
			expected: []byte{0xAB, 0xCD, 0xEF},
			wantErr:  false,
		},
		{
			name:     "空字符串",
			input:    "",
			expected: []byte{},
			wantErr:  false,
		},
		{
			name:     "包含0值",
			input:    "00ff0a",
			expected: []byte{0x00, 0xFF, 0x0A},
			wantErr:  false,
		},
		{
			name:     "无效字符",
			input:    "xyz",
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "奇数长度",
			input:    "abc",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := HexToBytes(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("HexToBytes() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !bytes.Equal(result, tt.expected) {
				t.Errorf("HexToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestMustHexToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []byte
		wantErr  bool
	}{
		{
			name:     "正常值",
			input:    "12345678",
			expected: []byte{0x12, 0x34, 0x56, 0x78},
			wantErr:  false,
		},
		{
			name:     "空字符串",
			input:    "",
			expected: []byte{},
			wantErr:  false,
		},
		{
			name:     "无效字符应该panic",
			input:    "xyz",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				defer func() {
					if r := recover(); r == nil {
						t.Error("MustHexToBytes() 应该 panic，但没有")
					}
				}()
			}
			result := MustHexToBytes(tt.input)
			if !tt.wantErr && !bytes.Equal(result, tt.expected) {
				t.Errorf("MustHexToBytes() = %v, want %v", result, tt.expected)
			}
		})
	}

	t.Run("往返转换应该一致", func(t *testing.T) {
		original := []byte{0x12, 0x34, 0x56, 0x78, 0xAB, 0xCD}
		converted := MustHexToBytes(BytesToHex(original))
		if !bytes.Equal(original, converted) {
			t.Errorf("往返转换不一致: %v != %v", original, converted)
		}
	})
}

// ========== 字节分割和拼接测试 ==========

func TestSplitBytes(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		chunkSize int
		expected  [][]byte
		wantErr   bool
	}{
		{
			name:      "正常分割",
			data:      []byte{1, 2, 3, 4, 5},
			chunkSize: 2,
			expected:  [][]byte{{1, 2}, {3, 4}, {5}},
			wantErr:   false,
		},
		{
			name:      "整除",
			data:      []byte{1, 2, 3, 4},
			chunkSize: 2,
			expected:  [][]byte{{1, 2}, {3, 4}},
			wantErr:   false,
		},
		{
			name:      "单个元素",
			data:      []byte{1, 2, 3},
			chunkSize: 1,
			expected:  [][]byte{{1}, {2}, {3}},
			wantErr:   false,
		},
		{
			name:      "全部",
			data:      []byte{1, 2, 3},
			chunkSize: 3,
			expected:  [][]byte{{1, 2, 3}},
			wantErr:   false,
		},
		{
			name:      "大于数据长度",
			data:      []byte{1, 2, 3},
			chunkSize: 10,
			expected:  [][]byte{{1, 2, 3}},
			wantErr:   false,
		},
		{
			name:      "空数组",
			data:      []byte{},
			chunkSize: 2,
			expected:  [][]byte{},
			wantErr:   false,
		},
		{
			name:      "chunkSize为0应该panic",
			data:      []byte{1, 2, 3},
			chunkSize: 0,
			expected:  nil,
			wantErr:   true,
		},
		{
			name:      "chunkSize为负应该panic",
			data:      []byte{1, 2, 3},
			chunkSize: -1,
			expected:  nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				defer func() {
					if r := recover(); r == nil {
						t.Error("SplitBytes() 应该 panic，但没有")
					}
				}()
			}

			result := SplitBytes(tt.data, tt.chunkSize)

			if !tt.wantErr {
				if len(result) != len(tt.expected) {
					t.Errorf("SplitBytes() 返回 %d 个chunk，期望 %d 个", len(result), len(tt.expected))
				}
				for i, chunk := range result {
					if !bytes.Equal(chunk, tt.expected[i]) {
						t.Errorf("SplitBytes() chunk[%d] = %v, want %v", i, chunk, tt.expected[i])
					}
				}
			}
		})
	}
}

func TestConcatBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    [][]byte
		expected []byte
	}{
		{
			name:     "正常拼接",
			input:    [][]byte{{1}, {2, 3}, {4, 5, 6}},
			expected: []byte{1, 2, 3, 4, 5, 6},
		},
		{
			name:     "空参数",
			input:    [][]byte{},
			expected: []byte{},
		},
		{
			name:     "包含空数组",
			input:    [][]byte{{1}, {}, {2, 3}},
			expected: []byte{1, 2, 3},
		},
		{
			name:     "单个数组",
			input:    [][]byte{{1, 2, 3}},
			expected: []byte{1, 2, 3},
		},
		{
			name:     "全部空数组",
			input:    [][]byte{{}, {}, {}},
			expected: []byte{},
		},
		{
			name:     "nil参数",
			input:    nil,
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConcatBytes(tt.input...)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("ConcatBytes() = %v, want %v", result, tt.expected)
			}
		})
	}

	t.Run("拼接后应该可以分割还原", func(t *testing.T) {
		original := []byte{1, 2, 3, 4, 5, 6}
		chunks := SplitBytes(original, 2)
		concatenated := ConcatBytes(chunks...)
		if !bytes.Equal(concatenated, original) {
			t.Errorf("拼接分割后不一致: %v != %v", concatenated, original)
		}
	})
}

// ========== 字节查找和替换测试 ==========

func TestIndexByte(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		target   byte
		expected int
	}{
		{
			name:     "找到字节",
			data:     []byte{1, 2, 3, 4, 3},
			target:   3,
			expected: 2,
		},
		{
			name:     "未找到字节",
			data:     []byte{1, 2, 3, 4},
			target:   5,
			expected: -1,
		},
		{
			name:     "空数组",
			data:     []byte{},
			target:   1,
			expected: -1,
		},
		{
			name:     "查找0值",
			data:     []byte{0, 1, 2},
			target:   0,
			expected: 0,
		},
		{
			name:     "查找第一个",
			data:     []byte{1, 2, 3},
			target:   1,
			expected: 0,
		},
		{
			name:     "查找最后一个",
			data:     []byte{1, 2, 3},
			target:   3,
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IndexByte(tt.data, tt.target)
			if result != tt.expected {
				t.Errorf("IndexByte() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestLastIndexByte(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		target   byte
		expected int
	}{
		{
			name:     "找到最后出现",
			data:     []byte{1, 2, 3, 4, 3},
			target:   3,
			expected: 4,
		},
		{
			name:     "未找到字节",
			data:     []byte{1, 2, 3, 4},
			target:   5,
			expected: -1,
		},
		{
			name:     "空数组",
			data:     []byte{},
			target:   1,
			expected: -1,
		},
		{
			name:     "只出现一次",
			data:     []byte{1, 2, 3},
			target:   2,
			expected: 1,
		},
		{
			name:     "查找0值",
			data:     []byte{1, 2, 0, 0},
			target:   0,
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LastIndexByte(tt.data, tt.target)
			if result != tt.expected {
				t.Errorf("LastIndexByte() = %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestCountBytes(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		target   byte
		expected int
	}{
		{
			name:     "多次出现",
			data:     []byte{1, 2, 3, 2, 2, 4},
			target:   2,
			expected: 3,
		},
		{
			name:     "未出现",
			data:     []byte{1, 2, 3, 4},
			target:   5,
			expected: 0,
		},
		{
			name:     "空数组",
			data:     []byte{},
			target:   1,
			expected: 0,
		},
		{
			name:     "所有元素相同",
			data:     []byte{3, 3, 3, 3},
			target:   3,
			expected: 4,
		},
		{
			name:     "单个元素",
			data:     []byte{5},
			target:   5,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CountBytes(tt.data, tt.target)
			if result != tt.expected {
				t.Errorf("CountBytes() = %d, want %d", result, tt.expected)
			}
		})
	}
}

// ========== 字节填充和修剪测试 ==========

func TestPadLeft(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		length   int
		padByte  byte
		expected []byte
	}{
		{
			name:     "正常填充",
			data:     []byte{1, 2, 3},
			length:   5,
			padByte:  0,
			expected: []byte{0, 0, 1, 2, 3},
		},
		{
			name:     "填充为*",
			data:     []byte{1, 2},
			length:   5,
			padByte:  '*',
			expected: []byte{'*', '*', '*', 1, 2},
		},
		{
			name:     "不需要填充",
			data:     []byte{1, 2, 3},
			length:   3,
			padByte:  0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "数据长于目标",
			data:     []byte{1, 2, 3, 4, 5},
			length:   3,
			padByte:  0,
			expected: []byte{1, 2, 3, 4, 5},
		},
		{
			name:     "空数组",
			data:     []byte{},
			length:   3,
			padByte:  0xFF,
			expected: []byte{0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PadLeft(tt.data, tt.length, tt.padByte)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("PadLeft() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		length   int
		padByte  byte
		expected []byte
	}{
		{
			name:     "正常填充",
			data:     []byte{1, 2, 3},
			length:   5,
			padByte:  0,
			expected: []byte{1, 2, 3, 0, 0},
		},
		{
			name:     "填充为*",
			data:     []byte{1, 2},
			length:   5,
			padByte:  '*',
			expected: []byte{1, 2, '*', '*', '*'},
		},
		{
			name:     "不需要填充",
			data:     []byte{1, 2, 3},
			length:   3,
			padByte:  0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "数据长于目标",
			data:     []byte{1, 2, 3, 4, 5},
			length:   3,
			padByte:  0,
			expected: []byte{1, 2, 3, 4, 5},
		},
		{
			name:     "空数组",
			data:     []byte{},
			length:   3,
			padByte:  0xFF,
			expected: []byte{0xFF, 0xFF, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PadRight(tt.data, tt.length, tt.padByte)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("PadRight() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrimLeft(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		cutset   byte
		expected []byte
	}{
		{
			name:     "正常修剪",
			data:     []byte{0, 0, 1, 2, 3},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "全部修剪",
			data:     []byte{0, 0, 0},
			cutset:   0,
			expected: []byte{},
		},
		{
			name:     "不需要修剪",
			data:     []byte{1, 2, 3},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "空数组",
			data:     []byte{},
			cutset:   0,
			expected: []byte{},
		},
		{
			name:     "修剪特定字节",
			data:     []byte{'*', '*', 1, 2},
			cutset:   '*',
			expected: []byte{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TrimLeft(tt.data, tt.cutset)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("TrimLeft() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrimRight(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		cutset   byte
		expected []byte
	}{
		{
			name:     "正常修剪",
			data:     []byte{1, 2, 3, 0, 0},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "全部修剪",
			data:     []byte{0, 0, 0},
			cutset:   0,
			expected: []byte{},
		},
		{
			name:     "不需要修剪",
			data:     []byte{1, 2, 3},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "空数组",
			data:     []byte{},
			cutset:   0,
			expected: []byte{},
		},
		{
			name:     "修剪特定字节",
			data:     []byte{1, 2, '*', '*'},
			cutset:   '*',
			expected: []byte{1, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TrimRight(tt.data, tt.cutset)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("TrimRight() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrim(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		cutset   byte
		expected []byte
	}{
		{
			name:     "两侧修剪",
			data:     []byte{0, 0, 1, 2, 3, 0, 0},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "只左侧需要修剪",
			data:     []byte{0, 0, 1, 2, 3},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "只右侧需要修剪",
			data:     []byte{1, 2, 3, 0, 0},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "全部修剪",
			data:     []byte{0, 0, 0},
			cutset:   0,
			expected: []byte{},
		},
		{
			name:     "不需要修剪",
			data:     []byte{1, 2, 3},
			cutset:   0,
			expected: []byte{1, 2, 3},
		},
		{
			name:     "空数组",
			data:     []byte{},
			cutset:   0,
			expected: []byte{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Trim(tt.data, tt.cutset)
			if !bytes.Equal(result, tt.expected) {
				t.Errorf("Trim() = %v, want %v", result, tt.expected)
			}
		})
	}

	t.Run("Trim应该等于TrimLeft+TrimRight", func(t *testing.T) {
		data := []byte{0, 0, 1, 2, 3, 0, 0}
		cutset := byte(0)
		result1 := Trim(data, cutset)
		result2 := TrimRight(TrimLeft(data, cutset), cutset)
		if !bytes.Equal(result1, result2) {
			t.Errorf("Trim() = %v, TrimLeft+TrimRight = %v", result1, result2)
		}
	})
}

// ========== 集成测试 ==========

func TestByteConversionRoundTrip(t *testing.T) {
	t.Run("Int16往返转换", func(t *testing.T) {
		original := int16(0x1234)
		converted := BytesToInt16(Int16ToBytes(original))
		if original != converted {
			t.Errorf("Int16往返转换不一致: %d != %d", original, converted)
		}
	})

	t.Run("Uint16往返转换", func(t *testing.T) {
		original := uint16(0x1234)
		converted := BytesToUint16(Uint16ToBytes(original))
		if original != converted {
			t.Errorf("Uint16往返转换不一致: %d != %d", original, converted)
		}
	})

	t.Run("Int32往返转换", func(t *testing.T) {
		original := int32(0x12345678)
		converted := BytesToInt32(Int32ToBytes(original))
		if original != converted {
			t.Errorf("Int32往返转换不一致: %d != %d", original, converted)
		}
	})

	t.Run("Uint32往返转换", func(t *testing.T) {
		original := uint32(0x12345678)
		converted := BytesToUint32(Uint32ToBytes(original))
		if original != converted {
			t.Errorf("Uint32往返转换不一致: %d != %d", original, converted)
		}
	})

	t.Run("Int64往返转换", func(t *testing.T) {
		original := int64(0x123456789ABCDEF0)
		converted := BytesToInt64(Int64ToBytes(original))
		if original != converted {
			t.Errorf("Int64往返转换不一致: %d != %d", original, converted)
		}
	})

	t.Run("Uint64往返转换", func(t *testing.T) {
		original := uint64(0x123456789ABCDEF0)
		converted := BytesToUint64(Uint64ToBytes(original))
		if original != converted {
			t.Errorf("Uint64往返转换不一致: %d != %d", original, converted)
		}
	})
}

func TestByteEdgeCases(t *testing.T) {
	t.Run("极大值转换", func(t *testing.T) {
		maxUint64 := uint64(math.MaxUint64)
		bytes := Uint64ToBytes(maxUint64)
		converted := BytesToUint64(bytes)
		if maxUint64 != converted {
			t.Errorf("极大值转换不一致: %d != %d", maxUint64, converted)
		}
	})

	t.Run("极小值转换", func(t *testing.T) {
		minInt64 := int64(-1 << 63)
		bytes := Int64ToBytes(minInt64)
		converted := BytesToInt64(bytes)
		if minInt64 != converted {
			t.Errorf("极小值转换不一致: %d != %d", minInt64, converted)
		}
	})

	t.Run("浮点数特殊值", func(t *testing.T) {
		// 测试正无穷
		posInf := float32(math.Inf(1))
		converted := BytesToFloat32(Float32ToBytes(posInf))
		if converted != posInf {
			t.Errorf("正无穷转换不一致")
		}

		// 测试负无穷
		negInf := float32(math.Inf(-1))
		converted = BytesToFloat32(Float32ToBytes(negInf))
		if converted != negInf {
			t.Errorf("负无穷转换不一致")
		}
	})
}

// ========== 基准测试 ==========

func BenchmarkReverseBytes(b *testing.B) {
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		testData := make([]byte, len(data))
		copy(testData, data)
		ReverseBytes(testData)
	}
}

func BenchmarkBytesEqual(b *testing.B) {
	a := []byte{1, 2, 3, 4, 5}
	c := make([]byte, len(a))
	copy(c, a)
	for i := 0; i < b.N; i++ {
		BytesEqual(a, c)
	}
}

func BenchmarkCloneBytes(b *testing.B) {
	data := []byte{1, 2, 3, 4, 5}
	for i := 0; i < b.N; i++ {
		CloneBytes(data)
	}
}

func BenchmarkBytesToHex(b *testing.B) {
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := 0; i < b.N; i++ {
		BytesToHex(data)
	}
}

func BenchmarkHexToBytes(b *testing.B) {
	hexStr := "1234567890abcdef"
	for i := 0; i < b.N; i++ {
		HexToBytes(hexStr)
	}
}

func BenchmarkSplitBytes(b *testing.B) {
	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SplitBytes(data, 3)
	}
}

func BenchmarkConcatBytes(b *testing.B) {
	data := [][]byte{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9, 10}}
	for i := 0; i < b.N; i++ {
		ConcatBytes(data...)
	}
}

func BenchmarkPadLeft(b *testing.B) {
	data := []byte{1, 2, 3}
	for i := 0; i < b.N; i++ {
		PadLeft(data, 10, 0)
	}
}

func BenchmarkPadRight(b *testing.B) {
	data := []byte{1, 2, 3}
	for i := 0; i < b.N; i++ {
		PadRight(data, 10, 0)
	}
}
