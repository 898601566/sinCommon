package util

import (
	"reflect"
)

// ==================== 类型定义 ====================

// StringMapAny 字符串到任意类型的映射，常用于API响应数据
type StringMapAny = map[string]any

// AnyList 任意类型的切片，常用于存储动态数据
type AnyList = []any

// ==================== API 响应结构 ====================

// ApiJson 标准的API响应结构体
// 用于统一返回格式，包含状态码、消息和数据
type ApiJson struct {
	Code Code         `json:"code"` // 业务状态码
	Msg  string       `json:"msg"`  // 提示消息
	Data StringMapAny `json:"data"` // 响应数据
}

// NewApiJson 创建 ApiJson 实例的工厂函数
// 参数:
//   - code: 业务状态码
//   - msg: 提示消息
//   - data: 响应数据（可为nil）
//
// 返回:
//   - *ApiJson: ApiJson 实例的指针
func NewApiJson(code Code, msg string, data StringMapAny) *ApiJson {
	return &ApiJson{
		Code: code,
		Msg:  msg,
		Data: data,
	}
}

// NewSuccessApiJson 创建成功响应的快捷方法
func NewSuccessApiJson(msg string, data StringMapAny) *ApiJson {
	return NewApiJson(Success, msg, data)
}

// NewFailApiJson 创建失败响应的快捷方法
func NewFailApiJson(msg string) *ApiJson {
	return NewApiJson(Fail, msg, nil)
}

// ==================== 业务状态码 ====================

// Code 业务状态码类型
type Code int

// CodeMsg 状态码到消息的映射类型
type CodeMsg map[Code]string

// 标准业务状态码常量
const (
	Success       Code = 0     // 成功
	Fail          Code = 10001 // 通用失败
	TokenFail     Code = 10002 // Token错误
	TimeStampFail Code = 10003 // 时间戳错误
)

// CodeMsgMap 状态码到消息的映射表
// 用于根据状态码获取对应的提示消息
var CodeMsgMap = CodeMsg{
	Success:       "success",
	Fail:          "发生错误,请稍后重试",
	TokenFail:     "Token错误,请稍后重试",
	TimeStampFail: "时间戳错误,请稍后重试",
}

// GetMsg 获取状态码对应的消息
// 如果状态码不存在于映射表中，返回"未知错误"
func (c Code) GetMsg() string {
	if msg, ok := CodeMsgMap[c]; ok {
		return msg
	}
	return "未知错误"
}

// NewApiJsonWithCode 根据状态码创建 ApiJson 响应（自动获取消息）
func NewApiJsonWithCode(code Code, data StringMapAny) *ApiJson {
	return &ApiJson{
		Code: code,
		Msg:  code.GetMsg(),
		Data: data,
	}
}

// ==================== 通用工具函数 ====================

// Equal 判断两个任意类型的值是否相等
// 使用反射实现，可以比较任意类型的值
//
// 支持的比较类型：
//   - 基本类型：int, float, string, bool 等
//   - 复合类型：数组, 切片, map, 结构体等
//   - 指针类型：自动解引用后比较指向的值
//
// 参数:
//   - a: 第一个值
//   - b: 第二个值
//
// 返回:
//   - bool: 如果两个值类型相同且值相等返回 true，否则返回 false
//
// 注意:
//   - 如果两个值类型不同，直接返回 false
//   - 对于指针类型，比较的是指针指向的值，而不是指针地址
//   - 对于包含不可比较类型的结构体，可能会 panic
func Equal(a, b any) bool {
	// 使用 reflect.DeepEqual 直接比较，它能正确处理 nil
	return reflect.DeepEqual(a, b)
}

// NotEqual 判断两个任意类型的值是否不相等
// 是 Equal 函数的反义版本
func NotEqual(a, b any) bool {
	return !Equal(a, b)
}

// IsNil 判断一个值是否为 nil
// 使用反射实现，可以正确判断接口、指针、slice、map 等类型的 nil 值
func IsNil(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

// GetType 获取值的类型名称
// 返回类型的完整路径，如 "string", "int", "[]int" 等
func GetType(v any) string {
	if v == nil {
		return "nil"
	}
	rv := reflect.ValueOf(v)
	return rv.Type().String()
}

// IsZero 判断一个值是否是其类型的零值
// 使用反射实现，可以判断任意类型的值是否为零值
func IsZero(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Complex64, reflect.Complex128:
		return rv.Complex() == 0
	case reflect.Array, reflect.String:
		return rv.Len() == 0
	case reflect.Slice, reflect.Map:
		return rv.IsNil() || rv.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return rv.IsNil()
	case reflect.Struct:
		// 对于结构体，检查所有字段是否都为零值
		zero := reflect.Zero(rv.Type())
		return reflect.DeepEqual(rv.Interface(), zero.Interface())
	case reflect.Invalid:
		return true
	default:
		return false
	}
}

// CopyValue 深度复制一个值
// 使用反射实现，可以复制任意类型的值
// 注意：对于不可复制的类型（如 channel, func, unsafe.Pointer）会 panic
func CopyValue(src any) any {
	if src == nil {
		return nil
	}

	rv := reflect.ValueOf(src)

	// 对于基本类型和不可修改的类型，直接返回
	switch rv.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128,
		reflect.String,
		reflect.UnsafePointer:
		return src
	case reflect.Interface:
		if rv.IsNil() {
			return nil
		}
		return CopyValue(rv.Elem().Interface())
	case reflect.Ptr:
		if rv.IsNil() {
			return nil
		}
		// 创建新的指针并复制指向的值
		elemCopy := CopyValue(rv.Elem().Interface())
		newPtr := reflect.New(rv.Elem().Type())
		newPtr.Elem().Set(reflect.ValueOf(elemCopy))
		return newPtr.Interface()
	case reflect.Slice:
		if rv.IsNil() {
			return nil
		}
		// 创建新的切片
		newSlice := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Cap())
		reflect.Copy(newSlice, rv)
		return newSlice.Interface()
	case reflect.Map:
		if rv.IsNil() {
			return nil
		}
		// 创建新的 map
		newMap := reflect.MakeMap(rv.Type())
		for _, key := range rv.MapKeys() {
			value := rv.MapIndex(key)
			newKey := CopyValue(key.Interface())
			newValue := CopyValue(value.Interface())
			newMap.SetMapIndex(reflect.ValueOf(newKey), reflect.ValueOf(newValue))
		}
		return newMap.Interface()
	case reflect.Array:
		// 复制数组
		newArray := reflect.New(rv.Type()).Elem()
		reflect.Copy(newArray, rv)
		return newArray.Interface()
	case reflect.Struct:
		// 复制结构体
		newStruct := reflect.New(rv.Type()).Elem()
		for i := 0; i < rv.NumField(); i++ {
			field := rv.Field(i)
			if field.CanInterface() && field.CanSet() {
				newStruct.Field(i).Set(field)
			}
		}
		return newStruct.Interface()
	default:
		// 对于其他类型，尝试直接返回
		return src
	}
}
