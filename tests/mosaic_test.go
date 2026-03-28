package tests

import (
	"strings"
	"testing"

	"github.com/lin-r0987765/cipher-mosaic/pkg/mosaic"
)

func TestGeneratePlain(t *testing.T) {
	data := []byte{0, 1, 2, 3, 4, 5, 6, 7}
	cfg := mosaic.DefaultConfig()
	cfg.Width = 4

	result := mosaic.GeneratePlain(data, cfg)
	if result == "" {
		t.Error("GeneratePlain 不應返回空字串")
	}

	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
	if len(lines) != 2 {
		t.Errorf("預期 2 行，實際: %d", len(lines))
	}
}

func TestGenerateEmpty(t *testing.T) {
	cfg := mosaic.DefaultConfig()
	result := mosaic.Generate([]byte{}, cfg)
	if result != "" {
		t.Error("空輸入應返回空字串")
	}
}

func TestGenerateWithBorder(t *testing.T) {
	data := []byte{10, 20, 30, 40}
	cfg := mosaic.DefaultConfig()
	cfg.Width = 4
	cfg.Border = true

	result := mosaic.Generate(data, cfg)
	if !strings.Contains(result, "╔") || !strings.Contains(result, "╚") {
		t.Error("有邊框模式應包含邊框字元")
	}
}

func TestGenerateWithoutBorder(t *testing.T) {
	data := []byte{10, 20, 30, 40}
	cfg := mosaic.DefaultConfig()
	cfg.Width = 4
	cfg.Border = false

	result := mosaic.Generate(data, cfg)
	if strings.Contains(result, "╔") {
		t.Error("無邊框模式不應包含邊框字元")
	}
}

func TestAnalyze(t *testing.T) {
	// 全部相同的位元組
	uniform := make([]byte, 100)
	stats := mosaic.Analyze(uniform)
	if stats.TotalBytes != 100 {
		t.Errorf("總位元組數不符: %d", stats.TotalBytes)
	}
	if stats.UniqueBytes != 1 {
		t.Errorf("唯一值數量不符: %d", stats.UniqueBytes)
	}
	if stats.Entropy != 0 {
		t.Errorf("均勻資料的熵值應為 0，實際: %f", stats.Entropy)
	}

	// 空輸入
	emptyStats := mosaic.Analyze([]byte{})
	if emptyStats.TotalBytes != 0 {
		t.Error("空輸入的總位元組數應為 0")
	}
}

func TestAnalyzeEntropy(t *testing.T) {
	// 兩個等頻率的值，熵值應為 1.0
	data := make([]byte, 100)
	for i := range data {
		data[i] = byte(i % 2)
	}
	stats := mosaic.Analyze(data)
	if stats.Entropy < 0.99 || stats.Entropy > 1.01 {
		t.Errorf("二值等頻資料的熵值應接近 1.0，實際: %f", stats.Entropy)
	}
}

func TestFormatStats(t *testing.T) {
	stats := mosaic.Stats{
		TotalBytes:    100,
		UniqueBytes:   50,
		Entropy:       6.5432,
		MostCommon:    0x41,
		MostCommonPct: 5.0,
	}
	result := mosaic.FormatStats(stats)
	if !strings.Contains(result, "100") {
		t.Error("格式化結果應包含總位元組數")
	}
	if !strings.Contains(result, "6.5432") {
		t.Error("格式化結果應包含熵值")
	}
}

func TestHexOverlay(t *testing.T) {
	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	result := mosaic.GenerateHexOverlay(data, 16)
	if !strings.Contains(result, "de") || !strings.Contains(result, "ef") {
		t.Error("十六進位對照應包含正確的值")
	}
}

func TestGetPalette(t *testing.T) {
	p := mosaic.GetPalette("海洋")
	if p.Name != "海洋" {
		t.Errorf("取得調色盤名稱不符: %s", p.Name)
	}

	// 不存在的調色盤應返回預設
	p = mosaic.GetPalette("不存在")
	if p.Name != "霓虹" {
		t.Errorf("不存在的調色盤應返回霓虹，實際: %s", p.Name)
	}
}

func TestAllPalettes(t *testing.T) {
	palettes := mosaic.AllPalettes()
	if len(palettes) != 4 {
		t.Errorf("預期 4 個調色盤，實際: %d", len(palettes))
	}
}
