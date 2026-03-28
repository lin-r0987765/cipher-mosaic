# 🔐 Cipher Mosaic — 視覺化加密工具箱

> 讓密碼學變得美麗。將加密後的資料化為絢爛的彩色馬賽克圖案。

```
  ╔════════════════════════════════════════════════╗
  ║ █ ▓ ▒ ░ ▄ ▀ ■ □ █ ▓ ▒ ░ ▄ ▀ ■ □ █ ▓ ▒ ░ ▄ ║
  ║ ▀ ■ □ █ ▓ ▒ ░ ▄ ▀ ■ □ █ ▓ ▒ ░ ▄ ▀ ■ □ █ ▓ ║
  ║ ▒ ░ ▄ ▀ ■ □ █ ▓ ▒ ░ ▄ ▀ ■ □ █ ▓ ▒ ░ ▄ ▀ ■ ║
  ╚════════════════════════════════════════════════╝
           ↑ 你的加密資料，以視覺呈現
```

## ✨ 特色

- **6 種加密演算法** — 從古典凱撒密碼到現代 AES-256，一次收錄
- **彩色馬賽克視覺化** — 加密結果不再是枯燥的十六進位，而是一幅畫
- **4 組精選調色盤** — 霓虹、海洋、烈焰、森林，加密也要有美感
- **互動式教學模式** — 邊玩邊學密碼學，適合初學者
- **密碼對決** — 用同一段明文比較所有演算法，觀察差異
- **熵值分析** — 即時計算夏農熵，量化加密品質
- **管線友善** — 支援 stdin/stdout，可與其他工具串接
- **零外部依賴** — 純 Go 標準函式庫實作

## 📦 安裝

### 從原始碼編譯

```bash
git clone https://github.com/lin-r0987765/cipher-mosaic.git
cd cipher-mosaic
go build -o cipher-mosaic ./cmd/cipher-mosaic/
```

### 直接執行

```bash
go run ./cmd/cipher-mosaic/ -algo caesar -key mysecret "Hello World"
```

## 🚀 使用方式

### 基本加密

```bash
# 凱撒密碼加密
cipher-mosaic -algo caesar -key secret "這是一段機密訊息"

# AES-256 加密（附統計資訊）
cipher-mosaic -algo aes -key mypassword -stats "Top Secret Data"

# 維吉尼亞密碼（附十六進位對照）
cipher-mosaic -algo vigenere -key keyword -hex "密碼學真有趣"
```

### 從檔案加密

```bash
# 加密整個檔案
cipher-mosaic -algo aes -key pass123 -f secret.txt

# 搭配管線使用
cat document.txt | cipher-mosaic -algo xor -key mykey
```

### 密碼對決模式

用相同的明文和金鑰，一次比較所有演算法的加密效果：

```bash
cipher-mosaic -compare -key testkey "Compare all ciphers!"
```

```
  ═══ 密碼對決模式 ═══

  ── caesar ──
  ╔══════════════════════════════╗
  ║ █ ▓ ▒ ░ █ ▓ ▒ ░ █ ▓ ▒ ░ █ ║
  ╚══════════════════════════════╝
  熵值: 3.6842 | 唯一值: 15

  ── aes ──
  ╔══════════════════════════════╗
  ║ ■ ▀ □ █ ░ ▒ ▓ ▄ □ ■ █ ▀ ░ ║
  ║ ▓ ▒ ▄ █ ■ □ ▀ ░ ▒ ▓ ▄ █ ■ ║
  ╚══════════════════════════════╝
  熵值: 7.2451 | 唯一值: 28
```

### 互動式教學模式

啟動完整的互動式密碼學教室：

```bash
cipher-mosaic -i
```

```
  ╔════════════════════════════════╗
  ║        主選單                  ║
  ╠════════════════════════════════╣
  ║  1. 🔒 加密體驗               ║
  ║  2. 📖 演算法圖鑑             ║
  ║  3. ⚔️  密碼對決               ║
  ║  4. 📊 熵值探索               ║
  ║  5. 🎨 更換調色盤             ║
  ║  q. 👋 離開                   ║
  ╚════════════════════════════════╝
```

### 更換調色盤

```bash
# 海洋風格
cipher-mosaic -algo aes -key pass -palette 海洋 "ocean vibes"

# 烈焰風格
cipher-mosaic -algo aes -key pass -palette 烈焰 "fire!"

# 森林風格
cipher-mosaic -algo aes -key pass -palette 森林 "nature"
```

