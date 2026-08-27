package slice

import (
	"testing"
)

// TestFind 测试 Find 函数
func TestFind(t *testing.T) {
	// 测试字符串切片
	strSlice := []string{"apple", "banana", "cherry"}
	idx, found := Find(strSlice, "banana")
	if !found || idx != 1 {
		t.Fatalf("Find(strSlice, \"banana\") = (%v, %v), want (1, true)", idx, found)
	}

	idx, found = Find(strSlice, "orange")
	if found || idx != -1 {
		t.Fatalf("Find(strSlice, \"orange\") = (%v, %v), want (-1, false)", idx, found)
	}

	// 测试整数切片
	intSlice := []int{10, 20, 30, 40}
	idx, found = Find(intSlice, 30)
	if !found || idx != 2 {
		t.Fatalf("Find(intSlice, 30) = (%v, %v), want (2, true)", idx, found)
	}

	idx, found = Find(intSlice, 50)
	if found || idx != -1 {
		t.Fatalf("Find(intSlice, 50) = (%v, %v), want (-1, false)", idx, found)
	}

	// 测试空切片
	emptySlice := []string{}
	idx, found = Find(emptySlice, "test")
	if found || idx != -1 {
		t.Fatalf("Find(emptySlice, \"test\") = (%v, %v), want (-1, false)", idx, found)
	}
}

// TestExist 测试 Exist 函数
func TestExist(t *testing.T) {
	// 测试字符串切片
	strSlice := []string{"apple", "banana", "cherry"}
	if !Exist(strSlice, "banana") {
		t.Fatalf("Exist(strSlice, \"banana\") = false, want true")
	}

	if Exist(strSlice, "orange") {
		t.Fatalf("Exist(strSlice, \"orange\") = true, want false")
	}

	// 测试整数切片
	intSlice := []int{10, 20, 30, 40}
	if !Exist(intSlice, 30) {
		t.Fatalf("Exist(intSlice, 30) = false, want true")
	}

	if Exist(intSlice, 50) {
		t.Fatalf("Exist(intSlice, 50) = true, want false")
	}
}

// TestContains 测试 Contains 函数
func TestContains(t *testing.T) {
	strSlice := []string{"apple", "banana", "cherry"}
	if !Contains(strSlice, "banana") {
		t.Fatalf("Contains(strSlice, \"banana\") = false, want true")
	}

	if Contains(strSlice, "orange") {
		t.Fatalf("Contains(strSlice, \"orange\") = true, want false")
	}
}

// TestIndexOf 测试 IndexOf 函数
func TestIndexOf(t *testing.T) {
	strSlice := []string{"apple", "banana", "cherry"}
	idx := IndexOf(strSlice, "banana")
	if idx != 1 {
		t.Fatalf("IndexOf(strSlice, \"banana\") = %v, want 1", idx)
	}

	idx = IndexOf(strSlice, "orange")
	if idx != -1 {
		t.Fatalf("IndexOf(strSlice, \"orange\") = %v, want -1", idx)
	}
}

// TestSliceEqual 测试 SliceEqual 函数
func TestSliceEqual(t *testing.T) {
	// 测试相等的切片
	a := []string{"apple", "banana", "cherry"}
	b := []string{"apple", "banana", "cherry"}
	if !SliceEqual(a, b) {
		t.Fatalf("SliceEqual(a, b) = false, want true")
	}

	// 测试不相等的切片
	c := []string{"apple", "banana", "orange"}
	if SliceEqual(a, c) {
		t.Fatalf("SliceEqual(a, c) = true, want false")
	}

	// 测试长度不同的切片
	d := []string{"apple", "banana"}
	if SliceEqual(a, d) {
		t.Fatalf("SliceEqual(a, d) = true, want false")
	}

	// 测试 nil 切片
	var e []string
	var f []string
	if !SliceEqual(e, f) {
		t.Fatalf("SliceEqual(nil, nil) = false, want true")
	}

	g := []string{"apple"}
	if SliceEqual(e, g) {
		t.Fatalf("SliceEqual(nil, g) = true, want false")
	}

	// 测试整数切片
	h := []int{1, 2, 3}
	i := []int{1, 2, 3}
	if !SliceEqual(h, i) {
		t.Fatalf("SliceEqual(h, i) = false, want true")
	}
}

