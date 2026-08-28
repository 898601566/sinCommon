package str

import (
	"slices"
	"testing"
)

// ==================== 路径和URL处理测试 ====================

func TestPathToList(t *testing.T) {
	// 测试基本路径
	ret := PathToList("a/b/c")
	if !slices.Equal(ret, []string{"a", "b", "c"}) {
		t.Fatalf("PathToList(\"a/b/c\") = %v, want %v", ret, []string{"a", "b", "c"})
	}

	// 测试多余斜杠
	ret = PathToList("a/b/c//")
	if !slices.Equal(ret, []string{"a", "b", "c"}) {
		t.Fatalf("PathToList(\"a/b/c//\") = %v, want %v", ret, []string{"a", "b", "c"})
	}

	// 测试开头斜杠
	ret = PathToList("//a/b/c//")
	if !slices.Equal(ret, []string{"a", "b", "c"}) {
		t.Fatalf("PathToList(\"//a/b/c//\") = %v, want %v", ret, []string{"a", "b", "c"})
	}

	// 测试通配符停止
	ret = PathToList("a/b/*/c")
	if !slices.Equal(ret, []string{"a", "b", "*"}) {
		t.Fatalf("PathToList(\"a/b/*/c\") = %v, want %v", ret, []string{"a", "b", "*"})
	}

	// 测试空路径
	ret = PathToList("")
	if len(ret) != 0 {
		t.Fatalf("PathToList(\"\") length = %v, want 0", len(ret))
	}
}

func TestExtractPath(t *testing.T) {
	// 测试完整URL
	ossURL := "http://eb-static-sz.oss-cn-shenzhen.aliyuncs.com/test%2Fimages%2F2025%2F07%2F29%2F72474043ad20f4e5e67380fb64bc8467.jfif?Expires=1753779784&OSSAccessKeyId=LTAI5tGSk9D64QxD7hCYX8wu&Signature=L%2BohvooOE1jbXoCqQ3mWYMbZpaY%3D"
	path := ExtractPath(ossURL)
	if path != "test/images/2025/07/29/72474043ad20f4e5e67380fb64bc8467.jfif" {
		t.Fatalf("ExtractPath(ossURL) = %v", path)
	}

	// 测试简单路径
	path = ExtractPath("http://example.com/path/to/resource")
	if path != "path/to/resource" {
		t.Fatalf("ExtractPath(simple) = %v, want 'path/to/resource'", path)
	}

	// 测试根路径
	path = ExtractPath("http://example.com/")
	if path != "" {
		t.Fatalf("ExtractPath(root) = %v, want ''", path)
	}

	// 测试无效URL
	path = ExtractPath("not a url")
	if path != "not a url" {
		t.Fatalf("ExtractPath(invalid) = %v, want 'not a url'", path)
	}
}

func TestGetPort(t *testing.T) {
	// 测试域名:端口
	ret := GetPort("x.com:8080")
	if ret != "8080" {
		t.Fatalf("GetPort(\"x.com:8080\") = %v, want \"8080\"", ret)
	}

	// 测试IP:端口
	ret = GetPort("127.0.0.1:8080")
	if ret != "8080" {
		t.Fatalf("GetPort(\"127.0.0.1:8080\") = %v, want \"8080\"", ret)
	}

	// 测试多个冒号(IPv6风格)
	ret = GetPort("x.com:2020:8080")
	if ret != "8080" {
		t.Fatalf("GetPort(\"x.com:2020:8080\") = %v, want \"8080\"", ret)
	}

	// 测试无端口
	ret = GetPort("example.com")
	if ret != "example.com" {
		t.Fatalf("GetPort(\"example.com\") = %v, want \"example.com\"", ret)
	}
}

// ==================== 字符串分割和拼接测试 ====================

