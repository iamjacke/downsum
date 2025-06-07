package benchmarks

import (
	"testing"
	"time"

	"github.com/Jacke/downsub/pkg/utils"
)

func BenchmarkDownloadSubtitle(b *testing.B) {
	// Подставь корректные параметры
	title := "[Russian (auto-generated)] ИИ заменит их уже через 2 года... [DownSub.com]"
	token := "eyJjdCI6ImxxbWxIRDk4ZjE4OHFBamlkZWUrRjJ1Tm1YOHBJZzBHMjZBb0xvNi9MTzY4R1hsb3pVZUkzNUFNZWF2N0pBY3psQXh4MUNGOEkxUE0yd21xTUdwNTRCY2RLdU05ZGVCUHZZcVIrdGZtaERtTnk0WkZHQWZJUlhaeVZqUldubHllT21XcmMwK2ZhTUNseGxuTUdJZlJEVlQxVUFOQ2hMVnlsUmNvZnM1YTNZcXYvQ2hISFUzbzBsdDI4OGF6c3B4eXM3YTdrSUxReTZWTVlpa09ZQXNvd0pRZzkrUlVVVFk2RUFKdzBhRjZtbXdPVXVtczZrWWMzVU1JcXV3RlY3M0pVQWIzT29RNVp5M1JNclEyRTlWTXNrZG1JaFZzSFdjczZlTGNMVlk4VlBHYUhGMWZNc2dqZk5lYXFPWUkvQTdMK1ozM2p1YW1HQUQzUTRVZ3Nka0gvTXZiNGVKU3prS2h2RmRwVE5saVYvMWh1V1JoQmRJZFJuTDlVb0tUamtKK2NEaGZ4MStWS0NQTHgwdnFwbGsza0xrK1FTMkdpWmFXMnZFcUNQUlltSHJpSUdFWnEzNnZnWENPa1dYd01USjFWK0lvNzArUHQrdk9jdXB3K1FBemN3PT0iLCJpdiI6IjVhNGY0YTk5MTAxMTM0N2IyOGNhYjkyZWI1MTJmMTAzIiwicyI6ImJmZDU1MmQ3MzdmZmIzNjkifQ=" // урезан для читаемости
	videoID := "mvmCRPBQw6I"

	// Только один раз прогоняем, чтобы не DoS-ить
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		_, err := utils.DownloadSubtitle(title, token, videoID)
		elapsed := time.Since(start)

		if err != nil {
			b.Errorf("failed to download: %v", err)
		} else {
			b.Logf("✅ OK — elapsed: %s", elapsed)
		}
	}
}
