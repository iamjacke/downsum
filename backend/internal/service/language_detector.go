package service

import (
	"regexp"
	"strings"
	"unicode"
)

// LanguageCode represents a detected language
type LanguageCode string

// Language codes for supported languages.
const (
	LangEnglish    LanguageCode = "en"
	LangRussian    LanguageCode = "ru"
	LangSpanish    LanguageCode = "es"
	LangFrench     LanguageCode = "fr"
	LangGerman     LanguageCode = "de"
	LangPortuguese LanguageCode = "pt"
	LangItalian    LanguageCode = "it"
	LangChinese    LanguageCode = "zh"
	LangJapanese   LanguageCode = "ja"
	LangKorean     LanguageCode = "ko"
	LangArabic     LanguageCode = "ar"
	LangHindi      LanguageCode = "hi"
	LangUnknown    LanguageCode = "unknown"
)

// LanguageDetector provides language detection functionality
type LanguageDetector struct {
	// Common words for language detection
	langPatterns map[LanguageCode][]string
}

// NewLanguageDetector creates a new language detector
func NewLanguageDetector() *LanguageDetector {
	return &LanguageDetector{
		langPatterns: map[LanguageCode][]string{
			LangEnglish:    {"the", "is", "are", "was", "were", "have", "has", "been", "this", "that", "with", "from", "they", "will", "would", "could", "should"},
			LangRussian:    {"это", "как", "что", "для", "его", "она", "они", "все", "был", "были", "есть", "так", "или", "когда", "если"},
			LangSpanish:    {"que", "los", "las", "una", "con", "para", "por", "del", "este", "como", "pero", "más", "su", "sus"},
			LangFrench:     {"les", "des", "une", "que", "est", "pour", "dans", "pas", "sur", "avec", "sont", "cette", "mais", "qui"},
			LangGerman:     {"die", "der", "und", "ist", "das", "nicht", "von", "sie", "mit", "sich", "auf", "für", "auch", "als", "wie"},
			LangPortuguese: {"que", "não", "para", "com", "uma", "por", "foi", "mais", "como", "está", "tem", "seu", "sua"},
			LangItalian:    {"che", "non", "per", "con", "una", "sono", "del", "più", "come", "dal", "questo", "anche", "della"},
		},
	}
}

// DetectLanguage detects the language of the given text
func (d *LanguageDetector) DetectLanguage(text string) LanguageCode {
	if text == "" {
		return LangUnknown
	}

	// Check for script-based detection first
	if scriptLang := d.detectByScript(text); scriptLang != LangUnknown {
		return scriptLang
	}

	// Fall back to word-based detection for Latin-script languages
	return d.detectByCommonWords(text)
}

// detectByScript detects language based on Unicode script
func (d *LanguageDetector) detectByScript(text string) LanguageCode {
	var cyrillic, cjk, arabic, devanagari, latin int

	for _, r := range text {
		switch {
		case unicode.Is(unicode.Cyrillic, r):
			cyrillic++
		case unicode.Is(unicode.Han, r):
			cjk++
		case unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			return LangJapanese
		case unicode.Is(unicode.Hangul, r):
			return LangKorean
		case unicode.Is(unicode.Arabic, r):
			arabic++
		case unicode.Is(unicode.Devanagari, r):
			devanagari++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}

	// Determine based on script prevalence
	total := cyrillic + cjk + arabic + devanagari + latin
	if total == 0 {
		return LangUnknown
	}

	threshold := total / 5 // At least 20% of characters

	if cyrillic > threshold {
		return LangRussian
	}

	if cjk > threshold {
		return LangChinese
	}

	if arabic > threshold {
		return LangArabic
	}

	if devanagari > threshold {
		return LangHindi
	}

	// If mostly Latin script, need word-based detection
	if latin > threshold {
		return LangUnknown // Will use word-based detection
	}

	return LangUnknown
}

// detectByCommonWords detects language based on common words
func (d *LanguageDetector) detectByCommonWords(text string) LanguageCode {
	// Normalize text
	text = strings.ToLower(text)
	wordPattern := regexp.MustCompile(`\b[a-záàâäãåçéèêëíìîïñóòôöõúùûüýÿæœß]+\b`)
	words := wordPattern.FindAllString(text, -1)

	if len(words) == 0 {
		return LangUnknown
	}

	// Count word matches for each language
	scores := make(map[LanguageCode]int)

	wordSet := make(map[string]bool)
	for _, w := range words {
		wordSet[w] = true
	}

	for lang, patterns := range d.langPatterns {
		for _, pattern := range patterns {
			if wordSet[pattern] {
				scores[lang]++
			}
		}
	}

	// Find the language with highest score
	maxScore := 0
	bestLang := LangEnglish // Default to English

	for lang, score := range scores {
		if score > maxScore {
			maxScore = score
			bestLang = lang
		}
	}

	// Require at least 2 matches to be confident
	if maxScore < 2 {
		return LangEnglish // Default to English if unsure
	}

	return bestLang
}

// GetLanguageName returns the full name for a language code
func GetLanguageName(code LanguageCode) string {
	names := map[LanguageCode]string{
		LangEnglish:    "English",
		LangRussian:    "Russian",
		LangSpanish:    "Spanish",
		LangFrench:     "French",
		LangGerman:     "German",
		LangPortuguese: "Portuguese",
		LangItalian:    "Italian",
		LangChinese:    "Chinese",
		LangJapanese:   "Japanese",
		LangKorean:     "Korean",
		LangArabic:     "Arabic",
		LangHindi:      "Hindi",
		LangUnknown:    "Unknown",
	}
	if name, ok := names[code]; ok {
		return name
	}

	return "Unknown"
}

// GetSummaryLanguagePrompt returns language-specific instructions for summarization
func GetSummaryLanguagePrompt(lang LanguageCode) string {
	prompts := map[LanguageCode]string{
		LangEnglish:    "Please provide the summary in English.",
		LangRussian:    "Please provide a summary in Russian.",
		LangSpanish:    "Por favor, proporcione el resumen en español.",
		LangFrench:     "Veuillez fournir le résumé en français.",
		LangGerman:     "Bitte stellen Sie die Zusammenfassung auf Deutsch bereit.",
		LangPortuguese: "Por favor, forneça o resumo em português.",
		LangItalian:    "Si prega di fornire il riassunto in italiano.",
		LangChinese:    "请用中文提供摘要。",
		LangJapanese:   "日本語で要約を提供してください。",
		LangKorean:     "한국어로 요약을 제공해 주세요.",
		LangArabic:     "يرجى تقديم الملخص باللغة العربية.",
		LangHindi:      "कृपया हिंदी में सारांश प्रदान करें।",
	}
	if prompt, ok := prompts[lang]; ok {
		return prompt
	}

	return prompts[LangEnglish]
}

// IsRTL returns true if the language uses right-to-left script
func IsRTL(lang LanguageCode) bool {
	return lang == LangArabic
}