// TestReverse 测试 Reverse 函数
func TestReverse(t *testing.T) {
	// 测试字符串切片
	strSlice := []string{"apple", "banana", "cherry"}
	Reverse(strSlice)
	expected := []string{"cherry", "banana", "apple"}
	if !SliceEqual(strSlice, expected) {
		t.Fatalf("Reverse(strSlice) = %v, want %v", strSlice, expected)
	}

	// 测试整数切片
	intSlice := []int{1, 2, 3, 4, 5}
	Reverse(intSlice)
	expectedInt := []int{5, 4, 3, 2, 1}
	if !SliceEqual(intSlice, expectedInt) {
		t.Fatalf("Reverse(intSlice) = %v, want %v", intSlice, expectedInt)
	}

	// 测试空切片
	emptySlice := []string{}
	Reverse(emptySlice)
	if len(emptySlice) != 0 {
		t.Fatalf("Reverse(emptySlice) length = %v, want 0", len(emptySlice))
	}

	// 测试奇数长度切片
	oddSlice := []int{1, 2, 3}
	Reverse(oddSlice)
	expectedOdd := []int{3, 2, 1}
	if !SliceEqual(oddSlice, expectedOdd) {
		t.Fatalf("Reverse(oddSlice) = %v, want %v", oddSlice, expectedOdd)
	}
}

// TestUnique 测试 Unique 函数
func TestUnique(t *testing.T) {
	// 测试字符串切片去重
	strSlice := []string{"apple", "banana", "apple", "cherry", "banana"}
	result := Unique(strSlice)
	expected := []string{"apple", "banana", "cherry"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Unique(strSlice) = %v, want %v", result, expected)
	}

	// 测试整数切片去重
	intSlice := []int{1, 2, 2, 3, 1, 4}
	resultInt := Unique(intSlice)
	expectedInt := []int{1, 2, 3, 4}
	if !SliceEqual(resultInt, expectedInt) {
		t.Fatalf("Unique(intSlice) = %v, want %v", resultInt, expectedInt)
	}

	// 测试空切片
	emptySlice := []string{}
	resultEmpty := Unique(emptySlice)
	if len(resultEmpty) != 0 {
		t.Fatalf("Unique(emptySlice) length = %v, want 0", len(resultEmpty))
	}

	// 测试无重复元素切片
	noDupSlice := []string{"a", "b", "c"}
	resultNoDup := Unique(noDupSlice)
	if !SliceEqual(resultNoDup, noDupSlice) {
		t.Fatalf("Unique(noDupSlice) = %v, want %v", resultNoDup, noDupSlice)
	}
}

// TestRemove 测试 Remove 函数
func TestRemove(t *testing.T) {
	// 测试移除中间元素
	strSlice1 := []string{"apple", "banana", "cherry"}
	result := Remove(strSlice1, 1)
	expected := []string{"apple", "cherry"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Remove(strSlice, 1) = %v, want %v", result, expected)
	}

	// 测试移除第一个元素
	strSlice2 := []string{"apple", "banana", "cherry"}
	result = Remove(strSlice2, 0)
	expected = []string{"banana", "cherry"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Remove(strSlice, 0) = %v, want %v", result, expected)
	}

	// 测试移除最后一个元素
	strSlice3 := []string{"apple", "banana", "cherry"}
	result = Remove(strSlice3, 2)
	expected = []string{"apple", "banana"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Remove(strSlice, 2) = %v, want %v", result, expected)
	}

	// 测试无效索引
	strSlice4 := []string{"apple", "banana", "cherry"}
	result = Remove(strSlice4, -1)
	if !SliceEqual(result, strSlice4) {
		t.Fatalf("Remove(strSlice, -1) = %v, want %v", result, strSlice4)
	}

	strSlice5 := []string{"apple", "banana", "cherry"}
	result = Remove(strSlice5, 10)
	if !SliceEqual(result, strSlice5) {
		t.Fatalf("Remove(strSlice, 10) = %v, want %v", result, strSlice5)
	}
}

