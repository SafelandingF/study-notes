package utils

import "regexp"

// 匹配 markdown 待办：行首（允许若干空白）以 - [ ] 或 - [x] 开头。
var todoRegexp = regexp.MustCompile(`(?m)^\s*[-*]\s\[[ xX]\]\s`)

// HasTodo 判断 memo 内容是否含 markdown 待办。
func HasTodo(content string) bool {
	return todoRegexp.MatchString(content)
}
