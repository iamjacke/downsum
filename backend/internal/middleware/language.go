package middleware

import (
	"context"
	"net/http"
	"strings"

	"go.uber.org/zap"
)

// languageContextKey is an unexported type for context keys in this package.
type languageContextKey string

const (
	// LanguageContextKey is the context key used to store the detected language.
	LanguageContextKey languageContextKey = "lang"
	defaultLang        string             = "en"
)

// LanguageMiddleware extracts language from Accept-Language header, logs it, and puts it in context
func LanguageMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			lang := parseAcceptLanguage(r.Header.Get("Accept-Language"))
			if lang == "" {
				lang = defaultLang
			}

			logger.Info("Request language", zap.String("lang", lang))
			ctx := context.WithValue(r.Context(), LanguageContextKey, lang)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// parseAcceptLanguage returns the first language code from Accept-Language header
func parseAcceptLanguage(header string) string {
	if header == "" {
		return ""
	}

	parts := strings.Split(header, ",")
	if len(parts) == 0 {
		return ""
	}

	lang := strings.ToLower(strings.TrimSpace(parts[0]))
	if len(lang) >= 2 {
		return lang[:2]
	}

	return lang
}

// GetLang returns the language from context
func GetLang(ctx context.Context) string {
	if v := ctx.Value(LanguageContextKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}

	return defaultLang
}
