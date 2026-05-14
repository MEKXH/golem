// Package render 提供用于处理和美化模型输出内容的渲染辅助工具。
package render

import (
	"strings"
)

// SplitThink 将原始文本内容拆分为“思考过程”和“最终回复”两部分。
// 返回值:
// - think: 提取出的思考过程内容（不含标签）
// - response: 移除思考标签后的回复内容
// - found: 是否在文本中找到了思考标签
func SplitThink(content string) (think, response string, found bool) {
	startIdx := strings.Index(content, "<think>")
	if startIdx == -1 {
		return "", content, false
	}

	var firstThink string
	var builder strings.Builder
	builder.Grow(len(content))

	current := 0
	for {
		start := strings.Index(content[current:], "<think>")
		if start == -1 {
			builder.WriteString(content[current:])
			break
		}
		start += current

		end := strings.Index(content[start+7:], "</think>")
		if end == -1 {
			builder.WriteString(content[current:])
			break
		}
		end += start + 7

		found = true
		if firstThink == "" {
			firstThink = content[start+7 : end]
		}

		builder.WriteString(content[current:start])
		current = end + 8
	}

	if !found {
		return "", content, false
	}

	return strings.TrimSpace(firstThink), strings.TrimSpace(builder.String()), true
}
