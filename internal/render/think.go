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
		// unclosed <think> tag
		return "", content, false
	}
	endIdx += startIdx + 7

	think = strings.TrimSpace(content[startIdx+7 : endIdx])

	// Strip all <think>...</think> tags to exactly match the previous regex behavior.
	var builder strings.Builder
	builder.WriteString(content[:startIdx])

	currIdx := endIdx + 8
	for {
		nextStart := strings.Index(content[currIdx:], "<think>")
		if nextStart == -1 {
			builder.WriteString(content[currIdx:])
			break
		}
		nextStart += currIdx

		builder.WriteString(content[currIdx:nextStart])

		nextEnd := strings.Index(content[nextStart+7:], "</think>")
		if nextEnd == -1 {
			builder.WriteString(content[nextStart:])
			break
		}
		nextEnd += nextStart + 7
		currIdx = nextEnd + 8
	}

	response = strings.TrimSpace(builder.String())
	return think, response, true
}
