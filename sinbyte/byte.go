// Package byte 提供字节数组处理相关功能
package sinbyte

// ==================== 字节数组基本操作 ====================

// ReverseBytes 反转字节数组（原地修改）
// 原地修改输入切片，不返回新切片，节省内存分配
//
// 参数：
//   data: 要反转的字节数组
//
// 示例：
//   data := []byte{1, 2, 3}
//   byte.ReverseBytes(data)
//   // data 现在是 []byte{3, 2, 1}
func ReverseBytes(data []byte) {
	if len(data) <= 1 {
		return
	}

	for i, j := 0, len(data)-1; i < j; i, j = i+1, j-1 {
		data[i], data[j] = data[j], data[i]
	}
}

// IsBytesEmpty 检查字节数组是否为空
// 注意：nil 切片和空切片都返回 true
//
// 参数：
//   data: 要检查的字节数组
//
// 返回：
//   如果字节数组为 nil 或长度为 0，返回 true
func IsBytesEmpty(data []byte) bool {
	return len(data) == 0
}

// BytesEqual 比较两个字节数组是否相等
// 逐字节顺序比较，遇到首个不相等的字节立即返回 false
//
// 参数：
//   a: 第一个字节数组
//   b: 第二个字节数组
//
// 返回：
//   如果两个字节数组长度相同且每个字节都相等，返回 true
//
// 安全性：
//   本函数为普通比较（短路返回，非常量时间），仅适用于一般数据判等；
//   比较密码、密钥、MAC 等敏感数据时，请使用 crypto/subtle.ConstantTimeCompare
//   以防范时序攻击
func BytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CloneBytes 克隆字节数组（返回深拷贝）
// 创建一个新的字节数组，复制原数组的所有内容
//
// 参数：
//   data: 要克隆的字节数组
//
// 返回：
//   新的字节数组，包含原数组的所有内容；
//   nil 或空输入返回空切片（非 nil），长度为 0
//
// 用途：
//   当需要保留原始数据不被修改时使用；
//   修改克隆结果不会影响原数组
func CloneBytes(data []byte) []byte {
	if len(data) == 0 {
		return []byte{}
	}
	clone := make([]byte, len(data))
	copy(clone, data)
	return clone
}