### 解密

```bash
# 凱撒密碼解密
cipher-mosaic -d -algo caesar -key secret "密文內容"
```

## 🔑 支援的演算法

| 演算法 | 類型 | 說明 |
|--------|------|------|
| `caesar` | 🏛️ 古典 | 凱撒密碼 — 固定偏移量的替換密碼 |
| `vigenere` | 🏛️ 古典 | 維吉尼亞密碼 — 多表替換密碼 |
| `atbash` | 🏛️ 古典 | 阿特巴什密碼 — 字母倒序替換 |
| `railfence` | 🏛️ 古典 | 柵欄密碼 — 鋸齒形轉置密碼 |
| `xor` | 🔬 現代 | XOR 密碼 — 位元互斥或運算 |
| `aes` | 🔬 現代 | AES-256-GCM — 進階加密標準 |

## 🎨 調色盤一覽

| 名稱 | 風格 | 符號 |
|------|------|------|
| 霓虹 | 鮮豔螢光色 | `█ ▓ ▒ ░ ▄ ▀ ■ □` |
| 海洋 | 藍色漸層 | `~ ≈ ∽ ≋ ∿ 〰 ⌇ ·` |
| 烈焰 | 紅橙漸層 | `▪ ◆ ◈ ✦ ★ ✧ ◇ ·` |
| 森林 | 綠色自然 | `♠ ♣ ❧ ✿ ❀ ✾ ❁ °` |

## 📐 專案結構

```
cipher-mosaic/
├── cmd/
│   └── cipher-mosaic/
│       └── main.go          # 主程式入口與 CLI 介面
├── pkg/
│   ├── cipher/
│   │   └── cipher.go        # 加密演算法引擎（可擴充）
│   ├── mosaic/
│   │   └── mosaic.go        # 馬賽克視覺化生成器
│   ├── visual/
│   │   └── visual.go        # 終端機視覺效果
│   └── interactive/
│       └── interactive.go   # 互動式教學模式
├── internal/
│   └── config/
│       └── config.go        # 應用程式設定
├── tests/
│   ├── cipher_test.go       # 加密演算法測試
│   └── mosaic_test.go       # 馬賽克生成測試
├── go.mod
├── LICENSE
└── README.md
```

## 🧩 擴展指南

### 新增自訂加密演算法

只需實作 `Algorithm` 介面，然後註冊到 Registry：

```go
type MyCustomCipher struct{}

func (m *MyCustomCipher) Name() string        { return "mycustom" }
func (m *MyCustomCipher) Description() string { return "我的自訂密碼" }
func (m *MyCustomCipher) Encrypt(plaintext []byte, key string) ([]byte, error) {
    // 你的加密邏輯
}
func (m *MyCustomCipher) Decrypt(ciphertext []byte, key string) ([]byte, error) {
    // 你的解密邏輯
}

// 註冊
registry.Register(&MyCustomCipher{})
```

### 新增自訂調色盤

```go
myPalette := mosaic.Palette{
    Name: "我的調色盤",
    Colors: []mosaic.Color{
        {R: 255, G: 0, B: 0, Symbol: "♥"},
        {R: 0, G: 255, B: 0, Symbol: "♦"},
        // ...
    },
}
```

## 🗺️ 未來規劃 (Roadmap)

- [ ] **v0.2** — 支援檔案輸出（將馬賽克儲存為 PNG 圖片）
- [ ] **v0.3** — 新增更多演算法：RC4、Blowfish、ChaCha20
- [ ] **v0.4** — 密碼破解模式：頻率分析、暴力破解古典密碼
- [ ] **v0.5** — TUI 全螢幕介面（使用 Bubble Tea）
- [ ] **v0.6** — 支援非對稱加密（RSA、ECC）
- [ ] **v0.7** — 加密歷史時間線：互動式密碼學歷史教學
- [ ] **v1.0** — 完整的密碼學教學平台

## 📄 授權

MIT License — 詳見 [LICENSE](LICENSE)

## 🤝 貢獻

歡迎提交 Issue 和 Pull Request！無論是新增演算法、改善視覺效果、修正 bug 或改善文件，都非常歡迎。

---

*「密碼學不只是數學，它是一門藝術。」*
