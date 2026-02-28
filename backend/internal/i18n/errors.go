// Package i18n provides internationalization utilities and localized error messages.
package i18n

var (
	// ErrorMessages contains localized error messages
	ErrorMessages = map[string]map[string]string{
		"en": {
			"FileNotFound": "Couldn't load file, please try again later",
			"FileEmpty":    "File is empty, please try again later",
		},
		"ru": {
			"FileNotFound": "Не удалось загрузить файл, попробуйте позже",
			"FileEmpty":    "Файл пуст, попробуйте позже",
		},
		"es": {
			"FileNotFound": "No se pudo cargar el archivo, inténtelo más tarde",
			"FileEmpty":    "El archivo está vacío, inténtelo más tarde",
		},
	}
)

// GetErrorMessage returns a localized error message
func GetErrorMessage(lang string, key string) string {
	if messages, ok := ErrorMessages[lang]; ok {
		if message, ok := messages[key]; ok {
			return message
		}
	}
	// Return the English message as default
	return ErrorMessages["en"][key]
}
