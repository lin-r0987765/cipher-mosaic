// Package cipher 提供多種古典與現代加密演算法的實作
package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Algorithm 定義加密演算法的介面
type Algorithm interface {
	Name() string
	Description() string
	Encrypt(plaintext []byte, key string) ([]byte, error)
	Decrypt(ciphertext []byte, key string) ([]byte, error)
}

// Registry 管理所有已註冊的加密演算法
type Registry struct {
	algorithms map[string]Algorithm
}

// NewRegistry 建立新的演算法註冊表
func NewRegistry() *Registry {
	r := &Registry{
		algorithms: make(map[string]Algorithm),
	}
	// 註冊預設演算法
	r.Register(&CaesarCipher{})
	r.Register(&VigenereCipher{})
	r.Register(&XORCipher{})
	r.Register(&AESCipher{})
	r.Register(&AtbashCipher{})
	r.Register(&RailFenceCipher{})
	return r
}

// Register 註冊新的加密演算法
func (r *Registry) Register(algo Algorithm) {
	r.algorithms[algo.Name()] = algo
}

// Get 取得指定名稱的演算法
func (r *Registry) Get(name string) (Algorithm, error) {
	algo, ok := r.algorithms[name]
	if !ok {
		return nil, fmt.Errorf("未找到演算法: %s", name)
	}
	return algo, nil
}

// List 列出所有已註冊的演算法
func (r *Registry) List() []Algorithm {
	result := make([]Algorithm, 0, len(r.algorithms))
	for _, algo := range r.algorithms {
		result = append(result, algo)
	}
	return result
}

// ========== 凱撒密碼 ==========

// CaesarCipher 凱撒密碼 - 最古老的替換密碼之一
type CaesarCipher struct{}

func (c *CaesarCipher) Name() string        { return "caesar" }
func (c *CaesarCipher) Description() string { return "凱撒密碼 — 將每個字母偏移固定位數的古典替換密碼" }

func (c *CaesarCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
	shift := keyToShift(key)
	result := make([]byte, len(plaintext))
	for i, b := range plaintext {
		result[i] = shiftByte(b, shift)
	}
	return result, nil
}

func (c *CaesarCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	shift := keyToShift(key)
	result := make([]byte, len(ciphertext))
	for i, b := range ciphertext {
		result[i] = shiftByte(b, -shift)
	}
	return result, nil
}

func keyToShift(key string) int {
	if len(key) == 0 {
		return 3 // 預設偏移量
	}
	shift := 0
	for _, ch := range key {
		shift += int(ch)
	}
	return shift % 26
}

func shiftByte(b byte, shift int) byte {
	shift = ((shift % 26) + 26) % 26
	if b >= 'A' && b <= 'Z' {
		return byte((int(b-'A')+shift)%26) + 'A'
	}
	if b >= 'a' && b <= 'z' {
		return byte((int(b-'a')+shift)%26) + 'a'
	}
	return b
}

// ========== 維吉尼亞密碼 ==========

// VigenereCipher 維吉尼亞密碼 - 多表替換密碼
type VigenereCipher struct{}

func (v *VigenereCipher) Name() string        { return "vigenere" }
func (v *VigenereCipher) Description() string { return "維吉尼亞密碼 — 使用關鍵字的多表替換密碼，曾被稱為「不可破解的密碼」" }

func (v *VigenereCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
	if len(key) == 0 {
		return nil, errors.New("維吉尼亞密碼需要一個金鑰")
	}
	keyBytes := []byte(strings.ToLower(key))
	result := make([]byte, len(plaintext))
	ki := 0
	for i, b := range plaintext {
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
			shift := int(keyBytes[ki%len(keyBytes)] - 'a')
			result[i] = shiftByte(b, shift)
			ki++
		} else {
			result[i] = b
		}
	}
	return result, nil
}

func (v *VigenereCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	if len(key) == 0 {
		return nil, errors.New("維吉尼亞密碼需要一個金鑰")
	}
	keyBytes := []byte(strings.ToLower(key))
	result := make([]byte, len(ciphertext))
	ki := 0
	for i, b := range ciphertext {
		if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
			shift := int(keyBytes[ki%len(keyBytes)] - 'a')
			result[i] = shiftByte(b, -shift)
			ki++
		} else {
			result[i] = b
		}
	}
	return result, nil
}

// ========== XOR 密碼 ==========

// XORCipher XOR 位元運算密碼
type XORCipher struct{}

