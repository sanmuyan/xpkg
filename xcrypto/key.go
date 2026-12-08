package xcrypto

import (
	"crypto/hmac"
	"crypto/rand"
	"io"

	"golang.org/x/crypto/hkdf"
	"golang.org/x/crypto/pbkdf2"
)

// GenExtendKey 使用 HKDF 生成扩展密钥
func GenExtendKey(key []byte, salt, info []byte, opts ...KeyOption) ([]byte, error) {
	c := applyKeyOption(opts...)
	h := hkdf.New(c.hash, key, salt, info)
	extendKey := make([]byte, c.keyLen)
	_, err := io.ReadFull(h, extendKey)
	if err != nil {
		return nil, err
	}
	return c.encode(extendKey), nil
}

// GenDeriveKey 使用 KDF 生成派生密钥
func GenDeriveKey(password, salt []byte, opts ...KeyOption) []byte {
	c := applyKeyOption(opts...)
	deriveKey := pbkdf2.Key(password, salt, c.iterations, c.keyLen, c.hash)
	return c.encode(deriveKey)
}

// GenKey 生成随机密钥
func GenKey(opts ...KeyOption) []byte {
	c := applyKeyOption(opts...)
	key := make([]byte, c.keyLen)
	_, _ = rand.Read(key)
	return c.encode(key)
}

// GenSalt 生成随机盐
func GenSalt(opts ...KeyOption) []byte {
	return GenKey(opts...)
}

// GenDEK 生成 DEK（Data Encryption Key，数据加密密钥）
func GenDEK(opts ...KeyOption) []byte {
	return GenKey(opts...)
}

// GenMasterKey 生成主密钥
func GenMasterKey(password, salt []byte, opts ...KeyOption) []byte {
	return GenDeriveKey(password, salt, opts...)
}

// GenPasswordKDFHash 生成密码派生哈希
func GenPasswordKDFHash(password, salt []byte) []byte {
	masterKey := GenMasterKey(password, salt)
	// 使用 masterKey 生成派生哈希，仅需迭代1轮
	masterKeyHash := GenMasterKey(masterKey, password, WithKeyIterations(1))
	return masterKeyHash
}

// ComparePasswordHash 对比密码哈希
func ComparePasswordHash(a, b []byte) bool {
	if len(a) != DefaultKeyLen || len(b) != DefaultKeyLen {
		return false
	}
	return hmac.Equal(a, b)
}

// GenPasswordHKDFHash 生成密码扩展哈希
func GenPasswordHKDFHash(password, salt []byte, info string) ([]byte, error) {
	masterKey := GenMasterKey(password, salt)
	// 使用 masterKey 生成专用的扩展哈希
	masterKeyHash, err := GenExtendKey(masterKey, nil, []byte(info))
	if err != nil {
		return nil, err
	}
	return masterKeyHash, nil
}
