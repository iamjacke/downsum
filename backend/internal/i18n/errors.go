package i18n

var (
	// ErrorMessages содержит локализованные сообщения об ошибках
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

// GetErrorMessage возвращает локализованное сообщение об ошибке
func GetErrorMessage(lang string, key string) string {
	if messages, ok := ErrorMessages[lang]; ok {
		if message, ok := messages[key]; ok {
			return message
		}
	}
	// Возвращаем английское сообщение по умолчанию
	return ErrorMessages["en"][key]
}
