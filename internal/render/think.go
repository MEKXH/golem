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
	const startTag = "<think>"
	const endTag = "</think>"

	startIdx := strings.Index(content, startTag)
	if startIdx == -1 {
		return "", content, false
	}

	if strings.Index(content[startIdx+len(startTag):], endTag) == -1 {
		return "", content, false
	}

	var respBuilder strings.Builder
	respBuilder.Grow(len(content))

	remaining := content
	firstThink := ""

	for {
		startIdx := strings.Index(remaining, startTag)
		if startIdx == -1 {
			respBuilder.WriteString(remaining)
			break
		}

		endIdx := strings.Index(remaining[startIdx+len(startTag):], endTag)
		if endIdx == -1 {
			respBuilder.WriteString(remaining)
			break
		}

		respBuilder.WriteString(remaining[:startIdx])

		thinkContent := remaining[startIdx+len(startTag) : startIdx+len(startTag)+endIdx]
		if !found {
			firstThink = strings.TrimSpace(thinkContent)
			found = true
		}

		remaining = remaining[startIdx+len(startTag)+endIdx+len(endTag):]
	}

	if !found {
		return "", content, false
	}

	return firstThink, strings.TrimSpace(respBuilder.String()), true
}
