package middleware

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// Регулярные выражения для маскирования чувствительных данных
	sensitivePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(token|key|password|secret)=[^&]+`),
		regexp.MustCompile(`(?i)/auth/[^/]+`),
	}
)

// maskSensitiveData masks sensitive information in URLs
func maskSensitiveData(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	// Маскируем query параметры
	query := parsed.Query()
	for key := range query {
		for _, pattern := range sensitivePatterns {
			if pattern.MatchString(key + "=" + query.Get(key)) {
				query.Set(key, "***")
			}
		}
	}
	parsed.RawQuery = query.Encode()

	// Маскируем путь
	path := parsed.Path
	for _, pattern := range sensitivePatterns {
		path = pattern.ReplaceAllString(path, "***")
	}
	parsed.Path = path

	return parsed.String()
}

// getLogLevel returns appropriate log level based on status code
func getLogLevel(status int) zapcore.Level {
	switch {
	case status >= 500:
		return zapcore.ErrorLevel
	case status >= 400:
		return zapcore.WarnLevel
	default:
		return zapcore.InfoLevel
	}
}

// getEndpointGroup returns a group name for the endpoint
func getEndpointGroup(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 2 {
		return parts[1] + "/" + parts[2]
	}
	return path
}

// LoggingMiddleware creates a middleware that logs HTTP requests using zap.Logger
func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	// Метрики для группировки запросов
	requestCount := make(map[string]int64)
	requestDuration := make(map[string]time.Duration)
	var mu sync.RWMutex

	// Периодический вывод статистики
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			mu.RLock()
			stats := make(map[string]interface{})
			for endpoint, count := range requestCount {
				avgDuration := requestDuration[endpoint] / time.Duration(count)
				stats[endpoint] = map[string]interface{}{
					"count":    count,
					"avg_time": avgDuration.String(),
				}
			}
			mu.RUnlock()

			logger.Info("request statistics",
				zap.Any("endpoints", stats),
			)
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a custom response writer to capture the status code
			rw := &loggingResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Process the request
			next.ServeHTTP(rw, r)

			// Calculate duration
			duration := time.Since(start)

			// Get language from context
			lang := GetLang(r.Context())
			if lang == "" {
				lang = "en"
			}

			// Маскируем URL
			maskedURL := maskSensitiveData(r.URL.String())

			// Группируем запросы
			endpointGroup := getEndpointGroup(r.URL.Path)

			// Обновляем метрики
			mu.Lock()
			requestCount[endpointGroup]++
			requestDuration[endpointGroup] += duration
			mu.Unlock()

			// Создаем лог с соответствующим уровнем
			fields := []zap.Field{
				zap.String("method", r.Method),
				zap.String("url", maskedURL),
				zap.String("endpoint_group", endpointGroup),
				zap.Int("status", rw.statusCode),
				zap.Duration("duration", duration),
				zap.Int64("size", rw.size),
				zap.String("ip", r.RemoteAddr),
				zap.String("user_agent", r.UserAgent()),
				zap.String("language", lang),
			}

			switch {
			case rw.statusCode >= 500:
				logger.Error("http request", fields...)
			case rw.statusCode >= 400:
				logger.Warn("http request", fields...)
			default:
				logger.Info("http request", fields...)
			}
		})
	}
}

// loggingResponseWriter is a custom ResponseWriter that captures the status code and response size
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int64
}

// WriteHeader captures the status code
func (rw *loggingResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write captures the response size
func (rw *loggingResponseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += int64(size)
	return size, err
}
