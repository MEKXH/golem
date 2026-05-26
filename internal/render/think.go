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

	found = false
	var thinkBuilder strings.Builder
	var respBuilder strings.Builder

	first := true

	for {
		startIdx := strings.Index(content, "<think>")
		if startIdx == -1 {
			respBuilder.WriteString(content)
			break
		}

		respBuilder.WriteString(content[:startIdx])
		content = content[startIdx+7:] // len("<think>")

		endIdx := strings.Index(content, "</think>")
		if endIdx == -1 {
			// Unclosed tag: append everything including the <think> we stripped
			respBuilder.WriteString("<think>")
			respBuilder.WriteString(content)
			break
		}

		found = true
		if first {
			thinkBuilder.WriteString(content[:endIdx])
			first = false
		}

		content = content[endIdx+8:] // len("</think>")
	}

	if !found {
		return "", respBuilder.String(), false
	}

	return strings.TrimSpace(thinkBuilder.String()), strings.TrimSpace(respBuilder.String()), true
}
