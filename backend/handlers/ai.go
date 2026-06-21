package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"study-notes/config"
	"study-notes/models"
	"time"

	"github.com/gin-gonic/gin"
)

type aiSummaryReq struct {
	Period  string `json:"period" binding:"required,oneof=week month"`
	Refresh bool   `json:"refresh"`
}

// AISummary 生成或返回本周 / 本月的 AI 总结。
// 优先调用 OpenAI 兼容 API（环境变量 AI_BASE_URL / AI_API_KEY / AI_MODEL）；
// 未配置时回退到本地启发式摘要，保证课设场景下也能 demo。
func AISummary(c *gin.Context) {
	uid := c.GetUint("user_id")
	var req aiSummaryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	start, end, periodKey := periodRange(req.Period, time.Now())

	if !req.Refresh {
		var cached models.AISummary
		err := config.DB.Where("user_id = ? AND period = ? AND period_key = ?",
			uid, req.Period, periodKey).First(&cached).Error
		if err == nil {
			c.JSON(http.StatusOK, gin.H{"summary": cached, "from_cache": true})
			return
		}
	}

	var memos []models.Memo
	config.DB.Preload("Tags").
		Where("user_id = ? AND created_at >= ? AND created_at < ?", uid, start, end).
		Order("created_at ASC").Find(&memos)

	if len(memos) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"summary": models.AISummary{
				UserID:    uid,
				Period:    req.Period,
				PeriodKey: periodKey,
				Content:   "本期暂无记录，去写下今天的第一条吧 ✍️",
				Model:     "empty",
				MemoCount: 0,
			},
			"from_cache": false,
		})
		return
	}

	content, modelName := buildSummary(memos, req.Period, periodKey)

	summary := models.AISummary{
		UserID:    uid,
		Period:    req.Period,
		PeriodKey: periodKey,
		Content:   content,
		Model:     modelName,
		MemoCount: len(memos),
	}
	// 同 period_key 复用：先 upsert 缓存。
	var existing models.AISummary
	if err := config.DB.Where("user_id = ? AND period = ? AND period_key = ?",
		uid, req.Period, periodKey).First(&existing).Error; err == nil {
		summary.ID = existing.ID
		summary.CreatedAt = existing.CreatedAt
	}
	config.DB.Save(&summary)
	c.JSON(http.StatusOK, gin.H{"summary": summary, "from_cache": false})
}

// ListAISummaries 返回历史总结（最近 20 条）。
func ListAISummaries(c *gin.Context) {
	uid := c.GetUint("user_id")
	var rows []models.AISummary
	config.DB.Where("user_id = ?", uid).
		Order("created_at DESC").Limit(20).Find(&rows)
	c.JSON(http.StatusOK, rows)
}

// periodRange 根据 period 类型返回起止时间和 key。
func periodRange(period string, now time.Time) (time.Time, time.Time, string) {
	loc := now.Location()
	if period == "month" {
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		end := start.AddDate(0, 1, 0)
		return start, end, fmt.Sprintf("%04d-%02d", start.Year(), int(start.Month()))
	}
	// 默认按 ISO 周（周一为一周开始）。
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).
		AddDate(0, 0, -(weekday - 1))
	end := start.AddDate(0, 0, 7)
	year, week := start.ISOWeek()
	return start, end, fmt.Sprintf("%04d-W%02d", year, week)
}

// buildSummary：优先调用外部 API，失败则启发式生成，保证总能给出结果。
func buildSummary(memos []models.Memo, period, periodKey string) (string, string) {
	if c, m, ok := callExternalAI(memos, period, periodKey); ok {
		return c, m
	}
	return localHeuristic(memos, period, periodKey), "local-heuristic-v1"
}

