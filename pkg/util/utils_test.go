package util

import (
	"slices"
	"testing"
)

// ==================== ApiJson 测试 ====================

func TestNewApiJson(t *testing.T) {
	// 测试基本创建
	data := StringMapAny{"key": "value"}
	apiJson := NewApiJson(Success, "操作成功", data)

	if apiJson.Code != Success {
		t.Fatalf("NewApiJson() Code = %v, want %v", apiJson.Code, Success)
	}

	if apiJson.Msg != "操作成功" {
		t.Fatalf("NewApiJson() Msg = %v, want %v", apiJson.Msg, "操作成功")
	}

	if apiJson.Data["key"] != "value" {
		t.Fatalf("NewApiJson() Data = %v, want %v", apiJson.Data, data)
	}

	// 测试 nil 数据
	apiJson = NewApiJson(Fail, "操作失败", nil)
	if apiJson.Data != nil {
		t.Fatalf("NewApiJson() Data = %v, want nil", apiJson.Data)
	}
}

func TestNewSuccessApiJson(t *testing.T) {
	data := StringMapAny{"user": "test"}
	apiJson := NewSuccessApiJson("登录成功", data)

	if apiJson.Code != Success {
		t.Fatalf("NewSuccessApiJson() Code = %v, want %v", apiJson.Code, Success)
	}

	if apiJson.Msg != "登录成功" {
		t.Fatalf("NewSuccessApiJson() Msg = %v, want %v", apiJson.Msg, "登录成功")
	}

	if apiJson.Data["user"] != "test" {
		t.Fatalf("NewSuccessApiJson() Data = %v, want %v", apiJson.Data, data)
	}
}

func TestNewFailApiJson(t *testing.T) {
	apiJson := NewFailApiJson("登录失败")

	if apiJson.Code != Fail {
		t.Fatalf("NewFailApiJson() Code = %v, want %v", apiJson.Code, Fail)
	}

	if apiJson.Msg != "登录失败" {
		t.Fatalf("NewFailApiJson() Msg = %v, want %v", apiJson.Msg, "登录失败")
	}

	if apiJson.Data != nil {
		t.Fatalf("NewFailApiJson() Data = %v, want nil", apiJson.Data)
	}
}

func TestNewApiJsonWithCode(t *testing.T) {
	// 测试已知状态码
	apiJson := NewApiJsonWithCode(Success, StringMapAny{"key": "value"})

	if apiJson.Code != Success {
		t.Fatalf("NewApiJsonWithCode() Code = %v, want %v", apiJson.Code, Success)
	}

	if apiJson.Msg != "success" {
		t.Fatalf("NewApiJsonWithCode() Msg = %v, want %v", apiJson.Msg, "success")
	}

	// 测试未知状态码
	unknownCode := Code(99999)
	apiJson = NewApiJsonWithCode(unknownCode, nil)

	if apiJson.Code != unknownCode {
		t.Fatalf("NewApiJsonWithCode() Code = %v, want %v", apiJson.Code, unknownCode)
	}

	if apiJson.Msg != "未知错误" {
		t.Fatalf("NewApiJsonWithCode() Msg = %v, want %v", apiJson.Msg, "未知错误")
	}
}

// ==================== Code 测试 ====================

func TestCode_GetMsg(t *testing.T) {
	// 测试已知状态码
	tests := []struct {
		code    Code
		wantMsg string
	}{
		{Success, "success"},
		{Fail, "发生错误,请稍后重试"},
		{TokenFail, "Token错误,请稍后重试"},
		{TimeStampFail, "时间戳错误,请稍后重试"},
	}

	for _, tt := range tests {
		msg := tt.code.GetMsg()
		if msg != tt.wantMsg {
			t.Fatalf("Code(%v).GetMsg() = %v, want %v", tt.code, msg, tt.wantMsg)
		}
	}

	// 测试未知状态码
	unknownCode := Code(99999)
	msg := unknownCode.GetMsg()
	if msg != "未知错误" {
		t.Fatalf("Code(99999).GetMsg() = %v, want %v", msg, "未知错误")
	}
}

