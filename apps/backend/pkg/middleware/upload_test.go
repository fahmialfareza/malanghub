package middleware

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// fileHeader builds a real multipart.FileHeader whose part is declared as
// image/png regardless of its content.
func fileHeader(t *testing.T, content []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="file"; filename="x.png"`}
	h["Content-Type"] = []string{"image/png"}
	part, err := w.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(content)
	w.Close()
	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return req.MultipartForm.File["file"][0]
}

func TestValidateImage(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	if err := ValidateImage(fileHeader(t, png)); err != nil {
		t.Fatalf("png rejected: %v", err)
	}
	// Declared image/png but actually SVG/HTML: must be rejected by sniffing.
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if err := ValidateImage(fileHeader(t, svg)); !errors.Is(err, ErrNotImage) {
		t.Fatalf("svg: got %v, want ErrNotImage", err)
	}
	big := append(png, make([]byte, MaxImageBytes)...)
	if err := ValidateImage(fileHeader(t, big)); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("big: got %v, want ErrImageTooLarge", err)
	}
}

func TestBodyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(BodyLimit(16, 64))
	r.POST("/", func(c *gin.Context) {
		var body map[string]string
		if err := c.ShouldBindJSON(&body); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusOK)
	})

	send := func(body string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w.Code
	}
	if got := send(`{"a":"b"}`); got != http.StatusOK {
		t.Fatalf("small body: got %d", got)
	}
	if got := send(`{"a":"` + strings.Repeat("x", 100) + `"}`); got != http.StatusBadRequest {
		t.Fatalf("large body: got %d, want 400", got)
	}
}