func TestGetPlaceholder(t *testing.T) {
	// 测试基本占位符
	ret := GetPlaceholder(3, ",")
	if ret != "?,?,?" {
		t.Fatalf("GetPlaceholder(3, \",\") = %v, want \"?,?,?\"", ret)
	}

	// 测试点分隔符
	ret = GetPlaceholder(4, ".")
	if ret != "?.?.?.?" {
		t.Fatalf("GetPlaceholder(4, \".\") = %v, want \"?.?.?.?\"", ret)
	}

	// 测试斜杠分隔符
	ret = GetPlaceholder(5, "/")
	if ret != "?/?/?/?/?" {
		t.Fatalf("GetPlaceholder(5, \"/\") = %v, want \"?/?/?/?/?\"", ret)
	}

	// 测试0个占位符
	ret = GetPlaceholder(0, ",")
	if ret != "" {
		t.Fatalf("GetPlaceholder(0, \",\") = %v, want \"\"", ret)
	}

	// 测试负数
	ret = GetPlaceholder(-1, ",")
	if ret != "" {
		t.Fatalf("GetPlaceholder(-1, \",\") = %v, want \"\"", ret)
	}
}

func TestGetSplitFirst(t *testing.T) {
	// 测试基本分割
	ret := GetSplitFirst("a/b/c", "/")
	if ret != "a" {
		t.Fatalf("GetSplitFirst(\"a/b/c\", \"/\") = %v, want \"a\"", ret)
	}

	// 测试多余分隔符
	ret = GetSplitFirst("a/b/c//", "/")
	if ret != "a" {
		t.Fatalf("GetSplitFirst(\"a/b/c//\", \"/\") = %v, want \"a\"", ret)
	}

	// 测试开头有分隔符
	ret = GetSplitFirst("//a/b/c//", "/")
	if ret != "" {
		t.Fatalf("GetSplitFirst(\"//a/b/c//\", \"/\") = %v, want \"\"", ret)
	}

	// 测试无分隔符
	ret = GetSplitFirst("abc", "/")
	if ret != "abc" {
		t.Fatalf("GetSplitFirst(\"abc\", \"/\") = %v, want \"abc\"", ret)
	}
}

func TestGetSplitLast(t *testing.T) {
	// 测试基本分割
	ret := GetSplitLast("a/b/c", "/")
	if ret != "c" {
		t.Fatalf("GetSplitLast(\"a/b/c\", \"/\") = %v, want \"c\"", ret)
	}

	// 测试多余分隔符
	ret = GetSplitLast("a/b/c//", "/")
	if ret != "" {
		t.Fatalf("GetSplitLast(\"a/b/c//\", \"/\") = %v, want \"\"", ret)
	}

	// 测试末尾有分隔符
	ret = GetSplitLast("//a/b/c//", "/")
	if ret != "" {
		t.Fatalf("GetSplitLast(\"//a/b/c//\", \"/\") = %v, want \"\"", ret)
	}

	// 测试无分隔符
	ret = GetSplitLast("abc", "/")
	if ret != "abc" {
		t.Fatalf("GetSplitLast(\"abc\", \"/\") = %v, want \"abc\"", ret)
	}
}

func TestConnect(t *testing.T) {
	// 测试基本连接
	ret := Connect("hello", " ", "world")
	if ret != "hello world" {
		t.Fatalf("Connect(\"hello\", \" \", \"world\") = %v, want \"hello world\"", ret)
	}

	// 测试单个字符串
	ret = Connect("hello")
	if ret != "hello" {
		t.Fatalf("Connect(\"hello\") = %v, want \"hello\"", ret)
	}

	// 测试空参数
	ret = Connect()
	if ret != "" {
		t.Fatalf("Connect() = %v, want \"\"", ret)
	}

	// 测试包含空字符串
	ret = Connect("a", "", "b")
	if ret != "ab" {
		t.Fatalf("Connect(\"a\", \"\", \"b\") = %v, want \"ab\"", ret)
	}

	// 测试域名连接
	ret = Connect("x.com:8080", "111")
	if ret != "x.com:8080111" {
		t.Fatalf("Connect(\"x.com:8080\", \"111\") = %v, want \"x.com:8080111\"", ret)
	}

	ret = Connect("127.0.0.1:8080", "111", "222")
	if ret != "127.0.0.1:8080111222" {
		t.Fatalf("Connect(\"127.0.0.1:8080\", \"111\", \"222\") = %v, want \"127.0.0.1:8080111222\"", ret)
	}
}

