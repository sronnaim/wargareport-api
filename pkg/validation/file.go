package validation

// Credits https://oneuptime.com/blog/post/2026-02-03-gin-file-uploads/view
import (
	"errors"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"slices"
)

type FileValidator struct {
	maxSize        int64               // Maximum file size in bytes
	allowedFormats map[string][]string // Mime:ext map
}

// NewFileValidator creates a validator with common defaults
func NewFileValidator(maxSize int64, allowedFormats map[string][]string) *FileValidator {
	return &FileValidator{
		maxSize:        maxSize,
		allowedFormats: allowedFormats,
	}
}

// Validate checks if the file meets all requirements
func (v *FileValidator) Validate(file *multipart.FileHeader) error {
	if file.Size > v.maxSize {
		return errors.New("file size exceeds maximum allowed")
	}

	mimeType, err := v.detectMimeType(file)
	if err != nil {
		return errors.New("failed to detect file type")
	}

	if !v.isValidFormat(mimeType, filepath.Ext(file.Filename)) {
		return errors.New("invalid file format")
	}

	return nil
}

func (v *FileValidator) isValidFormat(mimeType, ext string) bool {
	for allowed, exts := range v.allowedFormats {
		if mimeType != allowed {
			continue
		}

		if slices.Contains(exts, ext) {
			return true
		}
	}
	return false
}

// detectMimeType reads the file header to detect the actual MIME type
func (v *FileValidator) detectMimeType(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Read first 512 bytes for MIME detection
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		return "", err
	}

	return http.DetectContentType(buffer), nil
}
