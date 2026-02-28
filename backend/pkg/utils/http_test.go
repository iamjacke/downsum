package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

// unmarshalableType is a type that cannot be marshaled to JSON
type unmarshalableType struct {
	Channel chan int `json:"channel"` // channels cannot be marshaled
}

func TestRespondJSON(t *testing.T) {
	tests := []struct {
		name               string
		statusCode         int
		payload            interface{}
		expectedStatusCode int
		expectedBody       string
		expectedHeader     string
		expectError        bool
	}{
		{
			name:               "successful_json_response_with_map",
			statusCode:         http.StatusOK,
			payload:            map[string]string{"message": "success"},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `{"message":"success"}`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "successful_json_response_with_struct",
			statusCode:         http.StatusCreated,
			payload:            struct{ ID int }{ID: 123},
			expectedStatusCode: http.StatusCreated,
			expectedBody:       `{"ID":123}`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "successful_json_response_with_array",
			statusCode:         http.StatusOK,
			payload:            []string{"item1", "item2"},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `["item1","item2"]`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "successful_json_response_with_nil",
			statusCode:         http.StatusOK,
			payload:            nil,
			expectedStatusCode: http.StatusOK,
			expectedBody:       "null",
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "successful_json_response_with_empty_string",
			statusCode:         http.StatusOK,
			payload:            "",
			expectedStatusCode: http.StatusOK,
			expectedBody:       `""`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "json_marshal_error_returns_500",
			statusCode:         http.StatusOK,
			payload:            unmarshalableType{Channel: make(chan int)},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "",
			expectedHeader:     "",
			expectError:        true,
		},
		{
			name:               "custom_status_code_204_no_content",
			statusCode:         http.StatusNoContent,
			payload:            map[string]string{},
			expectedStatusCode: http.StatusNoContent,
			expectedBody:       `{}`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "custom_status_code_500_server_error",
			statusCode:         http.StatusInternalServerError,
			payload:            map[string]string{"error": "internal error"},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       `{"error":"internal error"}`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			RespondJSON(w, tt.statusCode, tt.payload)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			if tt.expectError {
				// For marshal errors, status code should be 500
				assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
			} else {
				assert.Equal(t, tt.expectedHeader, resp.Header.Get("Content-Type"))
				assert.JSONEq(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestRespondJSONWithLang(t *testing.T) {
	// Setup i18n localizer for testing
	bundle := i18n.NewBundle(language.English)
	localizer := i18n.NewLocalizer(bundle, "en")

	tests := []struct {
		name               string
		statusCode         int
		payload            interface{}
		expectedStatusCode int
		expectedBody       string
		expectedHeader     string
		expectError        bool
	}{
		{
			name:               "successful_response_with_localizer",
			statusCode:         http.StatusOK,
			payload:            map[string]string{"message": "hello"},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `{"message":"hello"}`,
			expectedHeader:     "application/json",
			expectError:        false,
		},
		{
			name:               "marshal_error_returns_500",
			statusCode:         http.StatusOK,
			payload:            unmarshalableType{Channel: make(chan int)},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "",
			expectedHeader:     "",
			expectError:        true,
		},
		{
			name:               "nil_payload_with_localizer",
			statusCode:         http.StatusOK,
			payload:            nil,
			expectedStatusCode: http.StatusOK,
			expectedBody:       "null",
			expectedHeader:     "application/json",
			expectError:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			RespondJSONWithLang(w, tt.statusCode, tt.payload, localizer)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			if tt.expectError {
				assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
			} else {
				assert.Equal(t, tt.expectedHeader, resp.Header.Get("Content-Type"))
				assert.JSONEq(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}

func TestRespondText(t *testing.T) {
	tests := []struct {
		name               string
		statusCode         int
		contentType        string
		data               []byte
		expectedStatusCode int
		expectedBody       string
		expectedHeader     string
	}{
		{
			name:               "plain_text_response",
			statusCode:         http.StatusOK,
			contentType:        "text/plain",
			data:               []byte("Hello, World!"),
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Hello, World!",
			expectedHeader:     "text/plain",
		},
		{
			name:               "html_response",
			statusCode:         http.StatusOK,
			contentType:        "text/html",
			data:               []byte("<html><body>Hello</body></html>"),
			expectedStatusCode: http.StatusOK,
			expectedBody:       "<html><body>Hello</body></html>",
			expectedHeader:     "text/html",
		},
		{
			name:               "empty_data",
			statusCode:         http.StatusOK,
			contentType:        "text/plain",
			data:               []byte(""),
			expectedStatusCode: http.StatusOK,
			expectedBody:       "",
			expectedHeader:     "text/plain",
		},
		{
			name:               "nil_data",
			statusCode:         http.StatusOK,
			contentType:        "text/plain",
			data:               nil,
			expectedStatusCode: http.StatusOK,
			expectedBody:       "",
			expectedHeader:     "text/plain",
		},
		{
			name:               "custom_status_code_404",
			statusCode:         http.StatusNotFound,
			contentType:        "text/plain",
			data:               []byte("Not Found"),
			expectedStatusCode: http.StatusNotFound,
			expectedBody:       "Not Found",
			expectedHeader:     "text/plain",
		},
		{
			name:               "utf8_content",
			statusCode:         http.StatusOK,
			contentType:        "text/plain; charset=utf-8",
			data:               []byte("Hello, 世界!"),
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Hello, 世界!",
			expectedHeader:     "text/plain; charset=utf-8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			RespondText(w, tt.statusCode, tt.contentType, tt.data)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)
			assert.Equal(t, tt.expectedHeader, resp.Header.Get("Content-Type"))
			assert.Equal(t, tt.expectedBody, w.Body.String())
		})
	}
}

func TestRespondError(t *testing.T) {
	tests := []struct {
		name               string
		message            string
		statusCode         int
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "bad_request_error",
			message:            "Invalid request",
			statusCode:         http.StatusBadRequest,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "Invalid request\n",
		},
		{
			name:               "not_found_error",
			message:            "Resource not found",
			statusCode:         http.StatusNotFound,
			expectedStatusCode: http.StatusNotFound,
			expectedBody:       "Resource not found\n",
		},
		{
			name:               "internal_server_error",
			message:            "Internal server error",
			statusCode:         http.StatusInternalServerError,
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Internal server error\n",
		},
		{
			name:               "unauthorized_error",
			message:            "Unauthorized access",
			statusCode:         http.StatusUnauthorized,
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Unauthorized access\n",
		},
		{
			name:               "forbidden_error",
			message:            "Forbidden",
			statusCode:         http.StatusForbidden,
			expectedStatusCode: http.StatusForbidden,
			expectedBody:       "Forbidden\n",
		},
		{
			name:               "empty_message",
			message:            "",
			statusCode:         http.StatusBadRequest,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			RespondError(w, tt.message, tt.statusCode)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)
			assert.Equal(t, tt.expectedBody, w.Body.String())
			assert.Equal(t, "text/plain; charset=utf-8", resp.Header.Get("Content-Type"))
		})
	}
}

func TestRespondJSONError(t *testing.T) {
	tests := []struct {
		name               string
		message            string
		statusCode         int
		expectedStatusCode int
		expectedError      string
		expectedCode       int
		expectedMessage    string
	}{
		{
			name:               "bad_request_json_error",
			message:            "Invalid input",
			statusCode:         http.StatusBadRequest,
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "Invalid input",
			expectedCode:       http.StatusBadRequest,
			expectedMessage:    "Invalid input",
		},
		{
			name:               "not_found_json_error",
			message:            "Item not found",
			statusCode:         http.StatusNotFound,
			expectedStatusCode: http.StatusNotFound,
			expectedError:      "Item not found",
			expectedCode:       http.StatusNotFound,
			expectedMessage:    "Item not found",
		},
		{
			name:               "internal_server_json_error",
			message:            "Server error occurred",
			statusCode:         http.StatusInternalServerError,
			expectedStatusCode: http.StatusInternalServerError,
			expectedError:      "Server error occurred",
			expectedCode:       http.StatusInternalServerError,
			expectedMessage:    "Server error occurred",
		},
		{
			name:               "unauthorized_json_error",
			message:            "Authentication required",
			statusCode:         http.StatusUnauthorized,
			expectedStatusCode: http.StatusUnauthorized,
			expectedError:      "Authentication required",
			expectedCode:       http.StatusUnauthorized,
			expectedMessage:    "Authentication required",
		},
		{
			name:               "empty_message_json_error",
			message:            "",
			statusCode:         http.StatusBadRequest,
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "",
			expectedCode:       http.StatusBadRequest,
			expectedMessage:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			RespondJSONError(w, tt.message, tt.statusCode)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)
			assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

			// Decode response body
			var response map[string]interface{}

			err := json.NewDecoder(w.Body).Decode(&response)
			require.NoError(t, err)

			// Verify response structure
			assert.Equal(t, tt.expectedError, response["error"])
			assert.Equal(t, float64(tt.expectedCode), response["code"])
			assert.Equal(t, tt.expectedMessage, response["message"])
		})
	}
}

func TestTranslateError(t *testing.T) {
	// Setup i18n bundle with test messages
	bundle := i18n.NewBundle(language.English)
	_ = bundle.AddMessages(language.English, &i18n.Message{
		ID:    "error.notfound",
		Other: "Item not found",
	})
	_ = bundle.AddMessages(language.English, &i18n.Message{
		ID:    "error.invalid",
		Other: "Invalid request",
	})

	tests := []struct {
		name           string
		key            string
		lang           string
		expectedResult string
	}{
		{
			name:           "translate_notfound_key",
			key:            "error.notfound",
			lang:           "en",
			expectedResult: "Item not found",
		},
		{
			name:           "translate_invalid_key",
			key:            "error.invalid",
			lang:           "en",
			expectedResult: "Invalid request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			localizer := i18n.NewLocalizer(bundle, tt.lang)

			// Act
			result := TranslateError(tt.key, tt.lang, localizer)

			// Assert
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

// TestTranslateError_MissingKey tests that MustLocalize panics on missing keys
func TestTranslateError_MissingKey(t *testing.T) {
	bundle := i18n.NewBundle(language.English)
	localizer := i18n.NewLocalizer(bundle, "en")

	// TranslateError uses MustLocalize which panics on missing keys
	assert.Panics(t, func() {
		TranslateError("error.unknown", "en", localizer)
	})
}

// TestRespondJSON_ConcurrentCalls tests thread safety
func TestRespondJSON_ConcurrentCalls(t *testing.T) {
	t.Parallel()

	const numGoroutines = 100

	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer func() { done <- true }()

			w := httptest.NewRecorder()
			payload := map[string]int{"id": id}
			RespondJSON(w, http.StatusOK, payload)

			resp := w.Result()
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
}

// TestRespondError_EdgeCases tests edge cases for error responses
func TestRespondError_EdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		message    string
		statusCode int
	}{
		{
			name:       "very_long_error_message",
			message:    string(make([]byte, 10000)),
			statusCode: http.StatusInternalServerError,
		},
		{
			name:       "special_characters_in_message",
			message:    "Error: <script>alert('xss')</script>",
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "unicode_characters",
			message:    "エラーが発生しました: 無効なリクエスト",
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "newline_in_message",
			message:    "Line 1\nLine 2\nLine 3",
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			RespondError(w, tt.message, tt.statusCode)

			resp := w.Result()
			assert.Equal(t, tt.statusCode, resp.StatusCode)
			assert.Contains(t, w.Body.String(), tt.message)
		})
	}
}

// TestRespondJSON_ComplexDataStructures tests various complex payloads
func TestRespondJSON_ComplexDataStructures(t *testing.T) {
	type NestedStruct struct {
		Name  string
		Value int
	}

	type ComplexStruct struct {
		ID       int
		Name     string
		Tags     []string
		Metadata map[string]interface{}
		Nested   NestedStruct
	}

	tests := []struct {
		name    string
		payload interface{}
	}{
		{
			name: "complex_nested_structure",
			payload: ComplexStruct{
				ID:   1,
				Name: "test",
				Tags: []string{"tag1", "tag2"},
				Metadata: map[string]interface{}{
					"key1": "value1",
					"key2": 123,
					"key3": true,
				},
				Nested: NestedStruct{
					Name:  "nested",
					Value: 456,
				},
			},
		},
		{
			name:    "slice_of_maps",
			payload: []map[string]string{{"a": "1"}, {"b": "2"}},
		},
		{
			name:    "map_of_slices",
			payload: map[string][]int{"nums": {1, 2, 3}, "others": {4, 5, 6}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			RespondJSON(w, http.StatusOK, tt.payload)

			resp := w.Result()
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

			// Verify it's valid JSON
			var decoded interface{}

			err := json.NewDecoder(w.Body).Decode(&decoded)
			assert.NoError(t, err)
		})
	}
}
