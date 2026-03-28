// Package mosaic 將加密後的位元組資料轉換為彩色馬賽克圖案
package mosaic

import (
	"fmt"
	"math"
	"strings"
)

// Palette 定義色彩調色盤
type Palette struct {
	Name   string
	Colors []Color
}

// Color 代表一個 RGB 顏色
type Color struct {
	R, G, B uint8
	Symbol  string
}

// 預設調色盤
var (
	NeonPalette = Palette{
		Name: "霓虹",
		Colors: []Color{
			{255, 0, 128, "█"}, {0, 255, 128, "▓"}, {128, 0, 255, "▒"},
			{255, 128, 0, "░"}, {0, 128, 255, "▄"}, {255, 255, 0, "▀"},
			{0, 255, 255, "■"}, {255, 0, 255, "□"},
		},
	}
	OceanPalette = Palette{
		Name: "海洋",
		Colors: []Color{
			{0, 30, 60, "~"}, {0, 60, 120, "≈"}, {0, 100, 180, "∽"},
			{0, 140, 210, "≋"}, {30, 170, 230, "∿"}, {80, 200, 240, "〰"},
			{140, 220, 250, "⌇"}, {200, 240, 255, "·"},
		},
	}
	FirePalette = Palette{
		Name: "烈焰",
		Colors: []Color{
			{80, 0, 0, "▪"}, {140, 20, 0, "◆"}, {200, 50, 0, "◈"},
			{230, 90, 0, "✦"}, {255, 140, 0, "★"}, {255, 190, 30, "✧"},
			{255, 220, 80, "◇"}, {255, 250, 160, "·"},
		},
	}
	ForestPalette = Palette{
		Name: "森林",
		Colors: []Color{
			{0, 40, 0, "♠"}, {0, 80, 20, "♣"}, {20, 120, 40, "❧"},
			{40, 150, 60, "✿"}, {80, 180, 80, "❀"}, {120, 200, 100, "✾"},
			{160, 220, 140, "❁"}, {200, 240, 180, "°"},
		},
	}
)

// AllPalettes 返回所有可用的調色盤
func AllPalettes() []Palette {
	return []Palette{NeonPalette, OceanPalette, FirePalette, ForestPalette}
}

// GetPalette 根據名稱取得調色盤
func GetPalette(name string) Palette {
	for _, p := range AllPalettes() {
		if p.Name == name {
			return p
		}
	}
	return NeonPalette
}

// Config 馬賽克生成設定
type Config struct {
	Width   int
	Palette Palette
	Border  bool
	ShowHex bool
}

// DefaultConfig 返回預設設定
func DefaultConfig() Config {
	return Config{
		Width:   48,
		Palette: NeonPalette,
		Border:  true,
		ShowHex: false,
	}
}

// Generate 從位元組資料生成馬賽克圖案（帶 ANSI 顏色）
func Generate(data []byte, cfg Config) string {
	if len(data) == 0 {
		return ""
	}

	width := cfg.Width
	height := int(math.Ceil(float64(len(data)) / float64(width)))
	colors := cfg.Palette.Colors
	numColors := len(colors)

	var sb strings.Builder

	// 上邊框
	if cfg.Border {
		sb.WriteString("  ╔")
		for i := 0; i < width; i++ {
			sb.WriteString("══")
		}
		sb.WriteString("╗\n")
	}

	for row := 0; row < height; row++ {
		if cfg.Border {
			sb.WriteString("  ║")
		}
		for col := 0; col < width; col++ {
			idx := row*width + col
			if idx < len(data) {
				b := data[idx]
				c := colors[int(b)%numColors]
				// ANSI 256 色或 RGB 真彩色
				sb.WriteString(fmt.Sprintf("\033[38;2;%d;%d;%dm%s \033[0m", c.R, c.G, c.B, c.Symbol))
			} else {
				sb.WriteString("  ")
			}
		}
		if cfg.Border {
			sb.WriteString("║")
		}
		sb.WriteString("\n")
	}

	// 下邊框
	if cfg.Border {
		sb.WriteString("  ╚")
		for i := 0; i < width; i++ {
			sb.WriteString("══")
		}
		sb.WriteString("╝\n")
	}

	return sb.String()
}

// GeneratePlain 生成不帶顏色的純文字馬賽克（用於非終端環境）
func GeneratePlain(data []byte, cfg Config) string {
	if len(data) == 0 {
		return ""
	}

	width := cfg.Width
	height := int(math.Ceil(float64(len(data)) / float64(width)))
	colors := cfg.Palette.Colors
	numColors := len(colors)

	var sb strings.Builder

	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			idx := row*width + col
			if idx < len(data) {
				b := data[idx]
				c := colors[int(b)%numColors]
				sb.WriteString(c.Symbol)
			} else {
				sb.WriteString(" ")
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// GenerateHexOverlay 在馬賽克下方附加十六進位對照
func GenerateHexOverlay(data []byte, width int) string {
	var sb strings.Builder
	sb.WriteString("\n  ┌─ 十六進位對照 ─────────────────────────────┐\n")
	for i, b := range data {
		if i%16 == 0 {
			if i > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(fmt.Sprintf("  │ %04x: ", i))
		}
		sb.WriteString(fmt.Sprintf("%02x ", b))
	}
	sb.WriteString("\n  └────────────────────────────────────────────┘\n")
	return sb.String()
}

// Stats 計算加密資料的統計資訊
type Stats struct {
	TotalBytes    int
	UniqueBytes   int
	Entropy       float64
	MostCommon    byte
	MostCommonPct float64
}

// Analyze 分析位元組資料的統計特性
func Analyze(data []byte) Stats {
	if len(data) == 0 {
		return Stats{}
	}

	freq := make(map[byte]int)
	for _, b := range data {
		freq[b]++
	}

	var mostCommon byte
	maxCount := 0
	for b, count := range freq {
		if count > maxCount {
			maxCount = count
			mostCommon = b
		}
	}

	// 計算夏農熵
	entropy := 0.0
	total := float64(len(data))
	for _, count := range freq {
		p := float64(count) / total
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}

	return Stats{
		TotalBytes:    len(data),
		UniqueBytes:   len(freq),
		Entropy:       entropy,
		MostCommon:    mostCommon,
		MostCommonPct: float64(maxCount) / total * 100,
	}
}

// FormatStats 格式化統計資訊為可讀字串
func FormatStats(s Stats) string {
	var sb strings.Builder
	sb.WriteString("\n  ┌─ 加密統計 ──────────────────────────────────┐\n")
	sb.WriteString(fmt.Sprintf("  │ 總位元組數: %-33d│\n", s.TotalBytes))
	sb.WriteString(fmt.Sprintf("  │ 唯一值數量: %-33d│\n", s.UniqueBytes))
	sb.WriteString(fmt.Sprintf("  │ 夏農熵:     %-33.4f│\n", s.Entropy))
	sb.WriteString(fmt.Sprintf("  │ 最常見位元: 0x%02X (%.1f%%)%-22s│\n", s.MostCommon, s.MostCommonPct, ""))
	sb.WriteString("  └────────────────────────────────────────────┘\n")
	return sb.String()
}
