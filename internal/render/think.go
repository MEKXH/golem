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
	endIdx := strings.Index(content[startIdx+7:], "</think>")
	if endIdx == -1 {
		return "", content, false
	}
	endIdx += startIdx + 7

	think = strings.TrimSpace(content[startIdx+7 : endIdx])
	found = true

	var sb strings.Builder
	sb.Grow(len(content) - (endIdx + 8 - startIdx))

	sb.WriteString(content[:startIdx])

	searchContent := content[endIdx+8:]

	for {
		s := strings.Index(searchContent, "<think>")
		if s == -1 {
			sb.WriteString(searchContent)
			break
		}

		e := strings.Index(searchContent[s+7:], "</think>")
		if e == -1 {
			sb.WriteString(searchContent)
			break
		}
		e += s + 7

		sb.WriteString(searchContent[:s])
		searchContent = searchContent[e+8:]
	}

	return think, strings.TrimSpace(sb.String()), found
}
