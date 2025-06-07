package utils

import (
	"encoding/json"
	"net/http"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// TranslateError translates an error message using i18n
func TranslateError(key, lang string, localizer *i18n.Localizer) string {
	message := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID: key,
	})
	return message
}

// RespondJSONWithLang sends a JSON response with language support
func RespondJSONWithLang(w http.ResponseWriter, code int, payload interface{}, localizer *i18n.Localizer) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// RespondJSON sends a JSON response
func RespondJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// RespondText sends a text response
func RespondText(w http.ResponseWriter, code int, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)
	w.Write(data)
}
