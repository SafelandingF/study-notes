package models

import "time"

type Memo struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	UserID      uint         `gorm:"index;not null" json:"user_id"`
	Content     string       `gorm:"type:text;not null" json:"content"`
	Pinned      bool         `gorm:"default:false;index" json:"pinned"`
	Favorite    bool         `gorm:"default:false;index" json:"favorite"`
	HasTodo     bool         `gorm:"default:false;index" json:"has_todo"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Tags        []Tag        `gorm:"foreignKey:MemoID;constraint:OnDelete:CASCADE" json:"tags"`
	Attachments []Attachment `gorm:"foreignKey:MemoID;constraint:OnDelete:CASCADE" json:"attachments"`
}

type Tag struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	MemoID uint   `gorm:"index;not null" json:"memo_id"`
	Name   string `gorm:"index;size:32;not null" json:"name"`
}

// Attachment 附件（目前主要承载 memo 中插入的图片）。
// MemoID 可为 0：刚上传但还没绑定到 memo，前端保存 memo 时再补上。
type Attachment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	MemoID    uint      `gorm:"index" json:"memo_id"`
	Filename  string    `gorm:"size:255;not null" json:"filename"`
	URL       string    `gorm:"size:255;not null" json:"url"`
	Mime      string    `gorm:"size:64" json:"mime"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// AISummary 周报 / 月报缓存：同一 period_key 重复请求直接复用，节省费用。
type AISummary struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Period    string    `gorm:"size:16;not null;index" json:"period"`     // week / month
	PeriodKey string    `gorm:"size:32;not null;index" json:"period_key"` // 2026-W25 / 2026-06
	Content   string    `gorm:"type:text;not null" json:"content"`
	Model     string    `gorm:"size:64" json:"model"`
	MemoCount int       `json:"memo_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
