package tests

import (
	"testing"

	"github.com/lin-r0987765/cipher-mosaic/pkg/cipher"
)

func TestCaesarEncryptDecrypt(t *testing.T) {
	c := &cipher.CaesarCipher{}
	tests := []struct {
		name      string
		plaintext string
		key       string
	}{
		{"基本英文", "Hello World", "key"},
		{"空字串", "", "key"},
		{"純數字", "12345", "abc"},
		{"混合內容", "Hello, World! 123", "secret"},
		{"大寫", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "test"},
		{"小寫", "abcdefghijklmnopqrstuvwxyz", "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := c.Encrypt([]byte(tt.plaintext), tt.key)
			if err != nil {
				t.Fatalf("加密失敗: %v", err)
			}

			decrypted, err := c.Decrypt(encrypted, tt.key)
			if err != nil {
				t.Fatalf("解密失敗: %v", err)
			}

			if string(decrypted) != tt.plaintext {
				t.Errorf("解密結果不符\n期望: %q\n實際: %q", tt.plaintext, string(decrypted))
			}
		})
	}
}

func TestVigenereEncryptDecrypt(t *testing.T) {
	v := &cipher.VigenereCipher{}
	tests := []struct {
		name      string
		plaintext string
		key       string
	}{
		{"基本", "attackatdawn", "lemon"},
		{"混合大小寫", "Hello World", "key"},
		{"帶標點", "Hello, World!", "secret"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := v.Encrypt([]byte(tt.plaintext), tt.key)
			if err != nil {
				t.Fatalf("加密失敗: %v", err)
			}

			decrypted, err := v.Decrypt(encrypted, tt.key)
			if err != nil {
				t.Fatalf("解密失敗: %v", err)
			}

			if string(decrypted) != tt.plaintext {
				t.Errorf("解密結果不符\n期望: %q\n實際: %q", tt.plaintext, string(decrypted))
			}
		})
	}
}

func TestVigenereEmptyKey(t *testing.T) {
	v := &cipher.VigenereCipher{}
	_, err := v.Encrypt([]byte("test"), "")
	if err == nil {
		t.Error("空金鑰應回傳錯誤")
	}
}

func TestXOREncryptDecrypt(t *testing.T) {
	x := &cipher.XORCipher{}
	plaintext := "This is a secret message!"
	key := "xorkey"

	encrypted, err := x.Encrypt([]byte(plaintext), key)
	if err != nil {
		t.Fatalf("加密失敗: %v", err)
	}

	decrypted, err := x.Decrypt(encrypted, key)
	if err != nil {
		t.Fatalf("解密失敗: %v", err)
	}

	if string(decrypted) != plaintext {
		t.Errorf("解密結果不符\n期望: %q\n實際: %q", plaintext, string(decrypted))
	}
}

func TestAESEncryptDecrypt(t *testing.T) {
	a := &cipher.AESCipher{}
	tests := []struct {
		name      string
		plaintext string
		key       string
	}{
		{"短訊息", "Hi", "password"},
		{"長訊息", "This is a longer message for AES encryption testing", "strongkey123"},
		{"中文", "這是一段中文測試訊息", "密碼"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := a.Encrypt([]byte(tt.plaintext), tt.key)
			if err != nil {
				t.Fatalf("加密失敗: %v", err)
			}

			decrypted, err := a.Decrypt(encrypted, tt.key)
			if err != nil {
				t.Fatalf("解密失敗: %v", err)
			}

			if string(decrypted) != tt.plaintext {
				t.Errorf("解密結果不符\n期望: %q\n實際: %q", tt.plaintext, string(decrypted))
			}
		})
	}
}

func TestAESWrongKey(t *testing.T) {
	a := &cipher.AESCipher{}
	encrypted, err := a.Encrypt([]byte("secret data"), "correctkey")
	if err != nil {
		t.Fatalf("加密失敗: %v", err)
	}

	_, err = a.Decrypt(encrypted, "wrongkey")
	if err == nil {
		t.Error("使用錯誤金鑰解密應回傳錯誤")
	}
}

func TestAtbashEncryptDecrypt(t *testing.T) {
	a := &cipher.AtbashCipher{}
	plaintext := "Hello World"

	encrypted, err := a.Encrypt([]byte(plaintext), "")
	if err != nil {
		t.Fatalf("加密失敗: %v", err)
	}

	decrypted, err := a.Decrypt(encrypted, "")
	if err != nil {
		t.Fatalf("解密失敗: %v", err)
	}

	if string(decrypted) != plaintext {
		t.Errorf("解密結果不符\n期望: %q\n實際: %q", plaintext, string(decrypted))
	}
}

func TestAtbashKnownValues(t *testing.T) {
	a := &cipher.AtbashCipher{}
	encrypted, _ := a.Encrypt([]byte("ABC"), "")
	if string(encrypted) != "ZYX" {
		t.Errorf("Atbash(ABC) 應為 ZYX，實際: %q", string(encrypted))
	}
}

func TestRailFenceEncryptDecrypt(t *testing.T) {
	r := &cipher.RailFenceCipher{}
	tests := []struct {
		name      string
		plaintext string
		key       string
	}{
		{"基本", "WEAREDISCOVEREDRUNATONCE", "abc"},
		{"短文", "Hello", "key"},
		{"帶空格", "Hello World Test", "rail"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encrypted, err := r.Encrypt([]byte(tt.plaintext), tt.key)
			if err != nil {
				t.Fatalf("加密失敗: %v", err)
			}

			decrypted, err := r.Decrypt(encrypted, tt.key)
			if err != nil {
				t.Fatalf("解密失敗: %v", err)
			}

			if string(decrypted) != tt.plaintext {
				t.Errorf("解密結果不符\n期望: %q\n實際: %q", tt.plaintext, string(decrypted))
			}
		})
	}
}

func TestRegistryListAndGet(t *testing.T) {
	r := cipher.NewRegistry()

	algos := r.List()
	if len(algos) != 6 {
		t.Errorf("預期 6 個演算法，實際: %d", len(algos))
	}

	algo, err := r.Get("caesar")
	if err != nil {
		t.Fatalf("取得 caesar 失敗: %v", err)
	}
	if algo.Name() != "caesar" {
		t.Errorf("演算法名稱不符: %s", algo.Name())
	}

	_, err = r.Get("nonexistent")
	if err == nil {
		t.Error("取得不存在的演算法應回傳錯誤")
	}
}