// localHeuristic 离线启发式总结：标签分布 + 待办进度 + 时段分布 + 精选句子。
func localHeuristic(memos []models.Memo, period, periodKey string) string {
	periodLabel := "本周"
	if period == "month" {
		periodLabel = "本月"
	}

	tagCount := map[string]int{}
	totalChars := 0
	hourCount := [24]int{}
	dayCount := map[string]int{}
	doneTodos, allTodos := 0, 0
	highlights := []string{}

	for _, m := range memos {
		totalChars += len([]rune(m.Content))
		hourCount[m.CreatedAt.Hour()]++
		d := m.CreatedAt.Format("01-02")
		dayCount[d]++
		for _, t := range m.Tags {
			tagCount[t.Name]++
		}
		// 统计 markdown 待办
		for _, line := range strings.Split(m.Content, "\n") {
			ll := strings.TrimSpace(line)
			if strings.HasPrefix(ll, "- [ ]") || strings.HasPrefix(ll, "* [ ]") {
				allTodos++
			}
			if strings.HasPrefix(ll, "- [x]") || strings.HasPrefix(ll, "* [x]") ||
				strings.HasPrefix(ll, "- [X]") || strings.HasPrefix(ll, "* [X]") {
				allTodos++
				doneTodos++
			}
		}
		// 最长的一行作为该 memo 的 highlight 候选
		var best string
		for _, line := range strings.Split(m.Content, "\n") {
			ll := strings.TrimSpace(line)
			if len([]rune(ll)) > len([]rune(best)) && !strings.HasPrefix(ll, "#") &&
				!strings.HasPrefix(ll, "- ") && !strings.HasPrefix(ll, "* ") &&
				!strings.HasPrefix(ll, "![") {
				best = ll
			}
		}
		if best != "" && len([]rune(best)) >= 8 {
			highlights = append(highlights, best)
		}
	}

	// 取前 5 个标签
	type tc struct {
		name  string
		count int
	}
	tags := make([]tc, 0, len(tagCount))
	for k, v := range tagCount {
		tags = append(tags, tc{k, v})
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].count > tags[j].count })
	if len(tags) > 5 {
		tags = tags[:5]
	}

	// 高频时段
	bestHour, bestHourCount := 0, 0
	for h, c := range hourCount {
		if c > bestHourCount {
			bestHour, bestHourCount = h, c
		}
	}
	// 最活跃日
	type dc struct {
		day   string
		count int
	}
	days := make([]dc, 0, len(dayCount))
	for k, v := range dayCount {
		days = append(days, dc{k, v})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].count > days[j].count })

	// 精选 3 句
	if len(highlights) > 3 {
		// 按长度取最长 3 句
		sort.Slice(highlights, func(i, j int) bool {
			return len([]rune(highlights[i])) > len([]rune(highlights[j]))
		})
		highlights = highlights[:3]
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## ✨ %s总结（%s）\n\n", periodLabel, periodKey)
	fmt.Fprintf(&b, "%s共记录 **%d** 条 memo，累计 **%d** 字。", periodLabel, len(memos), totalChars)
	if len(days) > 0 {
		fmt.Fprintf(&b, "其中 **%s** 是最活跃的一天，写下了 %d 条。", days[0].day, days[0].count)
	}
	if bestHourCount > 0 {
		fmt.Fprintf(&b, "你最常在 **%02d:00** 前后记录想法。\n\n", bestHour)
	} else {
		b.WriteString("\n\n")
	}

	if len(tags) > 0 {
		b.WriteString("### 🏷️ 主题分布\n\n")
		for _, t := range tags {
			fmt.Fprintf(&b, "- `#%s` × %d\n", t.name, t.count)
		}
		b.WriteString("\n")
	}

	if allTodos > 0 {
		fmt.Fprintf(&b, "### ✅ 待办进度\n\n本期共出现 **%d** 项待办，已完成 **%d** 项",
			allTodos, doneTodos)
		if allTodos > 0 {
			fmt.Fprintf(&b, "（完成率 %d%%）", doneTodos*100/allTodos)
		}
		b.WriteString("。\n\n")
	}

	if len(highlights) > 0 {
		b.WriteString("### 💡 本期精选\n\n")
		for _, h := range highlights {
			if len([]rune(h)) > 80 {
				rs := []rune(h)
				h = string(rs[:80]) + "…"
			}
			fmt.Fprintf(&b, "> %s\n\n", h)
		}
	}

	b.WriteString("### 🌱 写作建议\n\n")
	switch {
	case len(memos) >= 14:
		b.WriteString("产出非常稳定，保持节奏，可以尝试每周一篇深度复盘。\n")
	case len(memos) >= 7:
		b.WriteString("已经形成不错的记录习惯，再坚持就会沉淀成宝贵财富。\n")
	default:
		b.WriteString("可以尝试设定每天一条小目标，让记录像刷牙一样自然。\n")
	}
	return b.String()
}

// callExternalAI 调用 OpenAI 兼容 chat completions。失败则返回 false。
func callExternalAI(memos []models.Memo, period, periodKey string) (string, string, bool) {
	apiKey := os.Getenv("AI_API_KEY")
	if apiKey == "" {
		return "", "", false
	}
	baseURL := os.Getenv("AI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	periodLabel := "本周"
	if period == "month" {
		periodLabel = "本月"
	}

	var input strings.Builder
	for _, m := range memos {
		fmt.Fprintf(&input, "[%s] %s\n", m.CreatedAt.Format("01-02 15:04"),
			strings.ReplaceAll(m.Content, "\n", " "))
	}

	prompt := fmt.Sprintf(`你是一位贴心的学习伙伴。请基于以下用户在%s（%s）记录的全部 memo，
生成一份 200-400 字的总结，使用 Markdown 格式，包含：
1. 一句开场点明本期整体状态。
2. ## 主题分布（按 #标签 提炼最关心的话题）。
3. ## 学习/工作进展（如有 - [x] 或具体进度的描述）。
4. ## 情绪与节奏（写作时段、心情变化）。
5. ## 给你的建议（一两条具体可执行的建议）。

memo 列表如下：
%s
`, periodLabel, periodKey, input.String())

	body, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "你是一位用中文输出的学习伙伴，擅长温暖、具体、可执行的总结。"},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.6,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	httpReq, _ := http.NewRequestWithContext(ctx, "POST",
		strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", "", false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", "", false
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", "", false
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), model, true
}
