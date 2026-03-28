// Package visual 提供終端機視覺效果，包含動畫、比較視圖等
package visual

import (
	"fmt"
	"strings"
)

// Banner 產生程式標題橫幅
func Banner() string {
	return `
  ╔═══════════════════════════════════════════════════════════╗
  ║                                                           ║
  ║    ██████╗██╗██████╗ ██╗  ██╗███████╗██████╗              ║
  ║   ██╔════╝██║██╔══██╗██║  ██║██╔════╝██╔══██╗             ║
  ║   ██║     ██║██████╔╝███████║█████╗  ██████╔╝             ║
  ║   ██║     ██║██╔═══╝ ██╔══██║██╔══╝  ██╔══██╗             ║
  ║   ╚██████╗██║██║     ██║  ██║███████╗██║  ██║             ║
  ║    ╚═════╝╚═╝╚═╝     ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝             ║
  ║                                                           ║
  ║   ███╗   ███╗ ██████╗ ███████╗ █████╗ ██╗ ██████╗        ║
  ║   ████╗ ████║██╔═══██╗██╔════╝██╔══██╗██║██╔════╝        ║
  ║   ██╔████╔██║██║   ██║███████╗███████║██║██║             ║
  ║   ██║╚██╔╝██║██║   ██║╚════██║██╔══██║██║██║             ║
  ║   ██║ ╚═╝ ██║╚██████╔╝███████║██║  ██║██║╚██████╗        ║
  ║   ╚═╝     ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚═╝╚═╝ ╚═════╝        ║
  ║                                                           ║
  ║         🔐 視覺化加密工具箱 — 讓密碼學變得美麗 🎨          ║
  ║                                                           ║
  ╚═══════════════════════════════════════════════════════════╝
`
}

// CompareView 並排顯示原文與密文的比較
func CompareView(original, encrypted []byte, width int) string {
	var sb strings.Builder
	halfWidth := width / 2

	sb.WriteString("\n  ┌─ 原文 ─")
	sb.WriteString(strings.Repeat("─", halfWidth-9))
	sb.WriteString("┬─ 密文 ─")
	sb.WriteString(strings.Repeat("─", halfWidth-9))
	sb.WriteString("┐\n")

	maxLen := len(original)
	if len(encrypted) > maxLen {
		maxLen = len(encrypted)
	}

	bytesPerRow := (halfWidth - 4) / 3
	if bytesPerRow < 1 {
		bytesPerRow = 8
	}

	rows := (maxLen + bytesPerRow - 1) / bytesPerRow
	if rows > 16 {
		rows = 16 // 限制顯示行數
	}

	for row := 0; row < rows; row++ {
		sb.WriteString("  │ ")
		// 原文部分
		for col := 0; col < bytesPerRow; col++ {
			idx := row*bytesPerRow + col
			if idx < len(original) {
				if original[idx] >= 32 && original[idx] <= 126 {
					sb.WriteString(fmt.Sprintf(" %c ", original[idx]))
				} else {
					sb.WriteString(fmt.Sprintf("%02x ", original[idx]))
				}
			} else {
				sb.WriteString("   ")
			}
		}
		// 分隔線
		padding := halfWidth - 2 - bytesPerRow*3
		if padding > 0 {
			sb.WriteString(strings.Repeat(" ", padding))
		}
		sb.WriteString("│ ")
		// 密文部分
		for col := 0; col < bytesPerRow; col++ {
			idx := row*bytesPerRow + col
			if idx < len(encrypted) {
				sb.WriteString(fmt.Sprintf("%02x ", encrypted[idx]))
			} else {
				sb.WriteString("   ")
			}
		}
		if padding > 0 {
			sb.WriteString(strings.Repeat(" ", padding))
		}
		sb.WriteString("│\n")
	}

	sb.WriteString("  └")
	sb.WriteString(strings.Repeat("─", halfWidth))
	sb.WriteString("┴")
	sb.WriteString(strings.Repeat("─", halfWidth))
	sb.WriteString("┘\n")

	return sb.String()
}

// ProgressBar 產生進度條
func ProgressBar(current, total int, width int) string {
	if total <= 0 {
		return ""
	}
	pct := float64(current) / float64(total)
	filled := int(pct * float64(width))
	if filled > width {
		filled = width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return fmt.Sprintf("  [%s] %.1f%%", bar, pct*100)
}

// AlgorithmCard 產生演算法資訊卡片
func AlgorithmCard(name, description string, isClassical bool) string {
	var sb strings.Builder
	category := "🏛️  古典密碼"
	if !isClassical {
		category = "🔬 現代密碼"
	}

	sb.WriteString(fmt.Sprintf("  ┌─ %s ─────────────────────────────────┐\n", category))
	sb.WriteString(fmt.Sprintf("  │  名稱: %-38s│\n", name))
	// 分行顯示描述
	desc := description
	lineWidth := 38
	for len(desc) > 0 {
		end := lineWidth
		if end > len(desc) {
			end = len(desc)
		}
		line := desc[:end]
		desc = desc[end:]
		sb.WriteString(fmt.Sprintf("  │  %-43s│\n", line))
	}
	sb.WriteString("  └──────────────────────────────────────────────┘\n")
	return sb.String()
}

// ColorText 為文字加上 ANSI 顏色
func ColorText(text string, r, g, b uint8) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm%s\033[0m", r, g, b, text)
}

// BoldText 為文字加上粗體
func BoldText(text string) string {
	return fmt.Sprintf("\033[1m%s\033[0m", text)
}
