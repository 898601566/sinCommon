package crypto

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/898601566/sinCommon/log"
)

// ========== MD5 哈希函数测试 ==========

func TestMd5Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "d41d8cd98f00b204e9800998ecf8427e",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "5d41402abc4b2a76b9719d911017c592",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "5eb63bbbe01eeed093cb22bb8f5acdc3",
		},
		{
			name:     "数字",
			input:    "123456",
			expected: "e10adc3949ba59abbe56e057f20f883e",
		},
		{
			name:     "中文字符",
			input:    "中文测试",
			expected: "089b4943ea034acfa445d050c7913e55",
		},
		{
			name:     "特殊字符",
			input:    "!@#$%^&*()",
			expected: "05b28d17a7b6e7024b6e5d8cc43a8bf7",
		},
		{
			name:     "长字符串",
			input:    strings.Repeat("a", 1000),
			expected: "cabe45dcc9ae5b66ba86600cca6b8ba8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Md5Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Md5Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestMd5Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "d41d8cd98f00b204e9800998ecf8427e",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f}, // "hello"
			expected: "5d41402abc4b2a76b9719d911017c592",
		},
		{
			name:     "包含0x00",
			input:    []byte{0x00, 0x01, 0x02},
			expected: "b95f67f61ebb03619622d798f45fc2d3",
		},
		{
			name:     "二进制数据",
			input:    []byte{0xFF, 0xFE, 0xFD, 0xFC},
			expected: "8a55aafd62dc3f360743c7c0cf00822e",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Md5Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Md5Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestMd5File(t *testing.T) {
	// 创建临时文件
	tmpDir := t.TempDir()

	tests := []struct {
		name      string
		content   string
		expected  string
		wantErr   bool
		setupFile bool
	}{
		{
			name:      "正常文件",
			content:   "hello world",
			expected:  "5eb63bbbe01eeed093cb22bb8f5acdc3",
			wantErr:   false,
			setupFile: true,
		},
		{
			name:      "空文件",
			content:   "",
			expected:  "d41d8cd98f00b204e9800998ecf8427e",
			wantErr:   false,
			setupFile: true,
		},
		{
			name:      "中文字符",
			content:   "中文测试",
			expected:  "089b4943ea034acfa445d050c7913e55",
			wantErr:   false,
			setupFile: true,
		},
		{
			name:      "二进制数据",
			content:   string([]byte{0x00, 0x01, 0x02, 0xFF}),
			expected:  "0416dab819887333af831f8c765ac2ae",
			wantErr:   false,
			setupFile: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupFile {
				filepath := filepath.Join(tmpDir, tt.name+".txt")
				err := os.WriteFile(filepath, []byte(tt.content), 0644)
				if err != nil {
					t.Fatalf("创建临时文件失败: %v", err)
				}

				result, err := Md5File(filepath)
				if (err != nil) != tt.wantErr {
					t.Errorf("Md5File() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if !tt.wantErr && result != tt.expected {
					t.Errorf("Md5File() = %s, want %s", result, tt.expected)
				}
			}
		})
	}

	t.Run("文件不存在", func(t *testing.T) {
		_, err := Md5File("/path/to/nonexistent/file.txt")
		if err == nil {
			t.Error("Md5File() 应该返回错误，但没有")
		}
	})
}

// ========== SHA1 哈希函数测试 ==========

func TestSha1Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "da39a3ee5e6b4b0d3255bfef95601890afd80709",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "2aae6c35c94fcfb415dbe95f408b9ce91ee846ed",
		},
		{
			name:     "数字",
			input:    "123456",
			expected: "7c4a8d09ca3762af61e59520943dc26494f8941b",
		},
		{
			name:     "中文字符",
			input:    "中文测试",
			expected: "cf8a8e8f68b4e267920dba0a5f3037180cc1afd9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha1Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Sha1Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha1Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "da39a3ee5e6b4b0d3255bfef95601890afd80709",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d",
		},
		{
			name:     "包含0x00",
			input:    []byte{0x00, 0x01, 0x02},
			expected: "0c7a623fd2bbc05b06423be359e4021d36e721ad",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha1Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Sha1Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha1File(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "正常文件",
			content:  "hello world",
			expected: "2aae6c35c94fcfb415dbe95f408b9ce91ee846ed",
			wantErr:  false,
		},
		{
			name:     "空文件",
			content:  "",
			expected: "da39a3ee5e6b4b0d3255bfef95601890afd80709",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := Sha1File(filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sha1File() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Sha1File() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// ========== SHA256 哈希函数测试 ==========

func TestSha256Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			name:     "中文字符",
			input:    "中文测试",
			expected: "e350545d18735c5dd2dec50dcb971f3eb4cdda24b95a79bdb6b553f6a01ceb87",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha256Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Sha256Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha256Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha256Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Sha256Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha256File(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "正常文件",
			content:  "hello world",
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
			wantErr:  false,
		},
		{
			name:     "空文件",
			content:  "",
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := Sha256File(filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sha256File() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Sha256File() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// ========== SHA512 哈希函数测试 ==========

func TestSha512Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce47d0d13c5d85f2b0ff8318d2877eec2f63b931bd47417a81a538327af927da3e",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "309ecc489c12d6eb4cc40f50c902f2b4d0ed77ee511a7c7a9bcd3ca86d4cd86f989dd35bc5ff499670da34255b45b0cfd830e81f605dcf7dc5542e93ae9cd76f",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha512Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Sha512Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha512Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce47d0d13c5d85f2b0ff8318d2877eec2f63b931bd47417a81a538327af927da3e",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha512Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Sha512Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha512File(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "正常文件",
			content:  "hello world",
			expected: "309ecc489c12d6eb4cc40f50c902f2b4d0ed77ee511a7c7a9bcd3ca86d4cd86f989dd35bc5ff499670da34255b45b0cfd830e81f605dcf7dc5542e93ae9cd76f",
			wantErr:  false,
		},
		{
			name:     "空文件",
			content:  "",
			expected: "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce47d0d13c5d85f2b0ff8318d2877eec2f63b931bd47417a81a538327af927da3e",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := Sha512File(filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sha512File() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Sha512File() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// ========== SHA224 哈希函数测试 ==========

func TestSha224Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "d14a028c2a3a2bc9476102bb288234c415a2b01f828ea62ac5b3e42f",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "ea09ae9cc6768c50fcee903ed054556e5bfc8347907f12598aa24193",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "2f05477fc24bb4faefd86517156dafdecec45b8ad3cf2522a563582b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha224Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Sha224Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha224Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "d14a028c2a3a2bc9476102bb288234c415a2b01f828ea62ac5b3e42f",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "ea09ae9cc6768c50fcee903ed054556e5bfc8347907f12598aa24193",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha224Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Sha224Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha224File(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "正常文件",
			content:  "hello world",
			expected: "2f05477fc24bb4faefd86517156dafdecec45b8ad3cf2522a563582b",
			wantErr:  false,
		},
		{
			name:     "空文件",
			content:  "",
			expected: "d14a028c2a3a2bc9476102bb288234c415a2b01f828ea62ac5b3e42f",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := Sha224File(filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sha224File() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Sha224File() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// ========== SHA384 哈希函数测试 ==========

func TestSha384Encode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "空字符串",
			input:    "",
			expected: "38b060a751ac96384cd9327eb1b1e36a21fdb71114be07434c0cc7bf63f6e1da274edebfe76f65fbd51ad2f14898b95b",
		},
		{
			name:     "hello",
			input:    "hello",
			expected: "59e1748777448c69de6b800d7a33bbfb9ff1b463e44354c3553bcdb9c666fa90125a3c79f90397bdf5f6a13de828684f",
		},
		{
			name:     "hello world",
			input:    "hello world",
			expected: "fdbd8e75a67f29f701a4e040385e2e23986303ea10239211af907fcbb83578b3e417cb71ce646efd0819dd8c088de1bd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha384Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Sha384Encode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha384Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "空数组",
			input:    []byte{},
			expected: "38b060a751ac96384cd9327eb1b1e36a21fdb71114be07434c0cc7bf63f6e1da274edebfe76f65fbd51ad2f14898b95b",
		},
		{
			name:     "正常字节",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "59e1748777448c69de6b800d7a33bbfb9ff1b463e44354c3553bcdb9c666fa90125a3c79f90397bdf5f6a13de828684f",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sha384Bytes(tt.input)
			if result != tt.expected {
				t.Errorf("Sha384Bytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestSha384File(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "正常文件",
			content:  "hello world",
			expected: "fdbd8e75a67f29f701a4e040385e2e23986303ea10239211af907fcbb83578b3e417cb71ce646efd0819dd8c088de1bd",
			wantErr:  false,
		},
		{
			name:     "空文件",
			content:  "",
			expected: "38b060a751ac96384cd9327eb1b1e36a21fdb71114be07434c0cc7bf63f6e1da274edebfe76f65fbd51ad2f14898b95b",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := Sha384File(filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sha384File() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("Sha384File() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// ========== 通用哈希函数测试 ==========

func TestHashEncode(t *testing.T) {
	tests := []struct {
		name     string
		hashType string
		input    string
		expected string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "MD5",
			hashType: "md5",
			input:    "hello",
			expected: "5d41402abc4b2a76b9719d911017c592",
			wantErr:  false,
		},
		{
			name:     "SHA1",
			hashType: "sha1",
			input:    "hello",
			expected: "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d",
			wantErr:  false,
		},
		{
			name:     "SHA256",
			hashType: "sha256",
			input:    "hello",
			expected: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
			wantErr:  false,
		},
		{
			name:     "SHA512",
			hashType: "sha512",
			input:    "hello",
			expected: "9b71d224bd62f3785d96d46ad3ea3d73319bfbc2890caadae2dff72519673ca72323c3d99ba5c11d7c7acc6e14b8c5da0c4663475c2e5c3adef46f73bcdec043",
			wantErr:  false,
		},
		{
			name:     "SHA224",
			hashType: "sha224",
			input:    "hello",
			expected: "ea09ae9cc6768c50fcee903ed054556e5bfc8347907f12598aa24193",
			wantErr:  false,
		},
		{
			name:     "SHA384",
			hashType: "sha384",
			input:    "hello",
			expected: "59e1748777448c69de6b800d7a33bbfb9ff1b463e44354c3553bcdb9c666fa90125a3c79f90397bdf5f6a13de828684f",
			wantErr:  false,
		},
		{
			name:     "大写算法名",
			hashType: "MD5",
			input:    "hello",
			expected: "",
			wantErr:  true,
			errMsg:   "不支持的哈希类型",
		},
		{
			name:     "不支持的算法",
			hashType: "unknown",
			input:    "hello",
			expected: "",
			wantErr:  true,
			errMsg:   "不支持的哈希类型",
		},
		{
			name:     "空算法名",
			hashType: "",
			input:    "hello",
			expected: "",
			wantErr:  true,
			errMsg:   "不支持的哈希类型",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := HashEncode(tt.hashType, tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("HashEncode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" && err != nil {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("HashEncode() error = %v, want包含 %v", err, tt.errMsg)
				}
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("HashEncode() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestHashBytes(t *testing.T) {
	tests := []struct {
		name     string
		hashType string
		input    []byte
		expected string
		wantErr  bool
	}{
		{
			name:     "MD5",
			hashType: "md5",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "5d41402abc4b2a76b9719d911017c592",
			wantErr:  false,
		},
		{
			name:     "SHA256",
			hashType: "sha256",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
			wantErr:  false,
		},
		{
			name:     "不支持的算法",
			hashType: "unknown",
			input:    []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := HashBytes(tt.hashType, tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("HashBytes() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("HashBytes() = %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestHashFile(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		hashType string
		content  string
		expected string
		wantErr  bool
	}{
		{
			name:     "MD5文件",
			hashType: "md5",
			content:  "hello world",
			// 注意：无换行的 "hello world" 的 MD5（旧期望值 5eb63bbb44179a3... 是 echo 管道带 \n 的结果）
			expected: "5eb63bbbe01eeed093cb22bb8f5acdc3",
			wantErr:  false,
		},
		{
			name:     "SHA256文件",
			hashType: "sha256",
			content:  "hello world",
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
			wantErr:  false,
		},
		{
			name:     "不支持的算法",
			hashType: "unknown",
			content:  "hello",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filepath := filepath.Join(tmpDir, tt.name+".txt")
			err := os.WriteFile(filepath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("创建临时文件失败: %v", err)
			}

			result, err := HashFile(tt.hashType, filepath)
			if (err != nil) != tt.wantErr {
				t.Errorf("HashFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && result != tt.expected {
				t.Errorf("HashFile() = %s, want %s", result, tt.expected)
			}
		})
	}

	t.Run("文件不存在", func(t *testing.T) {
		_, err := HashFile("md5", "/path/to/nonexistent/file.txt")
		if err == nil {
			t.Error("HashFile() 应该返回错误，但没有")
		}
	})
}

// ========== 集成测试 ==========

func TestHashConsistency(t *testing.T) {
	t.Run("相同输入相同哈希算法应该产生相同结果", func(t *testing.T) {
		input := "hello world"

		md5Str := Md5Encode(input)
		md5Bytes := Md5Bytes([]byte(input))
		if md5Str != md5Bytes {
			t.Errorf("Md5Encode 和 Md5Bytes 结果不一致: %s != %s", md5Str, md5Bytes)
		}

		sha1Str := Sha1Encode(input)
		sha1Bytes := Sha1Bytes([]byte(input))
		if sha1Str != sha1Bytes {
			t.Errorf("Sha1Encode 和 Sha1Bytes 结果不一致")
		}
	})

	t.Run("通用函数和专用函数结果一致", func(t *testing.T) {
		input := "test string"

		md5Special, _ := HashEncode("md5", input)
		md5Direct := Md5Encode(input)
		if md5Special != md5Direct {
			t.Errorf("HashEncode(md5) 和 Md5Encode 结果不一致")
		}

		sha256Special, _ := HashEncode("sha256", input)
		sha256Direct := Sha256Encode(input)
		if sha256Special != sha256Direct {
			t.Errorf("HashEncode(sha256) 和 Sha256Encode 结果不一致")
		}
	})
}

func TestHashLength(t *testing.T) {
	tests := []struct {
		name     string
		hashFunc func(string) string
		expected int
	}{
		{
			name:     "MD5长度",
			hashFunc: Md5Encode,
			expected: 32, // 128 bits = 32 hex chars
		},
		{
			name:     "SHA1长度",
			hashFunc: Sha1Encode,
			expected: 40, // 160 bits = 40 hex chars
		},
		{
			name:     "SHA224长度",
			hashFunc: Sha224Encode,
			expected: 56, // 224 bits = 56 hex chars
		},
		{
			name:     "SHA256长度",
			hashFunc: Sha256Encode,
			expected: 64, // 256 bits = 64 hex chars
		},
		{
			name:     "SHA384长度",
			hashFunc: Sha384Encode,
			expected: 96, // 384 bits = 96 hex chars
		},
		{
			name:     "SHA512长度",
			hashFunc: Sha512Encode,
			expected: 128, // 512 bits = 128 hex chars
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.hashFunc("test")
			if len(result) != tt.expected {
				t.Errorf("哈希长度错误: got %d, want %d", len(result), tt.expected)
			}
		})
	}
}

func TestHashDifferentInputs(t *testing.T) {
	t.Run("不同输入应该产生不同哈希", func(t *testing.T) {
		inputs := []string{"hello", "world", "test", "example"}
		hashes := make(map[string]string)

		for _, input := range inputs {
			hash := Md5Encode(input)
			if hashes[hash] != "" {
				t.Errorf("哈希冲突: %s 和 %s 产生了相同的 MD5 哈希", hashes[hash], input)
			}
			hashes[hash] = input
		}
	})

	t.Run("微小差异应该导致完全不同的哈希", func(t *testing.T) {
		input1 := "hello world"
		input2 := "hello world!"
		input3 := "Hello World"

		hash1 := Sha256Encode(input1)
		hash2 := Sha256Encode(input2)
		hash3 := Sha256Encode(input3)

		if hash1 == hash2 {
			t.Error("hello world 和 hello world! 产生了相同的 SHA256 哈希")
		}
		if hash1 == hash3 {
			t.Error("hello world 和 Hello World 产生了相同的 SHA256 哈希")
		}
	})
}

func TestFileHashConsistency(t *testing.T) {
	tmpDir := t.TempDir()
	content := "consistent test data"
	filepath := filepath.Join(tmpDir, "test.txt")

	err := os.WriteFile(filepath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	t.Run("文件哈希应该与内容哈希一致", func(t *testing.T) {
		fileHash, err := Md5File(filepath)
		if err != nil {
			t.Fatalf("Md5File 失败: %v", err)
		}

		contentHash := Md5Encode(content)
		if fileHash != contentHash {
			t.Errorf("文件哈希和内容哈希不一致: %s != %s", fileHash, contentHash)
		}
	})

	t.Run("多次计算应该产生相同结果", func(t *testing.T) {
		hash1, err1 := Md5File(filepath)
		hash2, err2 := Md5File(filepath)

		if err1 != nil || err2 != nil {
			t.Fatalf("Md5File 失败: %v, %v", err1, err2)
		}

		if hash1 != hash2 {
			t.Errorf("多次计算哈希结果不一致: %s != %s", hash1, hash2)
		}
	})
}

func TestLargeFileHash(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建 1MB 的文件
	largeContent := strings.Repeat("a", 1024*1024)
	filepath := filepath.Join(tmpDir, "large.txt")
	err := os.WriteFile(filepath, []byte(largeContent), 0644)
	if err != nil {
		t.Fatalf("创建大文件失败: %v", err)
	}

	t.Run("大文件MD5", func(t *testing.T) {
		hash, err := Md5File(filepath)
		if err != nil {
			t.Errorf("Md5File 失败: %v", err)
		}
		if len(hash) != 32 {
			t.Errorf("MD5 哈希长度错误: got %d, want 32", len(hash))
		}
	})

	t.Run("大文件SHA256", func(t *testing.T) {
		hash, err := Sha256File(filepath)
		if err != nil {
			t.Errorf("Sha256File 失败: %v", err)
		}
		if len(hash) != 64 {
			t.Errorf("SHA256 哈希长度错误: got %d, want 64", len(hash))
		}
	})
}

// ========== 边界测试 ==========

func TestCryptoEdgeCases(t *testing.T) {
	t.Run("超长字符串", func(t *testing.T) {
		longString := strings.Repeat("test", 10000)
		result := Md5Encode(longString)
		if len(result) != 32 {
			t.Errorf("超长字符串 MD5 长度错误: got %d, want 32", len(result))
		}
	})

	t.Run("Unicode字符", func(t *testing.T) {
		unicode := "🎉🔥💻😊🚀"
		result := Sha256Encode(unicode)
		if len(result) != 64 {
			t.Errorf("Unicode 字符 SHA256 长度错误")
		}
	})

	t.Run("混合编码", func(t *testing.T) {
		mixed := "abc123!@#中文😊"
		result := Sha512Encode(mixed)
		if len(result) != 128 {
			t.Errorf("混合编码 SHA512 长度错误")
		}
	})

	t.Run("特殊空白字符", func(t *testing.T) {
		special := " \t\n\r"
		result := Md5Encode(special)
		if len(result) != 32 {
			t.Errorf("特殊空白字符 MD5 长度错误")
		}
	})
}

// ========== 基准测试 ==========

func BenchmarkMd5Encode(b *testing.B) {
	str := "hello world"
	for i := 0; i < b.N; i++ {
		Md5Encode(str)
	}
}

func BenchmarkSha1Encode(b *testing.B) {
	str := "hello world"
	for i := 0; i < b.N; i++ {
		Sha1Encode(str)
	}
}

func BenchmarkSha256Encode(b *testing.B) {
	str := "hello world"
	for i := 0; i < b.N; i++ {
		Sha256Encode(str)
	}
}

func BenchmarkSha512Encode(b *testing.B) {
	str := "hello world"
	for i := 0; i < b.N; i++ {
		Sha512Encode(str)
	}
}

func BenchmarkMd5Bytes(b *testing.B) {
	data := []byte("hello world")
	for i := 0; i < b.N; i++ {
		Md5Bytes(data)
	}
}

func BenchmarkSha256Bytes(b *testing.B) {
	data := []byte("hello world")
	for i := 0; i < b.N; i++ {
		Sha256Bytes(data)
	}
}

func BenchmarkHashEncode(b *testing.B) {
	str := "hello world"
	for i := 0; i < b.N; i++ {
		HashEncode("sha256", str)
	}
}

// ========== AES 加密解密测试 ==========

func TestAES128CBCEncrypt(t *testing.T) {
	key := []byte("1234567890123456") // 16字节
	iv := []byte("1234567890123456")  // 16字节
	text := []byte("Hello, World!")

	// 测试加密
	ciphertext, err := AES128CBCEncrypt(text, key, iv)
	if err != nil {
		t.Fatalf("AES128CBCEncrypt error: %v", err)
	}
	if ciphertext == "" {
		t.Fatal("AES128CBCEncrypt returned empty string")
	}

	// 测试解密
	plaintext, err := AES128CBCDecrypt(ciphertext, key, iv)
	if err != nil {
		t.Fatalf("AES128CBCDecrypt error: %v", err)
	}
	if plaintext != string(text) {
		t.Fatalf("AES128CBCDecrypt = %v, want %v", plaintext, string(text))
	}
}

func TestAES128CBCDecrypt(t *testing.T) {
	// 测试完整的加密解密流程
	s := []byte("sjFyCX3F5/rKR8+uo5DGqmDkpqBEbevuAmn91nCAAvpVUkHbchvl2jMbTW06NFiwTzWALbzkJ3+WO3Mv7Ehzw2z6YLvGmo/CM6SS2PY3z/4C7DH8wluVvk9Nteq48hJ1+48Ch2GG61I4j8pTROiRG7431tIQHePF4b9m9pFIkSHedPqje8scVMq18aKZkQyXprBJ80WITJiRMRFntuYLZ4kcs8j70Fl9busv21RhgGDi2fPAdqW5stww2ogp9EeFYJaYuBRHLxD/sk5Yq2FrGnor+PnVN4SmJw8VzKpMO4YR6EARpYyWjr4jWN2uQVpMIRAfY0os0uwD/ZUZI2jh6NVhPKJaOJRdJvvDIy1h+Y/kXTiA+DVPpB1A/GREQDbaC3H3pdTNy6KY0EVlU2i+Wnt5oKdyhf9uMbW564ODncxLOuxt4qMk8+Ai/lOPTPLH0yotbqy2nirf5sZCZcZzeW/ZDFVnMcGxw8buibtnizLHMdYqBtuZ0Ln+WyLL+Jyl8Xl30X0BAlH+mnXvGa02kPRPI3gdcbxBbbwxLWKVIDngEF/XIOoG1yZuVKP2m0aN8uV54pAMJBRxzB/fFLF6N+rjDe0btRYqxbR4oRonH0zlpazKwWyqeJx5nsHzGibUsfTeJBgM1Ad09RLrhGZ8SpMApWnc4/ep8lNno0JNQ8+zBNd3kn79wwG6uifJzU2TM/YkLCEd94q+pItkNfDsHyfpPx7ggFr/vnaFNnBso9mmqAJ74CSgpQiXeB5yEXN7L4kJJ7vsc3uEvBSHoer7QgbtwYzy1A/pAH2TafxGfWqRqtl880OPot3CUY79QDUK5A5x8Cbi99N2YeTseH39PjJMfr/yiYOu0lCdrpsi65jjSz3rcX3uqv1eHxlU6PqBqJ283Hl7Esx5B/3jAPOhkLULjA1gTKqYAlEgNtzQU/z8cjCZ2RVXFfGv46kyo5FCj+pBQi/MRxOgOcmmWDsxToHaIvwbhSNcJeBxWieWoiHkNJ5dJSI3Mb5eyCh8oVsw4xSm3LGk32GzDV2yjqG4rOLhVnAiKZmsGM07Epa8Y5/qPoA+LB3nxRagc3usNbw92b8KoiDyef2SBC30ibGM7WtK6OQm9GAHr3lpnb8Y0CEDK5SrA68MpTGk6aOG9ZetWLuV6TevXhnmvAGbJMRG7EsgpjsLIQIbkqOA9S7IWcI=")
	content, err := AES128CBCDecrypt(string(s), []byte("Eovu3Lw3QSF2qzUZ"), []byte("5nP8Dmm4bcQmzZti"))
	if err != nil {
		t.Fatalf("AES128CBCDecrypt error: %v", err)
	}
	if content == "" {
		t.Fatal("AES128CBCDecrypt returned empty string")
	}
	log.InfoLogf("解密内容: %s", content)
}
