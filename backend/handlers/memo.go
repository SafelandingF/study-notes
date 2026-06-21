package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"study-notes/config"
	"study-notes/models"
	"study-notes/utils"

	"github.com/gin-gonic/gin"
)

type memoReq struct {
	Content       string `json:"content" binding:"required,max=5000"`
	AttachmentIDs []uint `json:"attachment_ids"`
}

// CreateMemo 创建一条 memo，并解析其中的 #标签、待办标记、绑定附件。
func CreateMemo(c *gin.Context) {
	uid := c.GetUint("user_id")
	var req memoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	memo := models.Memo{
		UserID:  uid,
		Content: req.Content,
		HasTodo: utils.HasTodo(req.Content),
	}
	for _, name := range utils.ExtractTags(req.Content) {
		memo.Tags = append(memo.Tags, models.Tag{Name: name})
	}

	if err := config.DB.Create(&memo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}

	bindAttachments(uid, memo.ID, req.AttachmentIDs)
	config.DB.Preload("Tags").Preload("Attachments").First(&memo, memo.ID)
	c.JSON(http.StatusOK, memo)
}

// ListMemos 按 ?tag= / ?q= / ?favorite= / ?has_todo= / ?page= / ?size= 过滤分页。
// 默认置顶 memo 排在最前。
func ListMemos(c *gin.Context) {
	uid := c.GetUint("user_id")
	tag := c.Query("tag")
	keyword := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	q := config.DB.Model(&models.Memo{}).Where("user_id = ?", uid)
	if tag != "" {
		q = q.Where("id IN (?)",
			config.DB.Model(&models.Tag{}).Select("memo_id").Where("name = ?", tag),
		)
	}
	if keyword != "" {
		q = q.Where("content LIKE ?", "%"+keyword+"%")
	}
	if c.Query("favorite") == "true" {
		q = q.Where("favorite = ?", true)
	}
	if c.Query("has_todo") == "true" {
		q = q.Where("has_todo = ?", true)
	}

	var total int64
	q.Count(&total)

	var memos []models.Memo
	if err := q.Preload("Tags").Preload("Attachments").
		Order("pinned DESC, created_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&memos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": memos, "total": total, "page": page, "size": size})
}

func GetMemo(c *gin.Context) {
	uid := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var memo models.Memo
	if err := config.DB.Preload("Tags").Preload("Attachments").
		Where("id = ? AND user_id = ?", id, uid).First(&memo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "memo 不存在"})
		return
	}
	c.JSON(http.StatusOK, memo)
}

func UpdateMemo(c *gin.Context) {
	uid := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req memoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var memo models.Memo
	if err := config.DB.Where("id = ? AND user_id = ?", id, uid).First(&memo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "memo 不存在"})
		return
	}

	tx := config.DB.Begin()
	if err := tx.Where("memo_id = ?", memo.ID).Delete(&models.Tag{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	memo.Content = req.Content
	memo.HasTodo = utils.HasTodo(req.Content)
	memo.Tags = nil
	for _, name := range utils.ExtractTags(req.Content) {
		memo.Tags = append(memo.Tags, models.Tag{MemoID: memo.ID, Name: name})
	}
	if err := tx.Save(&memo).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	if len(memo.Tags) > 0 {
		if err := tx.Create(&memo.Tags).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新标签失败"})
			return
		}
	}
	tx.Commit()

	bindAttachments(uid, memo.ID, req.AttachmentIDs)
	config.DB.Preload("Tags").Preload("Attachments").First(&memo, memo.ID)
	c.JSON(http.StatusOK, memo)
}

func DeleteMemo(c *gin.Context) {
	uid := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	res := config.DB.Where("id = ? AND user_id = ?", id, uid).Delete(&models.Memo{})
	if res.Error != nil || res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "memo 不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// TogglePin 切换置顶状态。
func TogglePin(c *gin.Context) {
	togglePatch(c, "pinned")
}

// ToggleFavorite 切换收藏状态。
func ToggleFavorite(c *gin.Context) {
	togglePatch(c, "favorite")
}

func togglePatch(c *gin.Context, field string) {
	uid := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Value bool `json:"value"`
	}
	_ = c.ShouldBindJSON(&req)

	var memo models.Memo
	if err := config.DB.Where("id = ? AND user_id = ?", id, uid).First(&memo).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "memo 不存在"})
		return
	}
	if err := config.DB.Model(&memo).Update(field, req.Value).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, field: req.Value})
}

// bindAttachments 把上传时还没归属 memo 的附件挂到当前 memo 下。
func bindAttachments(uid, memoID uint, ids []uint) {
	if len(ids) == 0 {
		return
	}
	config.DB.Model(&models.Attachment{}).
		Where("id IN ? AND user_id = ? AND (memo_id = 0 OR memo_id = ?)", ids, uid, memoID).
		Update("memo_id", memoID)
}
