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

	var respBuilder strings.Builder
	// Pre-allocate to avoid resize, max possible length is len(content)
	respBuilder.Grow(len(content))

	curr := content
	firstThink := ""
	hasClosedTag := false

	for {
		sIdx := strings.Index(curr, "<think>")
		if sIdx == -1 {
			respBuilder.WriteString(curr)
			break
		}

		respBuilder.WriteString(curr[:sIdx])

		eIdx := strings.Index(curr[sIdx+7:], "</think>")
		if eIdx == -1 {
			// Unclosed tag
			respBuilder.WriteString(curr[sIdx:])
			break
		}

		hasClosedTag = true
		eIdx += sIdx + 7

		if firstThink == "" {
			firstThink = curr[sIdx+7 : eIdx]
		}

		curr = curr[eIdx+8:]
	}

	if !hasClosedTag {
		return "", content, false
	}

	return strings.TrimSpace(firstThink), strings.TrimSpace(respBuilder.String()), true
}
