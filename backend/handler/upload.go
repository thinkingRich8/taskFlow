package handler

import (
	"net/http"
	"strings"

	"taskflow/upload"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	storage *upload.Storage
}

func NewUploadHandler(storage *upload.Storage) *UploadHandler {
	return &UploadHandler{storage: storage}
}

func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file provided"})
		return
	}

	url, err := h.storage.SaveFile(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *UploadHandler) UploadBase64(c *gin.Context) {
	var req struct {
		DataURL string `json:"dataURL" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dataURL is required"})
		return
	}

	if !strings.HasPrefix(req.DataURL, "data:image/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data URL format"})
		return
	}

	url, err := h.storage.SaveBase64(req.DataURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}
