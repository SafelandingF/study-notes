package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strings"
	"study-notes/config"
	"study-notes/models"
	"time"

	"github.com/gin-gonic/gin"
)

const uploadDir = "data/uploads"

var allowedMime = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/jpg":  ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// UploadAttachment 接收 multipart 上传，存盘并落库（memo_id 暂为 0，发布时再绑定）。
func UploadAttachment(c *gin.Context) {
	uid := c.GetUint("user_id")
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 file 字段"})
		return
	}
	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片不能超过 10MB"})
		return
	}

	mime := file.Header.Get("Content-Type")
	ext, ok := allowedMime[strings.ToLower(mime)]
	if !ok {
		// 兜底用扩展名判断
		ext = strings.ToLower(filepath.Ext(file.Filename))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp":
			ok = true
			if ext == ".jpeg" {
				ext = ".jpg"
			}
		}
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 png/jpg/gif/webp"})
			return
		}
	}

	filename := time.Now().Format("20060102_150405") + "_" + randomHex(6) + ext
	saveTo := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, saveTo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}

	att := models.Attachment{
		UserID:   uid,
		Filename: file.Filename,
		URL:      "/uploads/" + filename,
		Mime:     mime,
		Size:     file.Size,
	}
	if err := config.DB.Create(&att).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "记录失败"})
		return
	}
	c.JSON(http.StatusOK, att)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