func TestToListMap(t *testing.T) {
	// 测试基本解析
	m := ToListMap("PUBLISH: dup: false qos: 1 retain: false rLength: 33 topicName: /test MessageID: 53835", " ", ":")
	if m["dup"] != "false" {
		t.Fatalf("ToListMap result[\"dup\"] = %v, want \"false\"", m["dup"])
	}
	if m["qos"] != "1" {
		t.Fatalf("ToListMap result[\"qos\"] = %v, want \"1\"", m["qos"])
	}

	// 测试空字符串
	m = ToListMap("", " ", ":")
	if len(m) != 0 {
		t.Fatalf("ToListMap(\"\") length = %v, want 0", len(m))
	}
}

// ==================== 字符串长度和截取测试 ====================

func TestGetStringLength(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"111", 3},
		{"xixi", 4},
		{"嘻嘻", 2},
		{"嘻嘻嘻嘻", 4},
		{"嘻1xi", 4},
		{"嘻1xi1", 5},
		{"嘻1xi1xi嘻", 8},
	}

	for _, tt := range tests {
		ret := GetStringLength(tt.input)
		if ret != tt.want {
			t.Fatalf("GetStringLength(%q) = %v, want %v", tt.input, ret, tt.want)
		}
	}
}

func TestFirstNChars(t *testing.T) {
	// 测试基本截取
	ret := FirstNChars("Hello", 2)
	if ret != "He" {
		t.Fatalf("FirstNChars(\"Hello\", 2) = %v, want \"He\"", ret)
	}

	// 测试中文
	ret = FirstNChars("你好世界", 2)
	if ret != "你好" {
		t.Fatalf("FirstNChars(\"你好世界\", 2) = %v, want \"你好\"", ret)
	}

	// 测试超出长度
	ret = FirstNChars("Hi", 10)
	if ret != "Hi" {
		t.Fatalf("FirstNChars(\"Hi\", 10) = %v, want \"Hi\"", ret)
	}

	// 测试空字符串
	ret = FirstNChars("", 5)
	if ret != "" {
		t.Fatalf("FirstNChars(\"\", 5) = %v, want \"\"", ret)
	}

	// 测试0个字符
	ret = FirstNChars("Hello", 0)
	if ret != "" {
		t.Fatalf("FirstNChars(\"Hello\", 0) = %v, want \"\"", ret)
	}
}

func TestLastNChars(t *testing.T) {
	// 测试基本截取
	ret := LastNChars("Hello", 2)
	if ret != "lo" {
		t.Fatalf("LastNChars(\"Hello\", 2) = %v, want \"lo\"", ret)
	}

	// 测试中文
	ret = LastNChars("你好世界", 2)
	if ret != "世界" {
		t.Fatalf("LastNChars(\"你好世界\", 2) = %v, want \"世界\"", ret)
	}

	// 测试超出长度
	ret = LastNChars("Hi", 10)
	if ret != "Hi" {
		t.Fatalf("LastNChars(\"Hi\", 10) = %v, want \"Hi\"", ret)
	}

	// 测试空字符串
	ret = LastNChars("", 5)
	if ret != "" {
		t.Fatalf("LastNChars(\"\", 5) = %v, want \"\"", ret)
	}
}

func TestSubstr(t *testing.T) {
	// 测试基本截取
	ret := Substr("Hello", 1, 2)
	if ret != "el" {
		t.Fatalf("Substr(\"Hello\", 1, 2) = %v, want \"el\"", ret)
	}

	// 测试中文
	ret = Substr("你好世界", 1, 2)
	if ret != "好世" {
		t.Fatalf("Substr(\"你好世界\", 1, 2) = %v, want \"好世\"", ret)
	}

	// 测试负数起始位置
	ret = Substr("Hello", -2, 2)
	if ret != "lo" {
		t.Fatalf("Substr(\"Hello\", -2, 2) = %v, want \"lo\"", ret)
	}

	// 测试超出长度
	ret = Substr("Hi", 0, 10)
	if ret != "Hi" {
		t.Fatalf("Substr(\"Hi\", 0, 10) = %v, want \"Hi\"", ret)
	}

	// 测试超出起始位置
	ret = Substr("Hello", 10, 2)
	if ret != "" {
		t.Fatalf("Substr(\"Hello\", 10, 2) = %v, want \"\"", ret)
	}
}

