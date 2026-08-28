package sinbyte

import (
	"encoding/binary"
	"fmt"
	"math"
)

// ==================== 数值与字节转换 ====================
//
// 本文件所有转换函数遵循以下约定：
//   - 多字节整数使用大端序（网络字节序），浮点数使用 IEEE 754 格式
//   - BytesToXxx 系列要求输入长度不少于目标类型所需的字节数，
//     不足时会 panic 并提示所需与实际字节数（用于快速暴露协议解析错误）；
//     解析不可信长度时请先检查 len(data)
//   - XxxToBytes 系列总是返回固定长度的新切片

// BytesToInt16 将2字节数组转换为int16（大端序）
// 输入长度不足2字节时 panic
func BytesToInt16(data []byte) int16 {
	if len(data) < 2 {
		panic("bytesToInt16: insufficient bytes: need 2 bytes, got " + fmt.Sprint(len(data)))
	}
	return int16(binary.BigEndian.Uint16(data))
}

// BytesToUint16 将2字节数组转换为uint16（大端序）
func BytesToUint16(data []byte) uint16 {
	if len(data) < 2 {
		panic("bytesToUint16: insufficient bytes: need 2 bytes, got " + fmt.Sprint(len(data)))
	}
	return binary.BigEndian.Uint16(data)
}

// BytesToInt32 将4字节数组转换为int32（大端序）
func BytesToInt32(data []byte) int32 {
	if len(data) < 4 {
		panic("bytesToInt32: insufficient bytes: need 4 bytes, got " + fmt.Sprint(len(data)))
	}
	return int32(binary.BigEndian.Uint32(data))
}

// BytesToUint32 将4字节数组转换为uint32（大端序）
func BytesToUint32(data []byte) uint32 {
	if len(data) < 4 {
		panic("bytesToUint32: insufficient bytes: need 4 bytes, got " + fmt.Sprint(len(data)))
	}
	return binary.BigEndian.Uint32(data)
}

// BytesToInt64 将8字节数组转换为int64（大端序）
func BytesToInt64(data []byte) int64 {
	if len(data) < 8 {
		panic("bytesToInt64: insufficient bytes: need 8 bytes, got " + fmt.Sprint(len(data)))
	}
	return int64(binary.BigEndian.Uint64(data))
}

// BytesToUint64 将8字节数组转换为uint64（大端序）
func BytesToUint64(data []byte) uint64 {
	if len(data) < 8 {
		panic("bytesToUint64: insufficient bytes: need 8 bytes, got " + fmt.Sprint(len(data)))
	}
	return binary.BigEndian.Uint64(data)
}

// Float32ToBytes 将float32转换为4字节数组（IEEE 754格式）
func Float32ToBytes(val float32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, math.Float32bits(val))
	return buf
}

// BytesToFloat32 将4字节数组转换为float32（IEEE 754格式）
func BytesToFloat32(data []byte) float32 {
	if len(data) < 4 {
		panic("bytesToFloat32: insufficient bytes: need 4 bytes, got " + fmt.Sprint(len(data)))
	}
	return math.Float32frombits(binary.BigEndian.Uint32(data))
}

// Float64ToBytes 将float64转换为8字节数组（IEEE 754格式）
func Float64ToBytes(val float64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, math.Float64bits(val))
	return buf
}

// BytesToFloat64 将8字节数组转换为float64（IEEE 754格式）
func BytesToFloat64(data []byte) float64 {
	if len(data) < 8 {
		panic("bytesToFloat64: insufficient bytes: need 8 bytes, got " + fmt.Sprint(len(data)))
	}
	return math.Float64frombits(binary.BigEndian.Uint64(data))
}

// Int16ToBytes 将int16转换为2字节数组（大端序）
func Int16ToBytes(val int16) []byte {
	buf := make([]byte, 2)
	binary.BigEndian.PutUint16(buf, uint16(val))
	return buf
}

// Uint16ToBytes 将uint16转换为2字节数组（大端序）
func Uint16ToBytes(val uint16) []byte {
	buf := make([]byte, 2)
	binary.BigEndian.PutUint16(buf, val)
	return buf
}

// Int32ToBytes 将int32转换为4字节数组（大端序）
func Int32ToBytes(val int32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, uint32(val))
	return buf
}

// Uint32ToBytes 将uint32转换为4字节数组（大端序）
func Uint32ToBytes(val uint32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, val)
	return buf
}

// Int64ToBytes 将int64转换为8字节数组（大端序）
func Int64ToBytes(val int64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(val))
	return buf
}

// Uint64ToBytes 将uint64转换为8字节数组（大端序）
func Uint64ToBytes(val uint64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, val)
	return buf
}
