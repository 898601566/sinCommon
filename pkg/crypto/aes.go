package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"bytes"
)

// ==================== AES 加密解密函数 ====================

// AES128CBCEncrypt AES 128位 CBC模式加密
// text: 待加密的明文
// key: 密钥，长度必须为16字节
// iv: 初始化向量，长度必须为16字节
// 返回: Base64编码的密文
func AES128CBCEncrypt(text []byte, key []byte, iv []byte) (string, error) {
	// 生成cipher.Block 数据块
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	// 填充内容，如果不足16位字符
	blockSize := block.BlockSize()
	originData := pad(text, blockSize)
	// 加密方式
	blockMode := cipher.NewCBCEncrypter(block, iv)
	// 加密，输出到[]byte数组
	cryptS := make([]byte, len(originData))
	blockMode.CryptBlocks(cryptS, originData)
	return base64.StdEncoding.EncodeToString(cryptS), nil
}

// pad PKCS7填充，将数据填充到blockSize的整数倍
func pad(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// AES128CBCDecrypt AES 128位 CBC模式解密
// text: Base64编码的密文
// key: 密钥，长度必须为16字节
// iv: 初始化向量，长度必须为16字节
// 返回: 解密后的明文
func AES128CBCDecrypt(text string, key []byte, iv []byte) (string, error) {
	decodeData, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", err
	}
	// 生成密码数据块cipher.Block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	// 解密模式
	blockMode := cipher.NewCBCDecrypter(block, iv)
	// 输出到[]byte数组
	originData := make([]byte, len(decodeData))
	blockMode.CryptBlocks(originData, decodeData)
	// 去除填充，并返回
	return string(unpad(originData)), nil
}

// unpad 去除PKCS7填充
func unpad(ciphertext []byte) []byte {
	length := len(ciphertext)
	if length == 0 {
		return ciphertext
	}
	// 去掉最后一次的padding
	unpadding := int(ciphertext[length-1])
	if unpadding > length {
		return ciphertext
	}
	return ciphertext[:(length - unpadding)]
}
