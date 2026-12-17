package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"form/internal/storage"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	MaxUploadBytes = 5 << 20 // 5 MiB per image
	// Room for the multipart envelope around the file.
	maxUploadRequestBytes = MaxUploadBytes + 64<<10
)

// allowedImageTypes maps sniffed content types to file extensions. SVG is not
// accepted: it can carry script and would run on our origin.
var allowedImageTypes = map[string]string{
	"image/png":  "png",
	"image/jpeg": "jpg",
	"image/gif":  "gif",
	"image/webp": "webp",
}

// CreateUpload stores an image sent as multipart field "file".
func CreateUpload(store *storage.Storage, uploads *repository.UploadRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadRequestBytes)
		header, err := c.FormFile("file")
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large", "max_bytes": MaxUploadBytes})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing file"})
			return
		}
		if header.Size > MaxUploadBytes {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large", "max_bytes": MaxUploadBytes})
			return
		}
		file, err := header.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file"})
			return
		}
		defer file.Close()

		// Trust the bytes, not the file name or the client's Content-Type.
		head := make([]byte, 512)
		n, err := io.ReadFull(file, head)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file"})
			return
		}
		contentType := http.DetectContentType(head[:n])
		ext, ok := allowedImageTypes[contentType]
		if !ok {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "only PNG, JPEG, GIF and WebP images are allowed"})
			return
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		ownerID := middleware.UserID(c)
		up := &models.Upload{
			OwnerID:     &ownerID,
			ObjectKey:   fmt.Sprintf("%s/%s.%s", ownerID, randomHex(16), ext),
			ContentType: contentType,
			Size:        header.Size,
		}
		ctx := c.Request.Context()
		if err := store.Put(ctx, up.ObjectKey, file, up.Size, contentType); err != nil {
			log.Printf("upload put: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "storage unavailable"})
			return
		}
		if err := uploads.Create(ctx, up); err != nil {
			log.Printf("upload create: %v", err)
			if err := store.Delete(ctx, up.ObjectKey); err != nil {
				log.Printf("upload cleanup: %v", err)
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		up.URL = "/files/" + up.ID
		c.JSON(http.StatusCreated, up)
	}
}

// ServeFile streams an uploaded file. Public: forms show these to respondents.
// http.ServeContent handles Range, If-Modified-Since and HEAD.
func ServeFile(store *storage.Storage, uploads *repository.UploadRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		up, err := uploads.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
				return
			}
			log.Printf("serve file: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		obj, err := store.Open(c.Request.Context(), up.ObjectKey)
		if err != nil {
			log.Printf("serve file open: %v", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "storage unavailable"})
			return
		}
		defer obj.Close()
		info, err := obj.Stat()
		if err != nil {
			log.Printf("serve file stat %s: %v", up.ID, err)
			c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}

		h := c.Writer.Header()
		h.Set("Content-Type", up.ContentType)
		// The id never points to different bytes, so caches may keep it forever.
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
		h.Set("ETag", `"`+up.ID+`"`)
		// Never let a file be interpreted as anything else or run script.
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
		h.Set("Content-Disposition", "inline")
		http.ServeContent(c.Writer, c.Request, "", info.LastModified, obj)
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand.Read never fails on supported platforms
	return hex.EncodeToString(b)
}
