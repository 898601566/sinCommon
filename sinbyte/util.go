package sinbyte

// ==================== 字节分割和拼接 ====================

// SplitBytes 按指定大小分割字节数组
//
// 参数：
//   data: 要分割的字节数组
//   chunkSize: 每块的大小（字节数）
//
// 返回：
//   分割后的字节数组切片，最后一块可能小于chunkSize；
//   chunkSize <= 0 或空数据时返回空结果（防御式设计，不 panic）
//
// 示例：
//   SplitBytes([]byte{1,2,3,4,5}, 2) // 返回 [][]byte{{1,2}, {3,4}, {5}}
func SplitBytes(data []byte, chunkSize int) [][]byte {
	if chunkSize <= 0 || len(data) == 0 {
		return [][]byte{}
	}

	var chunks [][]byte
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunks = append(chunks, data[i:end])
	}
	return chunks
}

// ConcatBytes 拼接多个字节数组
//
// 参数：
//   data: 要拼接的字节数组（可变参数）
//
// 返回：
//   拼接后的新字节数组
//
// 示例：
//   ConcatBytes([]byte{1,2}, []byte{3,4}, []byte{5})
//   // 返回 []byte{1,2,3,4,5}
func ConcatBytes(data ...[]byte) []byte {
	if len(data) == 0 {
		return []byte{}
	}

	// 预分配容量，提高性能
	totalLen := 0
	for _, d := range data {
		totalLen += len(d)
	}

	result := make([]byte, 0, totalLen)
	for _, d := range data {
		result = append(result, d...)
	}
	return result
}

// ==================== 字节查找和统计 ====================

// IndexByte 查找字节在数组中第一次出现的位置
//
// 参数：
//   data: 要搜索的字节数组
//   target: 要查找的目标字节
//
// 返回：
//   目标字节第一次出现的索引，如果未找到返回 -1
//
// 示例：
//   IndexByte([]byte{1,2,3,2,1}, 2) // 返回 1
//   IndexByte([]byte{1,2,3}, 4)     // 返回 -1
func IndexByte(data []byte, target byte) int {
	for i, b := range data {
		if b == target {
			return i
		}
	}
	return -1
}

// LastIndexByte 查找字节在数组中最后一次出现的位置
//
// 参数：
//   data: 要搜索的字节数组
//   target: 要查找的目标字节
//
// 返回：
//   目标字节最后一次出现的索引，如果未找到返回 -1
//
// 示例：
//   LastIndexByte([]byte{1,2,3,2,1}, 2) // 返回 3
//   LastIndexByte([]byte{1,2,3}, 4)     // 返回 -1
func LastIndexByte(data []byte, target byte) int {
	for i := len(data) - 1; i >= 0; i-- {
		if data[i] == target {
			return i
		}
	}
	return -1
}

// CountBytes 统计字节在数组中出现的次数
//
// 参数：
//   data: 要统计的字节数组
//   target: 要统计的目标字节
//
// 返回：
//   目标字节出现的次数
//
// 示例：
//   CountBytes([]byte{1,2,3,2,1}, 2) // 返回 2
//   CountBytes([]byte{1,2,3}, 4)     // 返回 0
func CountBytes(data []byte, target byte) int {
	count := 0
	for _, b := range data {
		if b == target {
			count++
		}
	}
	return count
}

// ==================== 字节填充和修剪 ====================

// PadLeft 左侧填充字节到指定长度
//
// 参数：
//   data: 原始字节数组
//   length: 目标长度
//   padByte: 填充用的字节
//
// 返回：
//   填充后的新字节数组
//
// 示例：
//   PadLeft([]byte{1,2}, 4, 0x00) // 返回 []byte{0x00, 0x00, 1, 2}
func PadLeft(data []byte, length int, padByte byte) []byte {
	if len(data) >= length {
		return data
	}

	padLen := length - len(data)
	padded := make([]byte, length)
	for i := 0; i < padLen; i++ {
		padded[i] = padByte
	}
	copy(padded[padLen:], data)
	return padded
}

// PadRight 右侧填充字节到指定长度
//
// 参数：
//   data: 原始字节数组
//   length: 目标长度
//   padByte: 填充用的字节
//
// 返回：
//   填充后的新字节数组
//
// 示例：
//   PadRight([]byte{1,2}, 4, 0x00) // 返回 []byte{1, 2, 0x00, 0x00}
func PadRight(data []byte, length int, padByte byte) []byte {
	if len(data) >= length {
		return data
	}

	padded := make([]byte, length)
	copy(padded, data)
	for i := len(data); i < length; i++ {
		padded[i] = padByte
	}
	return padded
}

// TrimLeft 左侧修剪指定字节
//
// 参数：
//   data: 原始字节数组
//   cutset: 要修剪的字节
//
// 返回：
//   修剪后的新字节数组
//
// 示例：
//   TrimLeft([]byte{0x00, 0x00, 1, 2}, 0x00) // 返回 []byte{1, 2}
func TrimLeft(data []byte, cutset byte) []byte {
	for i, b := range data {
		if b != cutset {
			return data[i:]
		}
	}
	return []byte{}
}

// TrimRight 右侧修剪指定字节
//
// 参数：
//   data: 原始字节数组
//   cutset: 要修剪的字节
//
// 返回：
//   修剪后的新字节数组
//
// 示例：
//   TrimRight([]byte{1, 2, 0x00, 0x00}, 0x00) // 返回 []byte{1, 2}
func TrimRight(data []byte, cutset byte) []byte {
	for i := len(data) - 1; i >= 0; i-- {
		if data[i] != cutset {
			return data[:i+1]
		}
	}
	return []byte{}
}

// Trim 左右两侧修剪指定字节
//
// 参数：
//   data: 原始字节数组
//   cutset: 要修剪的字节
//
// 返回：
//   修剪后的新字节数组
//
// 示例：
//   Trim([]byte{0x00, 0x00, 1, 2, 0x00}, 0x00) // 返回 []byte{1, 2}
func Trim(data []byte, cutset byte) []byte {
	return TrimRight(TrimLeft(data, cutset), cutset)
}