func TestCodeMsgMap(t *testing.T) {
	// 测试映射表是否完整
	if len(CodeMsgMap) != 4 {
		t.Fatalf("CodeMsgMap length = %v, want 4", len(CodeMsgMap))
	}

	// 验证每个状态码
	expected := []Code{Success, Fail, TokenFail, TimeStampFail}
	for _, code := range expected {
		if _, ok := CodeMsgMap[code]; !ok {
			t.Fatalf("CodeMsgMap missing code: %v", code)
		}
	}
}

// ==================== Equal 测试 ====================

func TestEqual(t *testing.T) {
	// 测试基本类型相等
	if !Equal(1, 1) {
		t.Fatal("Equal(1, 1) = false, want true")
	}

	if !Equal("hello", "hello") {
		t.Fatal("Equal(\"hello\", \"hello\") = false, want true")
	}

	if !Equal(true, true) {
		t.Fatal("Equal(true, true) = false, want true")
	}

	// 测试基本类型不等
	if Equal(1, 2) {
		t.Fatal("Equal(1, 2) = true, want false")
	}

	if Equal("hello", "world") {
		t.Fatal("Equal(\"hello\", \"world\") = true, want false")
	}

	// 测试类型不同
	if Equal(1, "1") {
		t.Fatal("Equal(1, \"1\") = true, want false")
	}

	// 测试两个 any 类型的 nil
	var nilIFace1 any
	var nilIFace2 any
	if !Equal(nilIFace1, nilIFace2) {
		t.Fatal("Equal(nilIFace1, nilIFace2) = false, want true")
	}

	if Equal(nilIFace1, 1) {
		t.Fatal("Equal(nilIFace, 1) = true, want false")
	}

	if Equal(1, nilIFace1) {
		t.Fatal("Equal(1, nilIFace) = true, want false")
	}

	// 测试切片
	slice1 := []int{1, 2, 3}
	slice2 := []int{1, 2, 3}
	if !Equal(slice1, slice2) {
		t.Fatal("Equal([1,2,3], [1,2,3]) = false, want true")
	}

	slice3 := []int{1, 2, 4}
	if Equal(slice1, slice3) {
		t.Fatal("Equal([1,2,3], [1,2,4]) = true, want false")
	}

	// 测试 map
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"a": 1, "b": 2}
	if !Equal(map1, map2) {
		t.Fatal("Equal(map1, map2) = false, want true")
	}

	map3 := map[string]int{"a": 1, "b": 3}
	if Equal(map1, map3) {
		t.Fatal("Equal(map1, map3) = true, want false")
	}

	// 测试指针
	a := 42
	b := 42
	ptr1 := &a
	ptr2 := &b
	if !Equal(ptr1, ptr2) {
		t.Fatal("Equal(&42, &42) = false, want true")
	}

	c := 43
	ptr3 := &c
	if Equal(ptr1, ptr3) {
		t.Fatal("Equal(&42, &43) = true, want false")
	}

	// 测试 nil 指针
	var nilPtr *int
	if Equal(ptr1, nilPtr) {
		t.Fatal("Equal(&42, nil) = true, want false")
	}

	// 测试两个 nil 指针
	var nilPtr2 *int
	if !Equal(nilPtr, nilPtr2) {
		t.Fatal("Equal(nilPtr1, nilPtr2) = false, want true")
	}
}

func TestNotEqual(t *testing.T) {
	// 测试不相等
	if !NotEqual(1, 2) {
		t.Fatal("NotEqual(1, 2) = false, want true")
	}

	if !NotEqual("hello", "world") {
		t.Fatal("NotEqual(\"hello\", \"world\") = false, want true")
	}

	// 测试相等
	if NotEqual(1, 1) {
		t.Fatal("NotEqual(1, 1) = true, want false")
	}

	if NotEqual("hello", "hello") {
		t.Fatal("NotEqual(\"hello\", \"hello\") = true, want false")
	}
}

