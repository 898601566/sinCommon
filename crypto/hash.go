package crypto

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
)

// ==================== 通用哈希函数 ====================

// HashEncode 使用指定哈希算法计算字符串哈希值
// hashType 支持: "md5", "sha1", "sha256", "sha512", "sha224", "sha384"
func HashEncode(hashType, str string) (string, error) {
	hasher, err := getHasher(hashType)
	if err != nil {
		return "", err
	}
	hasher.Write([]byte(str))
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// HashFile 使用指定哈希算法计算文件哈希值
func HashFile(hashType, filepath string) (string, error) {
	hasher, err := getHasher(hashType)
	if err != nil {
		return "", err
	}
	return hashFile(hasher, filepath)
}

// HashBytes 使用指定哈希算法计算字节数组哈希值
func HashBytes(hashType string, data []byte) (string, error) {
	hasher, err := getHasher(hashType)
	if err != nil {
		return "", err
	}
	hasher.Write(data)
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// getHasher 根据类型返回哈希器
func getHasher(hashType string) (hash.Hash, error) {
	switch hashType {
	case "md5":
		return md5.New(), nil
	case "sha1":
		return sha1.New(), nil
	case "sha256":
		return sha256.New(), nil
	case "sha512":
		return sha512.New(), nil
	case "sha224":
		return sha256.New224(), nil
	case "sha384":
		return sha512.New384(), nil
	default:
		return nil, fmt.Errorf("不支持的哈希类型: %s", hashType)
	}
}

// hashFile 通用文件哈希计算函数
func hashFile(hasher hash.Hash, filepath string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
