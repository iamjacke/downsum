package middleware

import (
	"context"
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

	// sensitiveHeaders is the list of headers that should be masked in logs
	sensitiveHeaders = map[string]bool{
		"Authorization":       true,
		"X-Api-Key":           true,
		"X-Auth-Token":        true,
		"Cookie":              true,
		"Set-Cookie":          true,
		"X-Csrf-Token":        true,
		"X-Refresh-Token":     true,
		"Proxy-Authorization": true,
	}
)

// maskHeader returns a masked version of a header value if it's sensitive.
func maskHeader(name, value string) string {
	if sensitiveHeaders[name] {
		if len(value) <= 8 {
			return "***"
		}
		// Show first 4 chars and mask the rest
		return value[:4] + "***"
	}
	return value
}

// getSafeHeaders returns a map of headers with sensitive values masked.
func getSafeHeaders(headers map[string][]string) map[string]string {
	safe := make(map[string]string, len(headers))
	for name, values := range headers {
		if len(values) > 0 {
			safe[name] = maskHeader(name, values[0])
		}
	}
	return safe
}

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

// LoggingMiddlewareInstance holds the state for the logging middleware
type LoggingMiddlewareInstance struct {
	ctx           context.Context
	cancel        context.CancelFunc
	requestCount  map[string]int64
	requestDuration map[string]time.Duration
	mu            sync.RWMutex
	logger        *zap.Logger
}

// Stop gracefully stops the logging middleware stats goroutine.
func (l *LoggingMiddlewareInstance) Stop() {
	if l.cancel != nil {
		l.cancel()
	}
}

// statsReporter periodically logs request statistics.
func (l *LoggingMiddlewareInstance) statsReporter() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-l.ctx.Done():
			return
		case <-ticker.C:
			l.mu.RLock()
			stats := make(map[string]interface{})
			for endpoint, count := range l.requestCount {
				avgDuration := l.requestDuration[endpoint] / time.Duration(count)
				stats[endpoint] = map[string]interface{}{
					"count":    count,
					"avg_time": avgDuration.String(),
				}
			}
			l.mu.RUnlock()

			l.logger.Info("request statistics",
				zap.Any("endpoints", stats),
			)
		}
	}
}

// LoggingMiddleware creates a middleware that logs HTTP requests using zap.Logger.
// Returns the middleware function. To prevent goroutine leaks, use LoggingMiddlewareWithContext instead.
func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	instance := NewLoggingMiddlewareInstance(logger)
	return instance.Handler()
}

// NewLoggingMiddlewareInstance creates a new logging middleware instance with context support.
// The returned instance must have Stop() called to prevent goroutine leaks.
func NewLoggingMiddlewareInstance(logger *zap.Logger) *LoggingMiddlewareInstance {
	ctx, cancel := context.WithCancel(context.Background())
	instance := &LoggingMiddlewareInstance{
		ctx:             ctx,
		cancel:          cancel,
		requestCount:    make(map[string]int64),
		requestDuration: make(map[string]time.Duration),
		logger:          logger,
	}
	go instance.statsReporter()
	return instance
}

// Handler returns the HTTP handler middleware function.
func (l *LoggingMiddlewareInstance) Handler() func(http.Handler) http.Handler {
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
			l.mu.Lock()
			l.requestCount[endpointGroup]++
			l.requestDuration[endpointGroup] += duration
			l.mu.Unlock()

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
				l.logger.Error("http request", fields...)
			case rw.statusCode >= 400:
				l.logger.Warn("http request", fields...)
			default:
				l.logger.Info("http request", fields...)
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