func (x *XORCipher) Name() string        { return "xor" }
func (x *XORCipher) Description() string { return "XOR 密碼 — 使用位元互斥或運算的對稱加密法" }

func (x *XORCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
	if len(key) == 0 {
		return nil, errors.New("XOR 密碼需要一個金鑰")
	}
	keyBytes := []byte(key)
	result := make([]byte, len(plaintext))
	for i, b := range plaintext {
		result[i] = b ^ keyBytes[i%len(keyBytes)]
	}
	return result, nil
}

func (x *XORCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	// XOR 加密與解密是相同的操作
	return x.Encrypt(ciphertext, key)
}

// ========== AES 加密 ==========

// AESCipher AES-256 現代加密標準
type AESCipher struct{}

func (a *AESCipher) Name() string        { return "aes" }
func (a *AESCipher) Description() string { return "AES-256 — 進階加密標準，當今最廣泛使用的對稱加密演算法" }

func (a *AESCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
	hash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return nil, fmt.Errorf("建立 AES 區塊失敗: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("建立 GCM 失敗: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("產生隨機數失敗: %w", err)
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func (a *AESCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	hash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return nil, fmt.Errorf("建立 AES 區塊失敗: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("建立 GCM 失敗: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("密文太短")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// ========== 阿特巴什密碼 ==========

// AtbashCipher 阿特巴什密碼 - 希伯來字母倒序替換
type AtbashCipher struct{}

func (a *AtbashCipher) Name() string        { return "atbash" }
func (a *AtbashCipher) Description() string { return "阿特巴什密碼 — 源自希伯來文的字母倒序替換密碼（A↔Z, B↔Y...）" }

func (a *AtbashCipher) Encrypt(plaintext []byte, _ string) ([]byte, error) {
	result := make([]byte, len(plaintext))
	for i, b := range plaintext {
		if b >= 'A' && b <= 'Z' {
			result[i] = 'Z' - (b - 'A')
		} else if b >= 'a' && b <= 'z' {
			result[i] = 'z' - (b - 'a')
		} else {
			result[i] = b
		}
	}
	return result, nil
}

func (a *AtbashCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	// 阿特巴什是自身的逆運算
	return a.Encrypt(ciphertext, key)
}

// ========== 柵欄密碼 ==========

// RailFenceCipher 柵欄密碼 - 鋸齒形轉置密碼
type RailFenceCipher struct{}

func (r *RailFenceCipher) Name() string        { return "railfence" }
func (r *RailFenceCipher) Description() string { return "柵欄密碼 — 將明文以鋸齒形排列後按行讀取的轉置密碼" }

func (r *RailFenceCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
	rails := keyToRails(key)
	if rails < 2 {
		rails = 3
	}
	if len(plaintext) == 0 {
		return []byte{}, nil
	}

	fence := make([][]byte, rails)
	for i := range fence {
		fence[i] = make([]byte, 0)
	}

	rail := 0
	direction := 1
	for _, b := range plaintext {
		fence[rail] = append(fence[rail], b)
		rail += direction
		if rail == rails-1 || rail == 0 {
			direction = -direction
		}
	}

	result := make([]byte, 0, len(plaintext))
	for _, row := range fence {
		result = append(result, row...)
	}
	return result, nil
}

func (r *RailFenceCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
	rails := keyToRails(key)
	if rails < 2 {
		rails = 3
	}
	n := len(ciphertext)
	if n == 0 {
		return []byte{}, nil
	}

	// 計算每個柵欄的長度
	lengths := make([]int, rails)
	rail := 0
	direction := 1
	for i := 0; i < n; i++ {
		lengths[rail]++
		rail += direction
		if rail == rails-1 || rail == 0 {
			direction = -direction
		}
	}

	// 分配每個柵欄的字元
	fence := make([][]byte, rails)
	idx := 0
	for i := 0; i < rails; i++ {
		fence[i] = ciphertext[idx : idx+lengths[i]]
		idx += lengths[i]
	}

	// 按鋸齒順序讀取
	result := make([]byte, n)
	railIdx := make([]int, rails)
	rail = 0
	direction = 1
	for i := 0; i < n; i++ {
		result[i] = fence[rail][railIdx[rail]]
		railIdx[rail]++
		rail += direction
		if rail == rails-1 || rail == 0 {
			direction = -direction
		}
	}
	return result, nil
}

func keyToRails(key string) int {
	if len(key) == 0 {
		return 3
	}
	rails := 0
	for _, ch := range key {
		rails += int(ch)
	}
	rails = (rails % 8) + 2 // 2~9 個柵欄
	return rails
}
