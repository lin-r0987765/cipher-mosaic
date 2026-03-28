// Package config 管理應用程式設定
package config

// AppConfig 應用程式設定
type AppConfig struct {
	DefaultAlgorithm string
	DefaultPalette   string
	MosaicWidth      int
	ShowBorder       bool
	ShowHex          bool
	ShowStats        bool
	Interactive      bool
}

// Default 返回預設設定
func Default() AppConfig {
	return AppConfig{
		DefaultAlgorithm: "caesar",
		DefaultPalette:   "霓虹",
		MosaicWidth:      48,
		ShowBorder:       true,
		ShowHex:          false,
		ShowStats:        true,
		Interactive:      false,
	}
}