func TestSubstrBetween(t *testing.T) {
	// 测试基本提取
	ret := SubstrBetween("Hello [world]!", "[", "]")
	if ret != "world" {
		t.Fatalf("SubstrBetween(\"Hello [world]!\", \"[\", \"]\") = %v, want \"world\"", ret)
	}

	// 测试开始标记不存在
	ret = SubstrBetween("Hello world", "[", "]")
	if ret != "" {
		t.Fatalf("SubstrBetween(\"Hello world\", \"[\", \"]\") = %v, want \"\"", ret)
	}

	// 测试结束标记不存在
	ret = SubstrBetween("Hello [world!", "[", "]")
	if ret != "" {
		t.Fatalf("SubstrBetween(\"Hello [world!\", \"[\", \"]\") = %v, want \"\"", ret)
	}
}

func TestGetNumDirection(t *testing.T) {
	ret := GetNumDirection("东")
	if ret != "1东" {
		t.Fatalf("GetNumDirection(\"东\") = %v, want \"1东\"", ret)
	}

	ret = GetNumDirection("东南")
	if ret != "2东" {
		t.Fatalf("GetNumDirection(\"东南\") = %v, want \"2东\"", ret)
	}
}

// ==================== 字符串判断测试 ====================

func TestIsBlank(t *testing.T) {
	// 测试空字符串
	if !IsBlank("") {
		t.Fatal("IsBlank(\"\") = false, want true")
	}

	// 测试纯空格
	if !IsBlank("   ") {
		t.Fatal("IsBlank(\"   \") = false, want true")
	}

	// 测试制表符
	if !IsBlank("\t") {
		t.Fatal("IsBlank(\"\\t\") = false, want true")
	}

	// 测试混合空白
	if !IsBlank(" \t\n ") {
		t.Fatal("IsBlank(\" \\t\\n \") = false, want true")
	}

	// 测试非空字符串
	if IsBlank("hello") {
		t.Fatal("IsBlank(\"hello\") = true, want false")
	}

	// 测试包含内容的空格字符串
	if IsBlank(" hello ") {
		t.Fatal("IsBlank(\" hello \") = true, want false")
	}
}

func TestIsNotBlank(t *testing.T) {
	if IsNotBlank("") {
		t.Fatal("IsNotBlank(\"\") = true, want false")
	}

	if !IsNotBlank("hello") {
		t.Fatal("IsNotBlank(\"hello\") = false, want true")
	}
}

func TestIsAnyBlank(t *testing.T) {
	// 测试有空字符串
	if !IsAnyBlank("a", "", "c") {
		t.Fatal("IsAnyBlank(\"a\", \"\", \"c\") = false, want true")
	}

	// 测试有纯空格
	if !IsAnyBlank("a", "   ", "c") {
		t.Fatal("IsAnyBlank(\"a\", \"   \", \"c\") = false, want true")
	}

	// 测试全部非空
	if IsAnyBlank("a", "b", "c") {
		t.Fatal("IsAnyBlank(\"a\", \"b\", \"c\") = true, want false")
	}

	// 测试空参数
	if IsAnyBlank() {
		t.Fatal("IsAnyBlank() = true, want false")
	}
}

func TestIsAllBlank(t *testing.T) {
	// 测试全部为空
	if !IsAllBlank("", "   ", "") {
		t.Fatal("IsAllBlank(\"\", \"   \", \"\") = false, want true")
	}

	// 测试有一个非空
	if IsAllBlank("a", "", "c") {
		t.Fatal("IsAllBlank(\"a\", \"\", \"c\") = true, want false")
	}

	// 测试空参数
	if !IsAllBlank() {
		t.Fatal("IsAllBlank() = false, want true")
	}
}

func TestIsEmpty(t *testing.T) {
	if !IsEmpty("") {
		t.Fatal("IsEmpty(\"\") = false, want true")
	}

	if IsEmpty("   ") {
		t.Fatal("IsEmpty(\"   \") = true, want false")
	}

	if IsEmpty("hello") {
		t.Fatal("IsEmpty(\"hello\") = true, want false")
	}
}

func TestIsNotEmpty(t *testing.T) {
	if IsNotEmpty("") {
		t.Fatal("IsNotEmpty(\"\") = true, want false")
	}

	if !IsNotEmpty("   ") {
		t.Fatal("IsNotEmpty(\"   \") = false, want true")
	}
}

