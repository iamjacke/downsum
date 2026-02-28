// Package utils provides common utility functions for the application.
package utils

import (
	"encoding/json"
	"net/http"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// TranslateError translates an error message using i18n localization.
// It uses the provided localizer to translate the message key into the specified language.
//
// Parameters:
//   - key: The message key to translate
//   - lang: The target language code (e.g., "en", "ru")
//   - localizer: The i18n localizer instance
//
// Returns the translated message string.
func TranslateError(key, _ string, localizer *i18n.Localizer) string {
	message := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: key,
	})

	return message
}

// RespondJSONWithLang sends a JSON response with language support.
// It marshals the payload to JSON and sets appropriate headers.
// If marshaling fails, it returns a 500 Internal Server Error.
//
// Parameters:
//   - w: The HTTP response writer
//   - code: The HTTP status code to send
//   - payload: The data to be marshaled to JSON
//   - localizer: The i18n localizer instance for potential translations
func RespondJSONWithLang(w http.ResponseWriter, code int, payload interface{}, _ *i18n.Localizer) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(response)
}

// RespondJSON sends a JSON response.
// It marshals the payload to JSON and sets appropriate headers.
// If marshaling fails, it returns a 500 Internal Server Error.
//
// Parameters:
//   - w: The HTTP response writer
//   - code: The HTTP status code to send
//   - payload: The data to be marshaled to JSON
func RespondJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(response)
}

// RespondText sends a text response with the specified content type.
// It sets the content type header and writes the data to the response.
//
// Parameters:
//   - w: The HTTP response writer
//   - code: The HTTP status code to send
//   - contentType: The MIME type of the response (e.g., "text/plain", "text/html")
//   - data: The byte slice containing the response data
func RespondText(w http.ResponseWriter, code int, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)
	_, _ = w.Write(data)
}

// RespondError sends an HTTP error response with the appropriate status code.
// It uses http.Error to send a simple text error response.
//
// Parameters:
//   - w: The HTTP response writer
//   - message: The error message to send
//   - code: The HTTP status code
func RespondError(w http.ResponseWriter, message string, code int) {
	http.Error(w, message, code)
}

// RespondJSONError sends an HTTP error response in JSON format.
// It wraps the error message in a structured JSON object.
//
// Parameters:
//   - w: The HTTP response writer
//   - message: The error message to send
//   - code: The HTTP status code
func RespondJSONError(w http.ResponseWriter, message string, code int) {
	response := map[string]interface{}{
		"error":   message,
		"code":    code,
		"message": message,
	}
	RespondJSON(w, code, response)
}
