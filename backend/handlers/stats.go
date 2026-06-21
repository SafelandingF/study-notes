package handlers

import (
	"net/http"
	"strconv"
	"study-notes/config"
	"study-notes/models"
	"time"

	"github.com/gin-gonic/gin"
)

type tagCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ListTags 返回当前用户用过的所有标签及其频次（高频在前）。
func ListTags(c *gin.Context) {
	uid := c.GetUint("user_id")
	var rows []tagCount
	err := config.DB.
		Table("tags").
		Select("tags.name AS name, COUNT(*) AS count").
		Joins("JOIN memos ON memos.id = tags.memo_id").
		Where("memos.user_id = ?", uid).
		Group("tags.name").
		Order("count DESC").
		Scan(&rows).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// Stats 返回首页统计卡片数据：总数、今日新增、连续打卡天数。
func Stats(c *gin.Context) {
	uid := c.GetUint("user_id")

	var total int64
	config.DB.Model(&models.Memo{}).Where("user_id = ?", uid).Count(&total)

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var today int64
	config.DB.Model(&models.Memo{}).
		Where("user_id = ? AND created_at >= ?", uid, dayStart).
		Count(&today)

	c.JSON(http.StatusOK, gin.H{
		"total":  total,
		"today":  today,
		"streak": calcStreak(uid),
	})
}

// calcStreak 计算连续打卡天数：从今天往前数，每天都至少有一条 memo 即算 +1。
func calcStreak(uid uint) int {
	var dates []string
	config.DB.Raw(
		"SELECT DISTINCT date(created_at, 'localtime') AS d FROM memos WHERE user_id = ? ORDER BY d DESC LIMIT 365",
		uid,
	).Scan(&dates)
	if len(dates) == 0 {
		return 0
	}

	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if dates[0] != today && dates[0] != yesterday {
		return 0
	}

	streak := 0
	cursor, _ := time.Parse("2006-01-02", dates[0])
	for _, d := range dates {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			break
		}
		if t.Equal(cursor) {
			streak++
			cursor = cursor.AddDate(0, 0, -1)
		} else {
			break
		}
	}
	return streak
}

// Heatmap 返回最近 N 天的打卡数据，用于 GitHub 风格热力图。
// 返回连续日期序列（缺失日期补 0），方便前端直接渲染。
func Heatmap(c *gin.Context) {
	uid := c.GetUint("user_id")
	days, _ := strconv.Atoi(c.DefaultQuery("days", "84"))
	if days < 7 || days > 365 {
		days = 84
	}

	type row struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}
	var rows []row
	startDate := time.Now().AddDate(0, 0, -days+1).Format("2006-01-02")
	config.DB.Raw(
		`SELECT date(created_at, 'localtime') AS date, COUNT(*) AS count
		 FROM memos
		 WHERE user_id = ? AND date(created_at, 'localtime') >= ?
		 GROUP BY date`,
		uid, startDate,
	).Scan(&rows)

	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.Date] = r.Count
	}

	out := make([]row, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		out = append(out, row{Date: d, Count: counts[d]})
	}
	c.JSON(http.StatusOK, gin.H{"days": days, "items": out})
}
