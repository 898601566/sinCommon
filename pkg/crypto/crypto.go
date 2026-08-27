// Package crypto 提供加密和哈希相关功能
package crypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
)

// ==================== 通用哈希函数 ====================

// hashBytes 使用哈希器计算字节数组的哈希值（共享函数）
func hashBytes(h hash.Hash, data []byte) string {
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// hashString 使用哈希器计算字符串的哈希值（共享函数）
func hashString(h hash.Hash, s string) string {
	return hashBytes(h, []byte(s))
}

// ==================== MD5 哈希函数 ====================

// Md5Encode 计算 MD5 哈希值
// 示例：Md5Encode("hello") -> "5d41402abc4b2a76b9719d911017c592"
func Md5Encode(str string) string {
	return hashString(md5.New(), str)
}

// Md5File 计算文件的 MD5 哈希值
// 返回错误如果文件读取失败
func Md5File(filepath string) (string, error) {
	return hashFile(md5.New(), filepath)
}

// Md5Bytes 计算字节数组的 MD5 哈希值
func Md5Bytes(data []byte) string {
	return hashBytes(md5.New(), data)
}

// ==================== SHA1 哈希函数 ====================

// Sha1Encode 计算 SHA1 哈希值
// 示例：Sha1Encode("hello") -> "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d"
func Sha1Encode(str string) string {
	return hashString(sha1.New(), str)
}

// Sha1File 计算文件的 SHA1 哈希值
func Sha1File(filepath string) (string, error) {
	return hashFile(sha1.New(), filepath)
}

// Sha1Bytes 计算字节数组的 SHA1 哈希值
func Sha1Bytes(data []byte) string {
	return hashBytes(sha1.New(), data)
}

// ==================== SHA256 哈希函数 ====================

// Sha256Encode 计算 SHA256 哈希值
// 示例：Sha256Encode("hello") -> "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
func Sha256Encode(str string) string {
	return hashString(sha256.New(), str)
}

// Sha256File 计算文件的 SHA256 哈希值
func Sha256File(filepath string) (string, error) {
	return hashFile(sha256.New(), filepath)
}

// Sha256Bytes 计算字节数组的 SHA256 哈希值
func Sha256Bytes(data []byte) string {
	return hashBytes(sha256.New(), data)
}

// ==================== SHA512 哈希函数 ====================

// Sha512Encode 计算 SHA512 哈希值
func Sha512Encode(str string) string {
	return hashString(sha512.New(), str)
}

// Sha512File 计算文件的 SHA512 哈希值
func Sha512File(filepath string) (string, error) {
	return hashFile(sha512.New(), filepath)
}

// Sha512Bytes 计算字节数组的 SHA512 哈希值
func Sha512Bytes(data []byte) string {
	return hashBytes(sha512.New(), data)
}

// ==================== SHA256/224 哈希函数 ====================

// Sha224Encode 计算 SHA224 哈希值
func Sha224Encode(str string) string {
	return hashString(sha256.New224(), str)
}

// Sha224File 计算文件的 SHA224 哈希值
func Sha224File(filepath string) (string, error) {
	return hashFile(sha256.New224(), filepath)
}

// Sha224Bytes 计算字节数组的 SHA224 哈希值
func Sha224Bytes(data []byte) string {
	return hashBytes(sha256.New224(), data)
}

// ==================== SHA512/384 哈希函数 ====================

// Sha384Encode 计算 SHA384 哈希值
func Sha384Encode(str string) string {
	return hashString(sha512.New384(), str)
}

// Sha384File 计算文件的 SHA384 哈希值
func Sha384File(filepath string) (string, error) {
	return hashFile(sha512.New384(), filepath)
}

// Sha384Bytes 计算字节数组的 SHA384 哈希值
func Sha384Bytes(data []byte) string {
	return hashBytes(sha512.New384(), data)
}

// ==================== 格式化哈希函数 ====================

// Md5Encodef 格式化参数后计算 MD5 哈希值
func Md5Encodef(format string, args ...any) string {
	return Md5Encode(fmt.Sprintf(format, args...))
}

// Sha1Encodef 格式化参数后计算 SHA1 哈希值
func Sha1Encodef(format string, args ...any) string {
	return Sha1Encode(fmt.Sprintf(format, args...))
}

// Sha256Encodef 格式化参数后计算 SHA256 哈希值
func Sha256Encodef(format string, args ...any) string {
	return Sha256Encode(fmt.Sprintf(format, args...))
}

// Sha512Encodef 格式化参数后计算 SHA512 哈希值
func Sha512Encodef(format string, args ...any) string {
	return Sha512Encode(fmt.Sprintf(format, args...))
}

// Sha224Encodef 格式化参数后计算 SHA224 哈希值
func Sha224Encodef(format string, args ...any) string {
	return Sha224Encode(fmt.Sprintf(format, args...))
}

// Sha384Encodef 格式化参数后计算 SHA384 哈希值
func Sha384Encodef(format string, args ...any) string {
	return Sha384Encode(fmt.Sprintf(format, args...))
}
