package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"

	cloudinarypkg "github.com/fahmialfareza/malanghub/backend/pkg/cloudinary"
	"github.com/fahmialfareza/malanghub/backend/pkg/middleware"
	newrelicpkg "github.com/fahmialfareza/malanghub/backend/pkg/newrelic"
)

// ImageUploadController - supports multipart file uploads and Cloudinary.
func ImageUpload(c *gin.Context) {
	defer newrelicpkg.EndSegment(c, "controllers.ImageUpload")()

	// If a multipart file is provided under the "file" field, attempt Cloudinary upload
	fh, err := c.FormFile("file")
	if err == nil && fh != nil {
		if err := middleware.ValidateImage(fh); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		cld, err := cloudinarypkg.InitWithContext(c)
		if err != nil {
			internalError(c, "error", err)
			return
		}
		if cld != nil {
			// generate random filename (similar to Node behavior)
			b := make([]byte, 16)
			if _, err := rand.Read(b); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate filename"})
				return
			}
			publicID := hex.EncodeToString(b)

			url, err := cloudinarypkg.UploadFileHeader(c, cld, fh, "malanghub", publicID)
			if err != nil {
				internalError(c, "error", err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"uploaded": true, "location": url})
			return
		}
	}

	// Fallback: accept JSON body with `file` field (as legacy behavior)
	var body struct {
		File string `json:"file"`
	}
	if err := c.ShouldBind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"uploaded": true, "location": body.File})
}