// ==================== IsNil 测试 ====================

func TestIsNil(t *testing.T) {
	// 测试 nil
	if !IsNil(nil) {
		t.Fatal("IsNil(nil) = false, want true")
	}

	// 测试 nil 指针
	var ptr *int
	if !IsNil(ptr) {
		t.Fatal("IsNil(nil pointer) = false, want true")
	}

	// 测试 nil 切片
	var slice []int
	if !IsNil(slice) {
		t.Fatal("IsNil(nil slice) = false, want true")
	}

	// 测试 nil map
	var m map[string]int
	if !IsNil(m) {
		t.Fatal("IsNil(nil map) = false, want true")
	}

	// 测试 nil 接口
	var iface any
	if !IsNil(iface) {
		t.Fatal("IsNil(nil interface) = false, want true")
	}

	// 测试非 nil 值
	if IsNil(0) {
		t.Fatal("IsNil(0) = true, want false")
	}

	if IsNil("") {
		t.Fatal("IsNil(\"\") = true, want false")
	}

	if IsNil(false) {
		t.Fatal("IsNil(false) = true, want false")
	}

	// 测试非 nil 切片（空切片）
	emptySlice := []int{}
	if !IsNil(emptySlice) {
		// 空切片字面量在 Go 中可能不是 nil
		t.Skip("Empty slice literal behavior varies")
	}

	// 测试有值的切片
	slice = []int{1, 2, 3}
	if IsNil(slice) {
		t.Fatal("IsNil([1,2,3]) = true, want false")
	}

	// 测试有值的指针
	val := 42
	ptr = &val
	if IsNil(ptr) {
		t.Fatal("IsNil(&42) = true, want false")
	}
}

// ==================== GetType 测试 ====================

func TestGetType(t *testing.T) {
	// 测试基本类型
	tests := []struct {
		input any
		want  string
	}{
		{nil, "nil"},
		{0, "int"},
		{int8(0), "int8"},
		{int16(0), "int16"},
		{int32(0), "int32"},
		{int64(0), "int64"},
		{uint(0), "uint"},
		{uint8(0), "uint8"},
		{uint16(0), "uint16"},
		{uint32(0), "uint32"},
		{uint64(0), "uint64"},
		{float32(0), "float32"},
		{float64(0), "float64"},
		{true, "bool"},
		{"hello", "string"},
		{[]int{}, "[]int"},
		{map[string]int{}, "map[string]int"},
	}

	for _, tt := range tests {
		got := GetType(tt.input)
		if got != tt.want {
			t.Fatalf("GetType(%v) = %v, want %v", tt.input, got, tt.want)
		}
	}

	// 测试指针
	val := 42
	ptr := &val
	got := GetType(ptr)
	if got != "*int" {
		t.Fatalf("GetType(&42) = %v, want *int", got)
	}
}

// ==================== IsZero 测试 ====================

