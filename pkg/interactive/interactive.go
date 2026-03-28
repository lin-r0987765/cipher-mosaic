// Package interactive 提供互動式加密教學模式
package interactive

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lin-r0987765/cipher-mosaic/pkg/cipher"
	"github.com/lin-r0987765/cipher-mosaic/pkg/mosaic"
	"github.com/lin-r0987765/cipher-mosaic/pkg/visual"
)

// Session 互動式教學會話
type Session struct {
	registry *cipher.Registry
	reader   *bufio.Reader
	writer   io.Writer
}

// NewSession 建立新的互動式會話
func NewSession(registry *cipher.Registry) *Session {
	return &Session{
		registry: registry,
		reader:   bufio.NewReader(os.Stdin),
		writer:   os.Stdout,
	}
}

// NewSessionWithIO 建立可自訂 IO 的互動式會話（用於測試）
func NewSessionWithIO(registry *cipher.Registry, reader io.Reader, writer io.Writer) *Session {
	return &Session{
		registry: registry,
		reader:   bufio.NewReader(reader),
		writer:   writer,
	}
}

// Start 啟動互動式教學模式
func (s *Session) Start() {
	fmt.Fprintln(s.writer, visual.Banner())
	fmt.Fprintln(s.writer, "  歡迎來到 Cipher Mosaic 互動式密碼學教室！")
	fmt.Fprintln(s.writer, "  在這裡，你可以親手體驗各種加密演算法，")
	fmt.Fprintln(s.writer, "  並看到加密結果化為美麗的馬賽克圖案。")
	fmt.Fprintln(s.writer)

	for {
		s.showMenu()
		choice := s.readLine("  請選擇 > ")

		switch strings.TrimSpace(choice) {
		case "1":
			s.encryptDemo()
		case "2":
			s.listAlgorithms()
		case "3":
			s.compareCiphers()
		case "4":
			s.entropyExplorer()
		case "5":
			s.changePalette()
		case "q", "Q", "quit", "exit":
			fmt.Fprintln(s.writer, "\n  再見！願密碼學的力量與你同在 🔐")
			return
		default:
			fmt.Fprintln(s.writer, "  無效的選擇，請重試。")
		}
	}
}

func (s *Session) showMenu() {
	fmt.Fprintln(s.writer, "  ╔════════════════════════════════╗")
	fmt.Fprintln(s.writer, "  ║        主選單                  ║")
	fmt.Fprintln(s.writer, "  ╠════════════════════════════════╣")
	fmt.Fprintln(s.writer, "  ║  1. 🔒 加密體驗               ║")
	fmt.Fprintln(s.writer, "  ║  2. 📖 演算法圖鑑             ║")
	fmt.Fprintln(s.writer, "  ║  3. ⚔️  密碼對決               ║")
	fmt.Fprintln(s.writer, "  ║  4. 📊 熵值探索               ║")
	fmt.Fprintln(s.writer, "  ║  5. 🎨 更換調色盤             ║")
	fmt.Fprintln(s.writer, "  ║  q. 👋 離開                   ║")
	fmt.Fprintln(s.writer, "  ╚════════════════════════════════╝")
}

