package sinbyte

import (
	"encoding/hex"
	"fmt"
)

// ==================== 字节编码/解码 ====================

// BytesToHex 将字节数组转换为十六进制字符串（大写）
//
// 参数：
//   data: 要转换的字节数组
//
// 返回：
//   十六进制字符串（大写）
//
// 示例：
//   BytesToHex([]byte{0x01, 0x02, 0x0A}) // 返回 "01020A"
func BytesToHex(data []byte) string {
	return hex.EncodeToString(data)
}

// HexToBytes 将十六进制字符串转换为字节数组
//
// 参数：
//   hexStr: 十六进制字符串（大小写均可）
//
// 返回：
//   字节数组，如果输入包含非法字符则返回错误
//
// 示例：
//   HexToBytes("01020A") // 返回 []byte{0x01, 0x02, 0x0A}, nil
//   HexToBytes("01020G") // 返回 nil, error
func HexToBytes(hexStr string) ([]byte, error) {
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("invalid hex string: %w", err)
	}
	return data, nil
}

// MustHexToBytes 将十六进制字符串转换为字节数组（panic on error）
// 仅在确定输入合法时使用，通常用于常量
//
// 参数：
//   hexStr: 十六进制字符串
//
// 返回：
//   字节数组
//
// Panic：
//   如果输入包含非法字符，程序会panic
//
// 示例：
//   MustHexToBytes("01020A") // 返回 []byte{0x01, 0x02, 0x0A}
//   MustHexToBytes("01020G") // panic: invalid hex string: encoding/hex: ...
func MustHexToBytes(hexStr string) []byte {
	data, err := HexToBytes(hexStr)
	if err != nil {
		panic(err)
	}
	return data
}