func TestEqualsIgnoreCase(t *testing.T) {
	if !EqualsIgnoreCase("Hello", "hello") {
		t.Fatal("EqualsIgnoreCase(\"Hello\", \"hello\") = false, want true")
	}

	if !EqualsIgnoreCase("HELLO", "hello") {
		t.Fatal("EqualsIgnoreCase(\"HELLO\", \"hello\") = false, want true")
	}

	if EqualsIgnoreCase("Hello", "World") {
		t.Fatal("EqualsIgnoreCase(\"Hello\", \"World\") = true, want false")
	}

	// 测试完全相同
	if !EqualsIgnoreCase("Hello", "Hello") {
		t.Fatal("EqualsIgnoreCase(\"Hello\", \"Hello\") = false, want true")
	}
}

func TestStartsWithIgnoreCase(t *testing.T) {
	if !StartsWithIgnoreCase("HelloWorld", "hello") {
		t.Fatal("StartsWithIgnoreCase(\"HelloWorld\", \"hello\") = false, want true")
	}

	if !StartsWithIgnoreCase("HELLOWORLD", "hello") {
		t.Fatal("StartsWithIgnoreCase(\"HELLOWORLD\", \"hello\") = false, want true")
	}

	if StartsWithIgnoreCase("HelloWorld", "world") {
		t.Fatal("StartsWithIgnoreCase(\"HelloWorld\", \"world\") = true, want false")
	}

	if StartsWithIgnoreCase("Hi", "Hello") {
		t.Fatal("StartsWithIgnoreCase(\"Hi\", \"Hello\") = true, want false")
	}
}

func TestEndsWithIgnoreCase(t *testing.T) {
	if !EndsWithIgnoreCase("HelloWorld", "world") {
		t.Fatal("EndsWithIgnoreCase(\"HelloWorld\", \"world\") = false, want true")
	}

	if !EndsWithIgnoreCase("HELLOWORLD", "world") {
		t.Fatal("EndsWithIgnoreCase(\"HELLOWORLD\", \"world\") = false, want true")
	}

	if EndsWithIgnoreCase("HelloWorld", "hello") {
		t.Fatal("EndsWithIgnoreCase(\"HelloWorld\", \"hello\") = true, want false")
	}

	if EndsWithIgnoreCase("Hi", "World") {
		t.Fatal("EndsWithIgnoreCase(\"Hi\", \"World\") = true, want false")
	}
}

func TestContainsIgnoreCase(t *testing.T) {
	if !ContainsIgnoreCase("HelloWorld", "hello") {
		t.Fatal("ContainsIgnoreCase(\"HelloWorld\", \"hello\") = false, want true")
	}

	if !ContainsIgnoreCase("HelloWorld", "WORLD") {
		t.Fatal("ContainsIgnoreCase(\"HelloWorld\", \"WORLD\") = false, want true")
	}

	if !ContainsIgnoreCase("HelloWorld", "LLO") {
		t.Fatal("ContainsIgnoreCase(\"HelloWorld\", \"LLO\") = false, want true")
	}

	if ContainsIgnoreCase("HelloWorld", "xyz") {
		t.Fatal("ContainsIgnoreCase(\"HelloWorld\", \"xyz\") = true, want false")
	}
}

// ==================== 字符串默认值测试 ====================

func TestDefaultIfBlank(t *testing.T) {
	// 测试空字符串
	ret := DefaultIfBlank("", "default")
	if ret != "default" {
		t.Fatalf("DefaultIfBlank(\"\", \"default\") = %v, want \"default\"", ret)
	}

	// 测试纯空格
	ret = DefaultIfBlank("   ", "default")
	if ret != "default" {
		t.Fatalf("DefaultIfBlank(\"   \", \"default\") = %v, want \"default\"", ret)
	}

	// 测试非空字符串
	ret = DefaultIfBlank("hello", "default")
	if ret != "hello" {
		t.Fatalf("DefaultIfBlank(\"hello\", \"default\") = %v, want \"hello\"", ret)
	}
}