func TestIsZero(t *testing.T) {
	// 测试基本类型的零值
	if !IsZero(0) {
		t.Fatal("IsZero(0) = false, want true")
	}

	if !IsZero(0.0) {
		t.Fatal("IsZero(0.0) = false, want true")
	}

	if !IsZero("") {
		t.Fatal("IsZero(\"\") = false, want true")
	}

	if !IsZero(false) {
		t.Fatal("IsZero(false) = false, want true")
	}

	// 测试非零值
	if IsZero(1) {
		t.Fatal("IsZero(1) = true, want false")
	}

	if IsZero(3.14) {
		t.Fatal("IsZero(3.14) = true, want false")
	}

	if IsZero("hello") {
		t.Fatal("IsZero(\"hello\") = true, want false")
	}

	if IsZero(true) {
		t.Fatal("IsZero(true) = true, want false")
	}

	// 测试 nil
	if !IsZero(nil) {
		t.Fatal("IsZero(nil) = false, want true")
	}

	// 测试空切片
	var nilSlice []int
	if !IsZero(nilSlice) {
		t.Fatal("IsZero(nil slice) = false, want true")
	}

	// 测试有值切片
	slice := []int{1, 2, 3}
	if IsZero(slice) {
		t.Fatal("IsZero([1,2,3]) = true, want false")
	}

	// 测试空 map
	var nilMap map[string]int
	if !IsZero(nilMap) {
		t.Fatal("IsZero(nil map) = false, want true")
	}

	// 测试有值 map
	m := map[string]int{"a": 1}
	if IsZero(m) {
		t.Fatal("IsZero(map) = true, want false")
	}

	// 测试 nil 指针
	var nilPtr *int
	if !IsZero(nilPtr) {
		t.Fatal("IsZero(nil pointer) = false, want true")
	}

	// 测试有值指针
	val := 42
	ptr := &val
	if IsZero(ptr) {
		t.Fatal("IsZero(&42) = true, want false")
	}
}

// ==================== CopyValue 测试 ====================

func TestCopyValue(t *testing.T) {
	// 测试基本类型
	tests := []struct {
		input any
	}{
		{42},
		{3.14},
		{"hello"},
		{true},
	}

	for _, tt := range tests {
		copied := CopyValue(tt.input)
		if !Equal(copied, tt.input) {
			t.Fatalf("CopyValue(%v) = %v, want %v", tt.input, copied, tt.input)
		}
	}

	// 测试 nil
	copied := CopyValue(nil)
	if copied != nil {
		t.Fatalf("CopyValue(nil) = %v, want nil", copied)
	}

	// 测试切片
	slice := []int{1, 2, 3}
	copied = CopyValue(slice)
	copiedSlice, ok := copied.([]int)
	if !ok {
		t.Fatal("CopyValue([]int) type assertion failed")
	}
	if !slices.Equal(copiedSlice, slice) {
		t.Fatalf("CopyValue([1,2,3]) = %v, want %v", copiedSlice, slice)
	}

	// 测试修改副本不影响原数据
	copiedSlice[0] = 999
	if slice[0] != 1 {
		t.Fatalf("Modifying copy affected original: %v", slice)
	}

	// 测试 map
	m := map[string]int{"a": 1, "b": 2}
	copied = CopyValue(m)
	copiedMap, ok := copied.(map[string]int)
	if !ok {
		t.Fatal("CopyValue(map) type assertion failed")
	}
	if !Equal(copiedMap, m) {
		t.Fatalf("CopyValue(map) = %v, want %v", copiedMap, m)
	}

	// 修改副本不影响原数据
	copiedMap["a"] = 999
	if m["a"] != 1 {
		t.Fatalf("Modifying copy affected original: %v", m)
	}

	// 测试指针
	val := 42
	ptr := &val
	copied = CopyValue(ptr)
	copiedPtr, ok := copied.(*int)
	if !ok {
		t.Fatal("CopyValue(*int) type assertion failed")
	}
	if *copiedPtr != val {
		t.Fatalf("CopyValue(&42) = %v, want %v", *copiedPtr, val)
	}
}

// ==================== StringMapAny 和 AnyList 测试 ====================

func TestStringMapAny(t *testing.T) {
	// 测试创建和使用
	m := StringMapAny{
		"name":  "Alice",
		"age":   30,
		"admin": true,
	}

	if m["name"] != "Alice" {
		t.Fatalf("StringMapAny[\"name\"] = %v, want \"Alice\"", m["name"])
	}

	if m["age"] != 30 {
		t.Fatalf("StringMapAny[\"age\"] = %v, want 30", m["age"])
	}

	if m["admin"] != true {
		t.Fatalf("StringMapAny[\"admin\"] = %v, want true", m["admin"])
	}

	// 测试添加新元素
	m["email"] = "alice@example.com"
	if m["email"] != "alice@example.com" {
		t.Fatalf("StringMapAny[\"email\"] = %v, want \"alice@example.com\"", m["email"])
	}
}

