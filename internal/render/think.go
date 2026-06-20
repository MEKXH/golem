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
//
// Performance Note: This uses a manual string parsing loop instead of
// regular expressions to prevent compilation overhead and minimize allocations.
func SplitThink(content string) (think, response string, found bool) {
	firstThink := ""
	hasMatch := false

	var sb strings.Builder
	sb.Grow(len(content))

	i := 0
	for i < len(content) {
		startIdx := strings.Index(content[i:], "<think>")
		if startIdx == -1 {
			sb.WriteString(content[i:])
			break
		}

		sb.WriteString(content[i : i+startIdx])

		i += startIdx + 7

		endIdx := strings.Index(content[i:], "</think>")
		if endIdx == -1 {
			sb.WriteString("<think>")
			continue
		}

		if !hasMatch {
			firstThink = strings.TrimSpace(content[i : i+endIdx])
			hasMatch = true
		}

		i += endIdx + 8
	}

	if hasMatch {
		return firstThink, strings.TrimSpace(sb.String()), true
	}
	return "", content, false
}