// TestRemoveAll 测试 RemoveAll 函数
func TestRemoveAll(t *testing.T) {
	// 测试移除所有匹配的元素
	strSlice := []string{"apple", "banana", "apple", "cherry", "banana"}
	result := RemoveAll(strSlice, "apple")
	expected := []string{"banana", "cherry", "banana"}
	if !SliceEqual(result, expected) {
		t.Fatalf("RemoveAll(strSlice, \"apple\") = %v, want %v", result, expected)
	}

	// 测试移除不存在的元素
	result = RemoveAll(strSlice, "orange")
	if !SliceEqual(result, strSlice) {
		t.Fatalf("RemoveAll(strSlice, \"orange\") = %v, want %v", result, strSlice)
	}

	// 测试整数切片
	intSlice := []int{1, 2, 3, 2, 4, 2}
	resultInt := RemoveAll(intSlice, 2)
	expectedInt := []int{1, 3, 4}
	if !SliceEqual(resultInt, expectedInt) {
		t.Fatalf("RemoveAll(intSlice, 2) = %v, want %v", resultInt, expectedInt)
	}
}

// TestFilter 测试 Filter 函数
func TestFilter(t *testing.T) {
	// 测试过滤偶数
	intSlice := []int{1, 2, 3, 4, 5, 6}
	result := Filter(intSlice, func(x int) bool {
		return x%2 == 0
	})
	expected := []int{2, 4, 6}
	if !SliceEqual(result, expected) {
		t.Fatalf("Filter(intSlice, even) = %v, want %v", result, expected)
	}

	// 测试过滤字符串长度
	strSlice := []string{"a", "ab", "abc", "abcd"}
	resultStr := Filter(strSlice, func(s string) bool {
		return len(s) >= 3
	})
	expectedStr := []string{"abc", "abcd"}
	if !SliceEqual(resultStr, expectedStr) {
		t.Fatalf("Filter(strSlice, len>=3) = %v, want %v", resultStr, expectedStr)
	}

	// 测试过滤所有元素
	resultEmpty := Filter(intSlice, func(x int) bool {
		return x > 10
	})
	if len(resultEmpty) != 0 {
		t.Fatalf("Filter(intSlice, x>10) length = %v, want 0", len(resultEmpty))
	}
}

// TestMap 测试 Map 函数
func TestMap(t *testing.T) {
	// 测试整数翻倍
	intSlice := []int{1, 2, 3, 4, 5}
	result := Map(intSlice, func(x int) int {
		return x * 2
	})
	expected := []int{2, 4, 6, 8, 10}
	if !SliceEqual(result, expected) {
		t.Fatalf("Map(intSlice, x*2) = %v, want %v", result, expected)
	}

	// 测试字符串长度
	strSlice := []string{"a", "ab", "abc"}
	resultStr := Map(strSlice, func(s string) int {
		return len(s)
	})
	expectedStr := []int{1, 2, 3}
	if !SliceEqual(resultStr, expectedStr) {
		t.Fatalf("Map(strSlice, len) = %v, want %v", resultStr, expectedStr)
	}

	// 测试类型转换
	intSlice2 := []int{1, 2, 3}
	resultStr2 := Map(intSlice2, func(x int) string {
		return string(rune('0' + x))
	})
	expectedStr2 := []string{"1", "2", "3"}
	if !SliceEqual(resultStr2, expectedStr2) {
		t.Fatalf("Map(intSlice, to_string) = %v, want %v", resultStr2, expectedStr2)
	}
}