func TestDefaultIfEmpty(t *testing.T) {
	// 测试空字符串
	ret := DefaultIfEmpty("", "default")
	if ret != "default" {
		t.Fatalf("DefaultIfEmpty(\"\", \"default\") = %v, want \"default\"", ret)
	}

	// 测试纯空格（不应该触发默认值）
	ret = DefaultIfEmpty("   ", "default")
	if ret != "   " {
		t.Fatalf("DefaultIfEmpty(\"   \", \"default\") = %v, want \"   \"", ret)
	}

	// 测试非空字符串
	ret = DefaultIfEmpty("hello", "default")
	if ret != "hello" {
		t.Fatalf("DefaultIfEmpty(\"hello\", \"default\") = %v, want \"hello\"", ret)
	}
}

// ==================== 字符串填充测试 ====================

func TestLeftPad(t *testing.T) {
	// 测试基本填充
	ret := LeftPad("1", 3, "0")
	if ret != "001" {
		t.Fatalf("LeftPad(\"1\", 3, \"0\") = %v, want \"001\"", ret)
	}

	// 测试超出长度
	ret = LeftPad("123", 2, "0")
	if ret != "123" {
		t.Fatalf("LeftPad(\"123\", 2, \"0\") = %v, want \"123\"", ret)
	}

	// 测试多字符填充
	ret = LeftPad("1", 5, "ab")
	if ret != "abab1" {
		t.Fatalf("LeftPad(\"1\", 5, \"ab\") = %v, want \"abab1\"", ret)
	}

	// 测试空填充字符串
	ret = LeftPad("123", 5, "")
	if ret != "123" {
		t.Fatalf("LeftPad(\"123\", 5, \"\") = %v, want \"123\"", ret)
	}
}

func TestRightPad(t *testing.T) {
	// 测试基本填充
	ret := RightPad("1", 3, "0")
	if ret != "100" {
		t.Fatalf("RightPad(\"1\", 3, \"0\") = %v, want \"100\"", ret)
	}

	// 测试超出长度
	ret = RightPad("123", 2, "0")
	if ret != "123" {
		t.Fatalf("RightPad(\"123\", 2, \"0\") = %v, want \"123\"", ret)
	}

	// 测试多字符填充
	ret = RightPad("1", 5, "ab")
	if ret != "1abab" {
		t.Fatalf("RightPad(\"1\", 5, \"ab\") = %v, want \"1abab\"", ret)
	}
}

func TestCenter(t *testing.T) {
	// 测试基本居中
	ret := Center("1", 5, "0")
	if ret != "00100" {
		t.Fatalf("Center(\"1\", 5, \"0\") = %v, want \"00100\"", ret)
	}

	// 测试奇数长度
	ret = Center("1", 4, "0")
	if ret != "0100" {
		t.Fatalf("Center(\"1\", 4, \"0\") = %v, want \"0100\"", ret)
	}

	// 测试超出长度
	ret = Center("123", 2, "0")
	if ret != "123" {
		t.Fatalf("Center(\"123\", 2, \"0\") = %v, want \"123\"", ret)
	}
}

// ==================== 字符串转换测试 ====================

func TestToUpperCase(t *testing.T) {
	ret := ToUpperCase("hello")
	if ret != "HELLO" {
		t.Fatalf("ToUpperCase(\"hello\") = %v, want \"HELLO\"", ret)
	}

	ret = ToUpperCase("HeLLo")
	if ret != "HELLO" {
		t.Fatalf("ToUpperCase(\"HeLLo\") = %v, want \"HELLO\"", ret)
	}
}

func TestToLowerCase(t *testing.T) {
	ret := ToLowerCase("HELLO")
	if ret != "hello" {
		t.Fatalf("ToLowerCase(\"HELLO\") = %v, want \"hello\"", ret)
	}

	ret = ToLowerCase("HeLLo")
	if ret != "hello" {
		t.Fatalf("ToLowerCase(\"HeLLo\") = %v, want \"hello\"", ret)
	}
}

func TestSwapCase(t *testing.T) {
	ret := SwapCase("Hello")
	if ret != "hELLO" {
		t.Fatalf("SwapCase(\"Hello\") = %v, want \"hELLO\"", ret)
	}

	ret = SwapCase("HELLO")
	if ret != "hello" {
		t.Fatalf("SwapCase(\"HELLO\") = %v, want \"hello\"", ret)
	}

	ret = SwapCase("hello")
	if ret != "HELLO" {
		t.Fatalf("SwapCase(\"hello\") = %v, want \"HELLO\"", ret)
	}
}

