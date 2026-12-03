package middleware

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
)

// MaxMultipartMemory is how much of a multipart form is kept in memory;
// larger uploads spill to temp files in os.TempDir() (removed after the
// request). Kept small so a few concurrent uploads cannot exhaust memory.
const MaxMultipartMemory = 8 << 20

// MaxImageBytes is the largest image accepted by any upload (profile photo,
// editor images, news/draft main image).
const MaxImageBytes = 1000000

var (
	ErrNotImage      = errors.New("file must be a PNG, JPEG, GIF or WebP image")
	ErrImageTooLarge = errors.New("image must be less than 1 MB")
)

var allowedImageTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/gif":  true,
	"image/webp": true,
}

// ValidateImage checks an uploaded file's size and its actual content type
// (sniffed from the bytes, not the client-declared header) before it is sent
// to Cloudinary.
func ValidateImage(fh *multipart.FileHeader) error {
	if fh.Size > MaxImageBytes {
		return ErrImageTooLarge
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}
	if !allowedImageTypes[http.DetectContentType(head[:n])] {
		return ErrNotImage
	}
	return nil
}
