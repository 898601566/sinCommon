# pkg/crypto - 加密组件

## 概述

提供常用的哈希算法和 AES 加密功能，支持文件哈希计算。

**文件位置**: `sin/common/pkg/crypto/`

**复用价值**: ⭐⭐⭐⭐⭐

## 核心功能

- **哈希算法**: MD5、SHA1、SHA256/224、SHA512/384
- **AES 加密**: AES-128-CBC 加密解密
- **文件哈希**: 计算文件的哈希值
- **格式化哈希**: 支持格式化字符串的哈希

## API 接口

### MD5 哈希

```go
func Md5Encode(str string) string
func Md5File(filepath string) (string, error)
func Md5Bytes(data []byte) string
func Md5Encodef(format string, args ...any) string
```

### SHA1 哈希

```go
func Sha1Encode(str string) string
func Sha1File(filepath string) (string, error)
func Sha1Bytes(data []byte) string
func Sha1Encodef(format string, args ...any) string
```

### SHA256 哈希

```go
func Sha256Encode(str string) string
func Sha256File(filepath string) (string, error)
func Sha256Bytes(data []byte) string
func Sha256Encodef(format string, args ...any) string
```

### SHA512 哈希

```go
func Sha512Encode(str string) string
func Sha512File(filepath string) (string, error)
func Sha512Bytes(data []byte) string
func Sha512Encodef(format string, args ...any) string
```

### SHA224/384 哈希

```go
func Sha224Encode(str string) string
func Sha224File(filepath string) (string, error)
func Sha224Bytes(data []byte) string

func Sha384Encode(str string) string
func Sha384File(filepath string) (string, error)
func Sha384Bytes(data []byte) string
```

### 通用哈希

```go
func HashEncode(hashType, str string) (string, error)
func HashFile(hashType, filepath string) (string, error)
func HashBytes(hashType string, data []byte) (string, error)
```

### AES 加密

```go
func AES128CBCEncrypt(text []byte, key []byte, iv []byte) (string, error)
func AES128CBCDecrypt(text string, key []byte, iv []byte) (string, error)
```

## 使用示例

### 字符串哈希

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/crypto"
)

func main() {
    // MD5 哈希
    md5Hash := crypto.Md5Encode("hello world")
    fmt.Printf("MD5: %s\n", md5Hash)

    // SHA256 哈希（推荐）
    sha256Hash := crypto.Sha256Encode("hello world")
    fmt.Printf("SHA256: %s\n", sha256Hash)

    // SHA512 哈希
    sha512Hash := crypto.Sha512Encode("hello world")
    fmt.Printf("SHA512: %s\n", sha512Hash)
}
```

### 文件哈希

```go
// 计算文件哈希
hash, err := crypto.Md5File("data.bin")
if err != nil {
    log.ErrorLogf("计算文件哈希失败: %v", err)
    return
}
fmt.Printf("文件哈希: %s\n", hash)
```

### 格式化哈希

```go
// 格式化哈希
userID := 12345
hash := crypto.Md5Encodef("user_%d_token", userID)
fmt.Printf("用户Token: %s\n", hash)
```

### AES 加密

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/pkg/crypto"
)

func main() {
    plaintext := []byte("sensitive data")

    // 16字节密钥和初始化向量
    key := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
                    0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F, 0x10}
    iv := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
                   0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F}

    // 加密
    ciphertext, err := crypto.AES128CBCEncrypt(plaintext, key, iv)
    if err != nil {
        panic(err)
    }
    fmt.Printf("密文: %s\n", ciphertext)

    // 解密
    decrypted, err := crypto.AES128CBCDecrypt(ciphertext, key, iv)
    if err != nil {
        panic(err)
    }
    fmt.Printf("明文: %s\n", decrypted)
}
```

### 通用哈希函数

```go
// 根据类型选择哈希算法
hash1, _ := crypto.HashEncode("md5", "data")
hash2, _ := crypto.HashEncode("sha256", "data")
hash3, _ := crypto.HashEncode("sha512", "data")
```

## 哈希算法对比

| 算法 | 输出长度 | 安全性 | 速度 | 使用场景 |
|-----|---------|--------|------|---------|
| MD5 | 128位 | 低 | 快 | 校验和、非安全场景 |
| SHA1 | 160位 | 低 | 快 | 已不推荐 |
| SHA256 | 256位 | 高 | 中 | 推荐用于密码存储 |
| SHA512 | 512位 | 很高 | 慢 | 最高安全需求 |
| SHA224 | 224位 | 中 | 中 | 折中的安全性和性能 |
| SHA384 | 384位 | 很高 | 中 | 比SHA512快 |

## 使用场景

1. **密码存储** - 使用 SHA256/SHA512 哈希密码
2. **数据完整性** - 使用 SHA256 验证数据未被篡改
3. **文件校验** - 使用 MD5/SHA256 计算文件哈希
4. **加密通信** - 使用 AES 加密敏感数据

## 注意事项

1. **哈希选择** - 安全场景使用 SHA256 及以上
2. **密钥管理** - AES 密钥和 IV 需要安全保管
3. **密钥长度** - AES-128 需要 16 字节密钥和 IV
4. **MD5 不安全** - MD5 已被破解，安全场景不要使用
5. **盐值** - 密码存储建议加盐
