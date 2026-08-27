# 加密工具使用示例

## 简介

sin/common 提供了完整的加密工具集，包括：
- MD5、SHA1、SHA256、SHA512 等哈希算法
- AES-128 CBC 加解密
- 文件哈希计算
- 格式化字符串哈希

## MD5 哈希

### 基础使用

```go
import "github.com/898601566/sinCommon"

// 计算字符串 MD5
md5Hash := common.Md5Encode("hello")
// 结果: "5d41402abc4b2a76b9719d911017c592"

// 计算字节数组 MD5
data := []byte{0x01, 0x02, 0x03}
md5Hash := common.Md5Bytes(data)

// 计算文件 MD5
md5Hash, err := common.Md5File("/path/to/file.txt")
if err != nil {
    log.Fatal(err)
}
```

### 格式化字符串版本

```go
// 直接对格式化字符串计算 MD5
hash := common.Md5Encodef("user:%s:pass:%s", "alice", "123456")
// 相当于: Md5Encode("user:alice:pass:123456")
```

## SHA 哈希系列

### SHA1

```go
// SHA1 哈希
sha1Hash := common.Sha1Encode("hello")
// 结果: "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d"

// 文件 SHA1
sha1Hash, err := common.Sha1File("/path/to/file.txt")

// 字节数组 SHA1
sha1Hash := common.Sha1Bytes([]byte("hello"))

// 格式化字符串版本
hash := common.Sha1Encodef("data:%d", 12345)
```

### SHA256（推荐）

```go
// SHA256 哈希（安全性更高）
sha256Hash := common.Sha256Encode("hello")
// 结果: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

// 文件 SHA256（校验文件完整性推荐）
sha256Hash, err := common.Sha256File("/path/to/file.txt")

// 格式化字符串版本
hash := common.Sha256Encodef("user:%s:timestamp:%d", "bob", time.Now().Unix())
```

### SHA512

```go
sha512Hash := common.Sha512Encode("hello")
sha512Hash, _ := common.Sha512File("/path/to/file.txt")
hash := common.Sha512Encodef("value:%v", someValue)
```

### SHA224 / SHA384

```go
sha224Hash := common.Sha224Encode("hello")
sha384Hash := common.Sha384Encode("hello")
```

## AES-128 CBC 加解密

### 加密

```go
// 准备数据
plaintext := []byte("Hello, World!")

// 密钥必须是 16 字节（128位）
key := []byte("1234567890123456")

// IV 必须是 16 字节
iv := []byte("1234567890123456")

// 加密
ciphertext, err := common.AES128CBCEncrypt(plaintext, key, iv)
if err != nil {
    log.Fatal(err)
}

fmt.Println("加密结果:", ciphertext)
```

### 解密

```go
// 解密
plaintext, err := common.AES128CBCDecrypt(ciphertext, key, iv)
if err != nil {
    log.Fatal(err)
}

fmt.Println("解密结果:", plaintext)
```

### 完整示例

```go
package main

import (
    "common"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "io"
    "log"
)

func main() {
    // 生成随机密钥和 IV
    key := make([]byte, 16)
    iv := make([]byte, 16)
    if _, err := rand.Read(key); err != nil {
        log.Fatal(err)
    }
    if _, err := rand.Read(iv); err != nil {
        log.Fatal(err)
    }

    plaintext := []byte("这是需要加密的敏感数据")

    // 加密
    ciphertext, err := common.AES128CBCEncrypt(plaintext, key, iv)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("密钥: %s\n", hex.EncodeToString(key))
    fmt.Printf("IV: %s\n", hex.EncodeToString(iv))
    fmt.Printf("密文: %s\n", ciphertext)

    // 解密
    decrypted, err := common.AES128CBCDecrypt(ciphertext, key, iv)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("明文: %s\n", decrypted)
}
```

## 通用哈希接口

```go
// 使用通用接口计算哈希
hash, err := common.HashEncode("sha256", "hello")
hash, err = common.HashFile("sha256", "/path/to/file")
hash, err = common.HashBytes("sha256", []byte("hello"))
```

## 实际应用场景

### 1. 密码存储（推荐使用 SHA256 或更高）

```go
func HashPassword(password string) string {
    salt := generateSalt()
    return common.Sha256Encodef("%s:%s", password, salt)
}

func VerifyPassword(password, hash string) bool {
    // 从数据库获取 salt
    salt := getSaltFromDB()
    computed := common.Sha256Encodef("%s:%s", password, salt)
    return computed == hash
}
```

### 2. 数据签名

```go
func SignData(data map[string]any, secretKey string) string {
    // 按字母顺序排序参数
    sorted := sortParams(data)

    // 拼接字符串
    str := joinParams(sorted)

    // 计算签名
    return common.Sha256Encodef("%s:%s", str, secretKey)
}

func VerifySignature(data map[string]any, signature, secretKey string) bool {
    computed := SignData(data, secretKey)
    return computed == signature
}
```

### 3. 文件校验

```go
func VerifyFileIntegrity(filepath, expectedHash string) (bool, error) {
    actualHash, err := common.Sha256File(filepath)
    if err != nil {
        return false, err
    }
    return actualHash == expectedHash, nil
}
```

### 4. 敏感数据加密

```go
// 加密数据库连接字符串
func EncryptConnectionString(connStr string) (string, error) {
    key := []byte(getEncryptionKey())
    iv := generateIV()

    ciphertext, err := common.AES128CBCEncrypt([]byte(connStr), key, iv)
    if err != nil {
        return "", err
    }

    // 存储 IV 和密文（IV 不需要保密）
    return fmt.Sprintf("%s:%s", hex.EncodeToString(iv), ciphertext), nil
}

func DecryptConnectionString(encrypted string) (string, error) {
    parts := strings.Split(encrypted, ":")
    if len(parts) != 2 {
        return "", fmt.Errorf("invalid encrypted format")
    }

    iv, _ := hex.DecodeString(parts[0])
    ciphertext := parts[1]
    key := []byte(getEncryptionKey())

    return common.AES128CBCDecrypt(ciphertext, key, iv)
}
```

## 安全注意事项

### 1. 密钥管理

```go
// ❌ 错误：硬编码密钥
key := []byte("1234567890123456")

// ✅ 正确：从安全存储读取
key := []byte(os.Getenv("ENCRYPTION_KEY"))
```

### 2. IV 管理

```go
// ❌ 错误：重复使用 IV
iv := []byte("1234567890123456")

// ✅ 正确：每次加密使用新的随机 IV
iv := generateRandomIV()
```

### 3. 哈希算法选择

```go
// ❌ 不推荐：MD5 用于安全相关场景
hash := common.Md5Encode(password)

// ✅ 推荐：SHA256 或更高
hash := common.Sha256Encode(password)
```

## 性能对比

基准测试结果（仅供参考）：
- MD5: ~100 ns/op
- SHA1: ~150 ns/op
- SHA256: ~250 ns/op
- SHA512: ~300 ns/op

选择合适的算法，在安全性和性能之间平衡。