func (s *Session) readLine(prompt string) string {
	fmt.Fprint(s.writer, prompt)
	line, _ := s.reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func (s *Session) encryptDemo() {
	fmt.Fprintln(s.writer, "\n  ═══ 加密體驗 ═══")
	fmt.Fprintln(s.writer, "  可用的加密演算法：")
	algos := s.registry.List()
	for i, algo := range algos {
		fmt.Fprintf(s.writer, "    %d. %s\n", i+1, algo.Name())
	}

	choice := s.readLine("\n  選擇演算法編號 > ")
	idx := 0
	fmt.Sscanf(choice, "%d", &idx)
	if idx < 1 || idx > len(algos) {
		fmt.Fprintln(s.writer, "  無效的選擇。")
		return
	}

	algo := algos[idx-1]
	plaintext := s.readLine("  輸入要加密的訊息 > ")
	key := s.readLine("  輸入金鑰 > ")

	encrypted, err := algo.Encrypt([]byte(plaintext), key)
	if err != nil {
		fmt.Fprintf(s.writer, "  加密失敗: %v\n", err)
		return
	}

	fmt.Fprintln(s.writer, "\n  ✨ 加密完成！以下是你的密文馬賽克：")
	cfg := mosaic.DefaultConfig()
	cfg.Width = 32
	fmt.Fprintln(s.writer, mosaic.Generate(encrypted, cfg))

	stats := mosaic.Analyze(encrypted)
	fmt.Fprintln(s.writer, mosaic.FormatStats(stats))

	// 驗證解密
	decrypted, err := algo.Decrypt(encrypted, key)
	if err != nil {
		fmt.Fprintf(s.writer, "  解密驗證失敗: %v\n", err)
		return
	}
	fmt.Fprintf(s.writer, "  🔓 解密驗證: %s\n\n", string(decrypted))
}

func (s *Session) listAlgorithms() {
	fmt.Fprintln(s.writer, "\n  ═══ 演算法圖鑑 ═══")
	classicalNames := map[string]bool{
		"caesar": true, "vigenere": true, "atbash": true, "railfence": true,
	}
	for _, algo := range s.registry.List() {
		isClassical := classicalNames[algo.Name()]
		fmt.Fprintln(s.writer, visual.AlgorithmCard(algo.Name(), algo.Description(), isClassical))
	}
}

func (s *Session) compareCiphers() {
	fmt.Fprintln(s.writer, "\n  ═══ 密碼對決 ═══")
	fmt.Fprintln(s.writer, "  用相同的明文和金鑰，比較不同演算法的加密結果。")

	plaintext := s.readLine("  輸入明文 > ")
	key := s.readLine("  輸入金鑰 > ")

	cfg := mosaic.DefaultConfig()
	cfg.Width = 24

	for _, algo := range s.registry.List() {
		encrypted, err := algo.Encrypt([]byte(plaintext), key)
		if err != nil {
			fmt.Fprintf(s.writer, "\n  [%s] 加密失敗: %v\n", algo.Name(), err)
			continue
		}
		fmt.Fprintf(s.writer, "\n  ── %s ──\n", algo.Name())
		fmt.Fprintln(s.writer, mosaic.Generate(encrypted, cfg))

		stats := mosaic.Analyze(encrypted)
		fmt.Fprintf(s.writer, "  熵值: %.4f | 唯一值: %d\n", stats.Entropy, stats.UniqueBytes)
	}
}

func (s *Session) entropyExplorer() {
	fmt.Fprintln(s.writer, "\n  ═══ 熵值探索 ═══")
	fmt.Fprintln(s.writer, "  熵值衡量資料的隨機程度。")
	fmt.Fprintln(s.writer, "  完美的加密應產生接近 8.0 的熵值（每位元組）。")

	plaintext := s.readLine("\n  輸入測試文字 > ")
	key := s.readLine("  輸入金鑰 > ")

	origStats := mosaic.Analyze([]byte(plaintext))
	fmt.Fprintf(s.writer, "\n  📝 原文熵值: %.4f\n", origStats.Entropy)

	fmt.Fprintln(s.writer, "\n  各演算法的熵值比較：")
	fmt.Fprintln(s.writer, "  ─────────────────────────────────────")

	for _, algo := range s.registry.List() {
		encrypted, err := algo.Encrypt([]byte(plaintext), key)
		if err != nil {
			continue
		}
		stats := mosaic.Analyze(encrypted)
		barLen := int(stats.Entropy / 8.0 * 30)
		if barLen > 30 {
			barLen = 30
		}
		bar := strings.Repeat("█", barLen) + strings.Repeat("░", 30-barLen)
		fmt.Fprintf(s.writer, "  %-12s [%s] %.4f\n", algo.Name(), bar, stats.Entropy)
	}
	fmt.Fprintln(s.writer)
}

func (s *Session) changePalette() {
	fmt.Fprintln(s.writer, "\n  ═══ 更換調色盤 ═══")
	palettes := mosaic.AllPalettes()
	for i, p := range palettes {
		fmt.Fprintf(s.writer, "    %d. %s\n", i+1, p.Name)
	}
	fmt.Fprintln(s.writer, "  （此功能會在下次加密時生效）")
}
