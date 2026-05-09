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

	var thinkStr string
	var responseBuilder strings.Builder
	responseBuilder.Grow(len(content))

	remaining := content
	firstThink := true

	for {
		start := strings.Index(remaining, "<think>")
		if start == -1 {
			responseBuilder.WriteString(remaining)
			break
		}

		// Find closing tag relative to the content *after* the opening tag
		end := strings.Index(remaining[start+len("<think>"):], "</think>")
		if end == -1 {
			// No closing tag, so it doesn't match the regex pattern `(?s)<think>(.*?)</think>`
			responseBuilder.WriteString(remaining)
			break
		}

		responseBuilder.WriteString(remaining[:start])

		thinkStart := start + len("<think>")
		thinkEnd := thinkStart + end

		if firstThink {
			thinkStr = remaining[thinkStart:thinkEnd]
			firstThink = false
		}

		remaining = remaining[thinkEnd+len("</think>"):]
	}

	if firstThink {
		return "", content, false
	}

	return strings.TrimSpace(thinkStr), strings.TrimSpace(responseBuilder.String()), true
}
