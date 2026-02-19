package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLanguageDetector_DetectLanguage(t *testing.T) {
	detector := NewLanguageDetector()

	tests := []struct {
		name     string
		text     string
		expected LanguageCode
	}{
		{
			name:     "English text",
			text:     "The quick brown fox jumps over the lazy dog. This is a test sentence with many words.",
			expected: LangEnglish,
		},
		{
			name:     "Russian text",
			text:     "Это тестовое предложение на русском языке. Как дела? Все хорошо, спасибо.",
			expected: LangRussian,
		},
		{
			name:     "Spanish text",
			text:     "Este es un texto de prueba en español. Los estudiantes están en la clase con sus libros.",
			expected: LangSpanish,
		},
		{
			name:     "French text",
			text:     "C'est une phrase de test en français. Les enfants sont dans le jardin avec leurs jouets.",
			expected: LangFrench,
		},
		{
			name:     "German text",
			text:     "Das ist ein Testsatz auf Deutsch. Die Kinder spielen nicht mit der Katze auf dem Sofa.",
			expected: LangGerman,
		},
		{
			name:     "Chinese text",
			text:     "这是一个中文测试句子。今天天气很好，我们去公园玩吧。",
			expected: LangChinese,
		},
		{
			name:     "Japanese text",
			text:     "これは日本語のテスト文です。今日は天気がいいですね。",
			expected: LangJapanese,
		},
		{
			name:     "Korean text",
			text:     "이것은 한국어 테스트 문장입니다. 오늘 날씨가 좋습니다.",
			expected: LangKorean,
		},
		{
			name:     "Arabic text",
			text:     "هذه جملة اختبار باللغة العربية. الطقس جميل اليوم.",
			expected: LangArabic,
		},
		{
			name:     "Empty text",
			text:     "",
			expected: LangUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detector.DetectLanguage(tt.text)
			assert.Equal(t, tt.expected, result, "Language detection failed for: %s", tt.name)
		})
	}
}

func TestLanguageDetector_Mixed(t *testing.T) {
	detector := NewLanguageDetector()

	// Mixed text should detect the dominant language
	mixedText := "The quick brown fox. Это тест. The dog is running."
	result := detector.DetectLanguage(mixedText)
	// Should detect English as dominant (more English words)
	assert.Equal(t, LangEnglish, result)
}

func TestGetLanguageName(t *testing.T) {
	tests := []struct {
		code     LanguageCode
		expected string
	}{
		{LangEnglish, "English"},
		{LangRussian, "Russian"},
		{LangChinese, "Chinese"},
		{LangUnknown, "Unknown"},
		{LanguageCode("invalid"), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.code), func(t *testing.T) {
			result := GetLanguageName(tt.code)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetSummaryLanguagePrompt(t *testing.T) {
	// English prompt
	enPrompt := GetSummaryLanguagePrompt(LangEnglish)
	assert.Contains(t, enPrompt, "English")

	// Russian prompt
	ruPrompt := GetSummaryLanguagePrompt(LangRussian)
	assert.Contains(t, ruPrompt, "Russian")

	// Unknown defaults to English
	unknownPrompt := GetSummaryLanguagePrompt(LangUnknown)
	assert.Equal(t, GetSummaryLanguagePrompt(LangEnglish), unknownPrompt)
}

func TestIsRTL(t *testing.T) {
	assert.True(t, IsRTL(LangArabic))
	assert.False(t, IsRTL(LangEnglish))
	assert.False(t, IsRTL(LangRussian))
}
