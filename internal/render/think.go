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

	var sb strings.Builder
	sb.Grow(len(content))

	var firstThink string
	hasExtracted := false
	curr := content

	for {
		start := strings.Index(curr, "<think>")
		if start == -1 {
			sb.WriteString(curr)
			break
		}

		end := strings.Index(curr[start+7:], "</think>")
		if end == -1 {
			sb.WriteString(curr)
			break
		}

		sb.WriteString(curr[:start])

		if !hasExtracted {
			firstThink = strings.TrimSpace(curr[start+7 : start+7+end])
			hasExtracted = true
		}

		curr = curr[start+7+end+8:]
	}

	if !hasExtracted {
		return "", content, false
	}

	return firstThink, strings.TrimSpace(sb.String()), true
}