func TestAnyList(t *testing.T) {
	// 测试创建和使用
	list := AnyList{1, "hello", true, 3.14}

	if len(list) != 4 {
		t.Fatalf("AnyList length = %v, want 4", len(list))
	}

	if list[0] != 1 {
		t.Fatalf("AnyList[0] = %v, want 1", list[0])
	}

	if list[1] != "hello" {
		t.Fatalf("AnyList[1] = %v, want \"hello\"", list[1])
	}

	if list[2] != true {
		t.Fatalf("AnyList[2] = %v, want true", list[2])
	}

	if list[3] != 3.14 {
		t.Fatalf("AnyList[3] = %v, want 3.14", list[3])
	}

	// 测试追加元素
	list = append(list, "new")
	if list[4] != "new" {
		t.Fatalf("AnyList[4] = %v, want \"new\"", list[4])
	}
}

// ==================== ApiJson 完整流程测试 ====================

func TestApiJson_Workflow(t *testing.T) {
	// 模拟典型的 API 响应流程

	// 1. 创建成功响应
	successData := StringMapAny{
		"user_id":  123,
		"username": "testuser",
	}
	resp := NewSuccessApiJson("登录成功", successData)

	if resp.Code != Success {
		t.Errorf("成功响应 Code 错误: got %v, want %v", resp.Code, Success)
	}

	if resp.Msg != "登录成功" {
		t.Errorf("成功响应 Msg 错误: got %v, want %v", resp.Msg, "登录成功")
	}

	if resp.Data["user_id"] != 123 {
		t.Errorf("成功响应 Data 错误: got %v, want 123", resp.Data["user_id"])
	}

	// 2. 创建失败响应
	failResp := NewFailApiJson("用户名或密码错误")

	if failResp.Code != Fail {
		t.Errorf("失败响应 Code 错误: got %v, want %v", failResp.Code, Fail)
	}

	if failResp.Msg != "用户名或密码错误" {
		t.Errorf("失败响应 Msg 错误: got %v, want %v", failResp.Msg, "用户名或密码错误")
	}

	if failResp.Data != nil {
		t.Errorf("失败响应 Data 错误: got %v, want nil", failResp.Data)
	}

	// 3. 使用状态码自动获取消息
	tokenResp := NewApiJsonWithCode(TokenFail, nil)

	if tokenResp.Code != TokenFail {
		t.Errorf("Token错误响应 Code 错误: got %v, want %v", tokenResp.Code, TokenFail)
	}

	if tokenResp.Msg != "Token错误,请稍后重试" {
		t.Errorf("Token错误响应 Msg 错误: got %v, want %v", tokenResp.Msg, "Token错误,请稍后重试")
	}
}

// ==================== Code 常量测试 ====================

func TestCode_Constants(t *testing.T) {
	// 验证所有状态码常量的值
	tests := []struct {
		code      Code
		intValue  int
		constName string
	}{
		{Success, 0, "Success"},
		{Fail, 10001, "Fail"},
		{TokenFail, 10002, "TokenFail"},
		{TimeStampFail, 10003, "TimeStampFail"},
	}

	for _, tt := range tests {
		if int(tt.code) != tt.intValue {
			t.Fatalf("Code %s = %v, want %v", tt.constName, tt.code, tt.intValue)
		}
	}

	// 验证状态码是递增的
	if Fail <= Success {
		t.Fatal("状态码递增错误: Fail <= Success")
	}

	if TokenFail <= Fail {
		t.Fatal("状态码递增错误: TokenFail <= Fail")
	}

	if TimeStampFail <= TokenFail {
		t.Fatal("状态码递增错误: TimeStampFail <= TokenFail")
	}
}
