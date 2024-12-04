package gigachat

import (
	"strings"
)

// MaxPhotoSize максимальный размер одного изображения в запросе.
const MaxPhotoSize = 15 * 1024 * 1024

// MaxDocumentSize максимальный размер одного текстового файла в запросе.
const MaxDocumentSize = 30 * 1024 * 1024

// Поддерживаемые типы текстовых файлов.
var supportedDocumentMimeTypes = map[string]bool{
	"text/plain": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/msword": true,
	"application/pdf":    true,
}

func IsSupportedDocumentMimeType(mimeType string) bool {
	return supportedDocumentMimeTypes[strings.ToLower(mimeType)]
}

// Поддерживаемые типы изображений.
var supportedPhotoMimeTypes = map[string]bool{
	"image/jpg":  true,
	"image/jpeg": true,
	"image/png":  true,
	"image/tiff": true,
	"image/bmp":  true,
}

func IsSupportedPhotoMimeType(mimeType string) bool {
	return supportedPhotoMimeTypes[strings.ToLower(mimeType)]
}
