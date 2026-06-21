package utils

import "regexp"

// 匹配中英文标签：以 # 开头，后接非空白、非 # 字符（最多 32 字符）。
var tagRegexp = regexp.MustCompile(`#([^\s#]{1,32})`)

func ExtractTags(content string) []string {
	matches := tagRegexp.FindAllStringSubmatch(content, -1)
	seen := make(map[string]struct{})
	tags := make([]string, 0, len(matches))
	for _, m := range matches {
		name := m[1]
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		tags = append(tags, name)
	}
	return tags
}