func TestToCamelCase(t *testing.T) {
	// 实现为小驼峰（首字母小写），与大驼峰 ToPascalCase 语义区分
	ret := ToCamelCase("hello_world")
	if ret != "helloWorld" {
		t.Fatalf("ToCamelCase(\"hello_world\") = %v, want \"helloWorld\"", ret)
	}

	ret = ToCamelCase("hello-world")
	if ret != "helloWorld" {
		t.Fatalf("ToCamelCase(\"hello-world\") = %v, want \"helloWorld\"", ret)
	}

	ret = ToCamelCase("hello_world_test")
	if ret != "helloWorldTest" {
		t.Fatalf("ToCamelCase(\"hello_world_test\") = %v, want \"helloWorldTest\"", ret)
	}
}

func TestToSnakeCase(t *testing.T) {
	ret := ToSnakeCase("HelloWorld")
	if ret != "hello_world" {
		t.Fatalf("ToSnakeCase(\"HelloWorld\") = %v, want \"hello_world\"", ret)
	}

	ret = ToSnakeCase("HelloWorldTest")
	if ret != "hello_world_test" {
		t.Fatalf("ToSnakeCase(\"HelloWorldTest\") = %v, want \"hello_world_test\"", ret)
	}
}

func TestToKebabCase(t *testing.T) {
	ret := ToKebabCase("HelloWorld")
	if ret != "hello-world" {
		t.Fatalf("ToKebabCase(\"HelloWorld\") = %v, want \"hello-world\"", ret)
	}

	ret = ToKebabCase("HelloWorldTest")
	if ret != "hello-world-test" {
		t.Fatalf("ToKebabCase(\"HelloWorldTest\") = %v, want \"hello-world-test\"", ret)
	}
}

// ==================== 字符串清理测试 ====================

func TestTrimSpace(t *testing.T) {
	ret := TrimSpace("  hello  ")
	if ret != "hello" {
		t.Fatalf("TrimSpace(\"  hello  \") = %v, want \"hello\"", ret)
	}
}

func TestStripTags(t *testing.T) {
	ret := StripTags("<p>Hello <b>World</b>!</p>")
	if ret != "Hello World!" {
		t.Fatalf("StripTags(\"<p>Hello <b>World</b>!</p>\") = %v, want \"Hello World!\"", ret)
	}

	ret = StripTags("No tags here")
	if ret != "No tags here" {
		t.Fatalf("StripTags(\"No tags here\") = %v, want \"No tags here\"", ret)
	}
}

// ==================== 字符串分割和连接测试 ====================

func TestSplitStr(t *testing.T) {
	ret := SplitStr("a/b/c", "/")
	expected := []string{"a", "b", "c"}
	if !slices.Equal(ret, expected) {
		t.Fatalf("SplitStr(\"a/b/c\", \"/\") = %v, want %v", ret, expected)
	}

	// 测试空元素被过滤
	ret = SplitStr("a//b/c", "/")
	expected = []string{"a", "b", "c"}
	if !slices.Equal(ret, expected) {
		t.Fatalf("SplitStr(\"a//b/c\", \"/\") = %v, want %v", ret, expected)
	}
}

func TestSplitAndTrim(t *testing.T) {
	ret := SplitAndTrim(" a , b , c ", ",")
	expected := []string{"a", "b", "c"}
	if !slices.Equal(ret, expected) {
		t.Fatalf("SplitAndTrim(\" a , b , c \", \",\") = %v, want %v", ret, expected)
	}

	// 测试空元素被过滤
	ret = SplitAndTrim("a,, b ,c", ",")
	expected = []string{"a", "b", "c"}
	if !slices.Equal(ret, expected) {
		t.Fatalf("SplitAndTrim(\"a,, b ,c\", \",\") = %v, want %v", ret, expected)
	}
}

func TestJoin(t *testing.T) {
	ret := Join([]string{"a", "b", "c"}, ",")
	if ret != "a,b,c" {
		t.Fatalf("Join([\"a\", \"b\", \"c\"], \",\") = %v, want \"a,b,c\"", ret)
	}

	// 测试空字符串被忽略
	ret = Join([]string{"a", "", "c"}, ",")
	if ret != "a,c" {
		t.Fatalf("Join([\"a\", \"\", \"c\"], \",\") = %v, want \"a,c\"", ret)
	}
}

