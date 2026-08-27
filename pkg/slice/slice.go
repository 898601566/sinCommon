package slice

import "cmp"

// Find 在切片中查找元素的下标（泛型版本）
// 如果找到返回索引和 true，否则返回 -1 和 false
func Find[T comparable](slice []T, val T) (int, bool) {
	for i, item := range slice {
		if item == val {
			return i, true
		}
	}
	return -1, false
}

// Exist 检测元素是否在切片中（泛型版本）
func Exist[T comparable](slice []T, val T) bool {
	_, ok := Find(slice, val)
	return ok
}

// Contains 检测切片是否包含某个元素（泛型版本，Exist 的别名）
func Contains[T comparable](slice []T, val T) bool {
	return Exist(slice, val)
}

// IndexOf 获取元素在切片中的索引（泛型版本，Find 的别名）
// 如果未找到返回 -1
func IndexOf[T comparable](slice []T, val T) int {
	idx, _ := Find(slice, val)
	return idx
}

// SliceEqual 判断两个切片是否完全相等（泛型版本）
func SliceEqual[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}

	if (a == nil) != (b == nil) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// Reverse 反转切片（泛型版本，原地修改）
func Reverse[T any](slice []T) {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
}

// Unique 去重，返回去重后的新切片（泛型版本）
func Unique[T comparable](slice []T) []T {
	result := make([]T, 0, len(slice))
	seen := make(map[T]struct{})

	for _, item := range slice {
		if _, exists := seen[item]; !exists {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}

	return result
}

// Remove 从切片中移除指定索引的元素（泛型版本，返回新切片）
func Remove[T any](slice []T, index int) []T {
	if index < 0 || index >= len(slice) {
		return slice
	}
	return append(slice[:index], slice[index+1:]...)
}

// RemoveAll 从切片中移除所有匹配的元素（泛型版本）
func RemoveAll[T comparable](slice []T, val T) []T {
	result := make([]T, 0, len(slice))
	for _, item := range slice {
		if item != val {
			result = append(result, item)
		}
	}
	return result
}

// Filter 过滤切片，返回满足条件的新切片（泛型版本）
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, item := range slice {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

// Map 映射切片，对每个元素应用转换函数（泛型版本）
func Map[T any, U any](slice []T, mapper func(T) U) []U {
	result := make([]U, len(slice))
	for i, item := range slice {
		result[i] = mapper(item)
	}
	return result
}

// Reduce 归约切片，将切片元素归约为单个值（泛型版本）
func Reduce[T any, U any](slice []T, initial U, reducer func(U, T) U) U {
	result := initial
	for _, item := range slice {
		result = reducer(result, item)
	}
	return result
}

// Merge 合并多个切片为一个切片（泛型版本）
func Merge[T any](slices ...[]T) []T {
	// 计算总长度
	totalLen := 0
	for _, s := range slices {
		totalLen += len(s)
	}

	// 预分配容量
	result := make([]T, 0, totalLen)
	for _, s := range slices {
		result = append(result, s...)
	}
	return result
}

// Chunk 将切片分块，每块指定大小（泛型版本）
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return [][]T{}
	}

	result := make([][]T, 0, (len(slice)+size-1)/size)
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		result = append(result, slice[i:end])
	}
	return result
}

// Sum 计算切片中所有元素的和（泛型版本，支持整数和浮点数）
func Sum[T cmp.Ordered](slice []T) T {
	var result T
	for _, item := range slice {
		result += item
	}
	return result
}

// Max 获取切片中的最大值（泛型版本）
func Max[T cmp.Ordered](slice []T) T {
	if len(slice) == 0 {
		var zero T
		return zero
	}

	max := slice[0]
	for _, item := range slice[1:] {
		if item > max {
			max = item
		}
	}
	return max
}

// Min 获取切片中的最小值（泛型版本）
func Min[T cmp.Ordered](slice []T) T {
	if len(slice) == 0 {
		var zero T
		return zero
	}

	min := slice[0]
	for _, item := range slice[1:] {
		if item < min {
			min = item
		}
	}
	return min
}

// Count 统计切片中满足条件的元素个数（泛型版本）
func Count[T any](slice []T, predicate func(T) bool) int {
	count := 0
	for _, item := range slice {
		if predicate(item) {
			count++
		}
	}
	return count
}

// Any 检查切片中是否有任意元素满足条件（泛型版本）
func Any[T any](slice []T, predicate func(T) bool) bool {
	for _, item := range slice {
		if predicate(item) {
			return true
		}
	}
	return false
}

// All 检查切片中是否所有元素都满足条件（泛型版本）
func All[T any](slice []T, predicate func(T) bool) bool {
	for _, item := range slice {
		if !predicate(item) {
			return false
		}
	}
	return true
}

// --- 向后兼容的函数（保持原有 API） ---

// FindString 字符串切片里查找字符串的下标（向后兼容）
func FindString(slice []string, val string) (int, bool) {
	return Find(slice, val)
}

// StringSliceEqual 判断字符串切片是否完全相等（向后兼容）
func StringSliceEqual(a, b []string) bool {
	return SliceEqual(a, b)
}