// TestReduce 测试 Reduce 函数
func TestReduce(t *testing.T) {
	// 测试求和
	intSlice := []int{1, 2, 3, 4, 5}
	result := Reduce(intSlice, 0, func(acc, val int) int {
		return acc + val
	})
	if result != 15 {
		t.Fatalf("Reduce(intSlice, sum) = %v, want 15", result)
	}

	// 测试求积
	result = Reduce(intSlice, 1, func(acc, val int) int {
		return acc * val
	})
	if result != 120 {
		t.Fatalf("Reduce(intSlice, product) = %v, want 120", result)
	}

	// 测试字符串拼接
	strSlice := []string{"a", "b", "c"}
	resultStr := Reduce(strSlice, "", func(acc, val string) string {
		return acc + val
	})
	if resultStr != "abc" {
		t.Fatalf("Reduce(strSlice, concat) = %v, want \"abc\"", resultStr)
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Reduce(emptySlice, 10, func(acc, val int) int {
		return acc + val
	})
	if resultEmpty != 10 {
		t.Fatalf("Reduce(emptySlice, 10) = %v, want 10", resultEmpty)
	}
}

// TestMerge 测试 Merge 函数
func TestMerge(t *testing.T) {
	// 测试合并两个切片
	a := []string{"a", "b"}
	b := []string{"c", "d"}
	result := Merge(a, b)
	expected := []string{"a", "b", "c", "d"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Merge(a, b) = %v, want %v", result, expected)
	}

	// 测试合并多个切片
	c := []string{"e"}
	result = Merge(a, b, c)
	expected = []string{"a", "b", "c", "d", "e"}
	if !SliceEqual(result, expected) {
		t.Fatalf("Merge(a, b, c) = %v, want %v", result, expected)
	}

	// 测试合并空切片
	empty := []string{}
	result = Merge(a, empty)
	if !SliceEqual(result, a) {
		t.Fatalf("Merge(a, empty) = %v, want %v", result, a)
	}

	// 测试整数切片
	intA := []int{1, 2}
	intB := []int{3, 4}
	resultInt := Merge(intA, intB)
	expectedInt := []int{1, 2, 3, 4}
	if !SliceEqual(resultInt, expectedInt) {
		t.Fatalf("Merge(intA, intB) = %v, want %v", resultInt, expectedInt)
	}
}

// TestChunk 测试 Chunk 函数
func TestChunk(t *testing.T) {
	// 测试分块
	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	result := Chunk(slice, 3)
	if len(result) != 3 {
		t.Fatalf("Chunk(slice, 3) length = %v, want 3", len(result))
	}
	expected := [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if len(result) != len(expected) {
		t.Fatalf("Chunk(slice, 3) = %v, want %v", result, expected)
	}
	for i := range result {
		if !SliceEqual(result[i], expected[i]) {
			t.Fatalf("Chunk(slice, 3)[%d] = %v, want %v", i, result[i], expected[i])
		}
	}

	// 测试不均匀分块
	result = Chunk(slice, 4)
	if len(result) != 3 {
		t.Fatalf("Chunk(slice, 4) length = %v, want 3", len(result))
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Chunk(emptySlice, 3)
	if len(resultEmpty) != 0 {
		t.Fatalf("Chunk(emptySlice, 3) length = %v, want 0", len(resultEmpty))
	}

	// 测试无效大小
	resultInvalid := Chunk(slice, 0)
	if len(resultInvalid) != 0 {
		t.Fatalf("Chunk(slice, 0) length = %v, want 0", len(resultInvalid))
	}

	resultInvalid2 := Chunk(slice, -1)
	if len(resultInvalid2) != 0 {
		t.Fatalf("Chunk(slice, -1) length = %v, want 0", len(resultInvalid2))
	}
}

// TestSum 测试 Sum 函数
func TestSum(t *testing.T) {
	// 测试整数求和
	intSlice := []int{1, 2, 3, 4, 5}
	result := Sum(intSlice)
	if result != 15 {
		t.Fatalf("Sum(intSlice) = %v, want 15", result)
	}

	// 测试浮点数求和
	floatSlice := []float64{1.5, 2.5, 3.0}
	resultFloat := Sum(floatSlice)
	if resultFloat != 7.0 {
		t.Fatalf("Sum(floatSlice) = %v, want 7.0", resultFloat)
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Sum(emptySlice)
	if resultEmpty != 0 {
		t.Fatalf("Sum(emptySlice) = %v, want 0", resultEmpty)
	}
}

// TestMax 测试 Max 函数
func TestMax(t *testing.T) {
	// 测试整数最大值
	intSlice := []int{3, 1, 4, 1, 5, 9, 2, 6}
	result := Max(intSlice)
	if result != 9 {
		t.Fatalf("Max(intSlice) = %v, want 9", result)
	}

	// 测试浮点数最大值
	floatSlice := []float64{3.5, 1.2, 4.8, 2.1}
	resultFloat := Max(floatSlice)
	if resultFloat != 4.8 {
		t.Fatalf("Max(floatSlice) = %v, want 4.8", resultFloat)
	}

	// 测试单个元素
	singleSlice := []int{42}
	resultSingle := Max(singleSlice)
	if resultSingle != 42 {
		t.Fatalf("Max(singleSlice) = %v, want 42", resultSingle)
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Max(emptySlice)
	if resultEmpty != 0 {
		t.Fatalf("Max(emptySlice) = %v, want 0", resultEmpty)
	}
}

// TestMin 测试 Min 函数
func TestMin(t *testing.T) {
	// 测试整数最小值
	intSlice := []int{3, 1, 4, 1, 5, 9, 2, 6}
	result := Min(intSlice)
	if result != 1 {
		t.Fatalf("Min(intSlice) = %v, want 1", result)
	}

	// 测试浮点数最小值
	floatSlice := []float64{3.5, 1.2, 4.8, 2.1}
	resultFloat := Min(floatSlice)
	if resultFloat != 1.2 {
		t.Fatalf("Min(floatSlice) = %v, want 1.2", resultFloat)
	}

	// 测试单个元素
	singleSlice := []int{42}
	resultSingle := Min(singleSlice)
	if resultSingle != 42 {
		t.Fatalf("Min(singleSlice) = %v, want 42", resultSingle)
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Min(emptySlice)
	if resultEmpty != 0 {
		t.Fatalf("Min(emptySlice) = %v, want 0", resultEmpty)
	}
}

// TestCount 测试 Count 函数
func TestCount(t *testing.T) {
	// 测试统计偶数个数
	intSlice := []int{1, 2, 3, 4, 5, 6}
	result := Count(intSlice, func(x int) bool {
		return x%2 == 0
	})
	if result != 3 {
		t.Fatalf("Count(intSlice, even) = %v, want 3", result)
	}

	// 测试统计大于某个值的个数
	result = Count(intSlice, func(x int) bool {
		return x > 3
	})
	if result != 3 {
		t.Fatalf("Count(intSlice, x>3) = %v, want 3", result)
	}

	// 测试字符串长度统计
	strSlice := []string{"a", "ab", "abc", "abcd"}
	resultStr := Count(strSlice, func(s string) bool {
		return len(s) >= 3
	})
	if resultStr != 2 {
		t.Fatalf("Count(strSlice, len>=3) = %v, want 2", resultStr)
	}
}

// TestAny 测试 Any 函数
func TestAny(t *testing.T) {
	// 测试是否有偶数
	intSlice := []int{1, 3, 5, 7, 8}
	result := Any(intSlice, func(x int) bool {
		return x%2 == 0
	})
	if !result {
		t.Fatalf("Any(intSlice, even) = false, want true")
	}

	// 测试是否有大于10的数
	result = Any(intSlice, func(x int) bool {
		return x > 10
	})
	if result {
		t.Fatalf("Any(intSlice, x>10) = true, want false")
	}

	// 测试空切片
	emptySlice := []int{}
	resultEmpty := Any(emptySlice, func(x int) bool {
		return true
	})
	if resultEmpty {
		t.Fatalf("Any(emptySlice, true) = true, want false")
	}
}

// TestAll 测试 All 函数
func TestAll(t *testing.T) {
	// 测试是否都为正数
	intSlice := []int{1, 2, 3, 4, 5}
	result := All(intSlice, func(x int) bool {
		return x > 0
	})
	if !result {
		t.Fatalf("All(intSlice, x>0) = false, want true")
	}

	// 测试是否都为偶数
	result = All(intSlice, func(x int) bool {
		return x%2 == 0
	})
	if result {
		t.Fatalf("All(intSlice, even) = true, want false")
	}

	// 测试空切片（应该返回 true）
	emptySlice := []int{}
	resultEmpty := All(emptySlice, func(x int) bool {
		return true
	})
	if !resultEmpty {
		t.Fatalf("All(emptySlice, true) = false, want true")
	}
}

// TestFindString 测试 FindString 函数（向后兼容）
func TestFindString(t *testing.T) {
	strSlice := []string{"apple", "banana", "cherry"}
	idx, found := FindString(strSlice, "banana")
	if !found || idx != 1 {
		t.Fatalf("FindString(strSlice, \"banana\") = (%v, %v), want (1, true)", idx, found)
	}

	idx, found = FindString(strSlice, "orange")
	if found || idx != -1 {
		t.Fatalf("FindString(strSlice, \"orange\") = (%v, %v), want (-1, false)", idx, found)
	}
}

// TestStringSliceEqual 测试 StringSliceEqual 函数（向后兼容）
func TestStringSliceEqual(t *testing.T) {
	a := []string{"apple", "banana", "cherry"}
	b := []string{"apple", "banana", "cherry"}
	if !StringSliceEqual(a, b) {
		t.Fatalf("StringSliceEqual(a, b) = false, want true")
	}

	c := []string{"apple", "banana", "orange"}
	if StringSliceEqual(a, c) {
		t.Fatalf("StringSliceEqual(a, c) = true, want false")
	}
}