// ==================== 字符串替换测试 ====================

func TestReplaceAll(t *testing.T) {
	ret := ReplaceAll("hello world", "o", "O")
	if ret != "hellO wOrld" {
		t.Fatalf("ReplaceAll(\"hello world\", \"o\", \"O\") = %v, want \"hellO wOrld\"", ret)
	}
}

func TestReplaceOnce(t *testing.T) {
	ret := ReplaceOnce("hello world", "o", "O")
	if ret != "hellO world" {
		t.Fatalf("ReplaceOnce(\"hello world\", \"o\", \"O\") = %v, want \"hellO world\"", ret)
	}

	// 测试无匹配
	ret = ReplaceOnce("hello world", "x", "X")
	if ret != "hello world" {
		t.Fatalf("ReplaceOnce(\"hello world\", \"x\", \"X\") = %v, want \"hello world\"", ret)
	}
}

// ==================== 字符串统计测试 ====================

func TestCountStr(t *testing.T) {
	ret := CountStr("hello world", "o")
	if ret != 2 {
		t.Fatalf("CountStr(\"hello world\", \"o\") = %v, want 2", ret)
	}

	ret = CountStr("hello hello hello", "hello")
	if ret != 3 {
		t.Fatalf("CountStr(\"hello hello hello\", \"hello\") = %v, want 3", ret)
	}

	ret = CountStr("hello", "x")
	if ret != 0 {
		t.Fatalf("CountStr(\"hello\", \"x\") = %v, want 0", ret)
	}
}

func TestCountChars(t *testing.T) {
	ret := CountChars("hello")
	if ret['l'] != 2 {
		t.Fatalf("CountChars(\"hello\")['l'] = %v, want 2", ret['l'])
	}
	if ret['h'] != 1 {
		t.Fatalf("CountChars(\"hello\")['h'] = %v, want 1", ret['h'])
	}

	// 测试中文字符
	ret = CountChars("你好世界")
	if ret['你'] != 1 {
		t.Fatalf("CountChars(\"你好世界\")['你'] = %v, want 1", ret['你'])
	}
}

// ==================== 字符串反转测试 ====================

func TestReverseStr(t *testing.T) {
	// 测试基本反转
	ret := ReverseStr("hello")
	if ret != "olleh" {
		t.Fatalf("ReverseStr(\"hello\") = %v, want \"olleh\"", ret)
	}

	// 测试中文反转
	ret = ReverseStr("你好世界")
	if ret != "界世好你" {
		t.Fatalf("ReverseStr(\"你好世界\") = %v, want \"界世好你\"", ret)
	}

	// 测试空字符串
	ret = ReverseStr("")
	if ret != "" {
		t.Fatalf("ReverseStr(\"\") = %v, want \"\"", ret)
	}

	// 测试单个字符
	ret = ReverseStr("a")
	if ret != "a" {
		t.Fatalf("ReverseStr(\"a\") = %v, want \"a\"", ret)
	}
}

// ============================================================================
// 基准测试 (Benchmarks)
// ============================================================================

func BenchmarkSubstr(b *testing.B) {
	s := "Hello, 世界! This is a test string for benchmarking."
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Substr(s, 7, 10)
	}
}

func BenchmarkSubstrBetween(b *testing.B) {
	s := "Start[content]End"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SubstrBetween(s, "[", "]")
	}
}

func BenchmarkReverseStr(b *testing.B) {
	s := "Hello, 世界! This is a test string."
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ReverseStr(s)
	}
}

func BenchmarkJoin(b *testing.B) {
	strs := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Join(strs, ",")
	}
}

func BenchmarkSplitStr(b *testing.B) {
	s := "a,b,c,d,e,f,g,h,i,j"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SplitStr(s, ",")
	}
}

func BenchmarkLeftPad(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LeftPad("test", 10, "0")
	}
}

func BenchmarkRightPad(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RightPad("test", 10, "0")
	}
}

func BenchmarkToCamelCase(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ToCamelCase("hello_world_test")
	}
}

func BenchmarkToSnakeCase(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ToSnakeCase("HelloWorldTest")
	}
}
